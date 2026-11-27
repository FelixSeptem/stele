# Design: feedback-grounded-retention-and-cost-reporting

## Context

Retention today is purely class-and-time: `governance.RetentionProcessor.Evaluate` calls
`policy.RetentionPolicy.Expired` and forwards to `ForgettingProcessor` for the append-only
expire transition. The retention job (`internal/jobs`) enumerates targets via
`ListRetentionTargets` and evaluates each in scope. Durable usefulness feedback already exists
(`memory.UsefulnessFeedback`, `SummarizeUsefulnessFeedback`, postgres-backed records with
supersession), and task-success evidence already links into feedback summaries
(`UsefulnessFeedbackSummary.TaskVerdictCounts`, `LastTaskEvaluationAt`). The missing piece is a
bounded consumption path from those aggregates into retention review. Benchmark reports
(`internal/benchmark`) carry latency aggregates but no token-usage fields.

## Goals / Non-Goals

Goals:

- One retention evaluation path that considers time boundary, retention-class minimum, and
  feedback-grounded review eligibility, producing identical lifecycle transitions either way.
- Bounded, deterministic review inputs: active (non-superseded), in-scope feedback only, windowed
  counts, policy-configured thresholds.
- Additive token-cost aggregates in benchmark reports with explicit unavailability semantics.

Non-Goals:

- No ranking-time or retrieval-time behavior change.
- No new lifecycle state; no direct memory mutation.
- No feedback recording surface changes.

## Decisions

### D1: Extend RetentionProcessor rather than adding a second processor

The feedback review runs inside `RetentionProcessor.Evaluate` behind an optional
`FeedbackReviewSource` dependency (interface owned by `internal/governance`, implemented by a
thin postgres adapter in the app wiring). Rationale: retention already owns the expire
transition, the retention job already enumerates scoped targets on schedule, and a second
processor would duplicate lifecycle-safety checks and race the time-based path. Alternative
considered — a separate "feedback review job": rejected because two writers to the same
lifecycle transition would need additional cross-job coordination for no spec-visible gain.

### D2: Policy-gated configuration on the existing retention policy

`policy.RetentionPolicy` gains a feedback-review block: `FeedbackReviewEnabled`,
`NegativeReviewThreshold`, `ReviewWindow`, `TaskSuccessExtension`, and a hard `MaxHorizon` cap.
Default is disabled, preserving current behavior for all existing deployments until an operator
opts in. Alternative considered — enabled-by-default with conservative thresholds: rejected;
lifecycle-affecting behavior changes should be explicit operator decisions in this service.

### D3: Bounded review evidence lookup, not full summaries

The review source returns a small aggregate per memory (`negative_active_count` within window,
`last_task_success_at`, evidence scope-safety flag) instead of the full
`UsefulnessFeedbackSummary`. Rationale: the retention job evaluates up to `limit` targets per
run; a purpose-built aggregate query avoids loading feedback records and keeps the governance
package free of feedback-type dependencies. Superseded feedback is excluded by the same
active-record rule the summaries use.

### D4: Provenance via bounded transition attribution

The expire/suppress transition triggered by feedback review carries a bounded review-kind
attribution (time-based vs feedback-grounded) on the existing append-only lifecycle action, so
audit history distinguishes the trigger without new tables. Alternative considered — a separate
provenance record: rejected as redundant with the existing transition audit trail.

### D5: Token-cost metrics as optional report aggregates

`internal/benchmark` report aggregation gains an optional token-cost block
(prompt/completion/total, plus an availability flag) populated from run telemetry when present.
Reports keep deterministic ordering; absent telemetry renders as unavailable, never zero.
Alternative considered — per-query token rows: rejected, violates the bounded-aggregate report
style and adds high-cardinality fields.

## Risks / Trade-offs

- [Aggregate query cost on large memories] → The review query is windowed, scoped, and bounded
  by the retention job's target limit; the existing feedback table indexes serve the filter, and
  a versioned migration adds a covering index only if profiling requires it.
- [Race between feedback review and manual suppression] → `ForgettingProcessor` re-validates
  lifecycle eligibility before appending a transition; review only produces eligibility, and the
  transition path stays the single writer.
- [Feedback volume gaming retention] → Threshold counts distinct durable records with
  idempotency keys and supersession already enforced by the feedback capability; review only
  advances expiry candidacy, never deletes.
- [Report consumers see new fields] → Additive JSON fields with explicit availability flag;
  existing report readers ignore unknown fields.

## Migration Plan

1. Ship code with feedback review disabled by default (policy gate closed).
2. Enable per deployment via retention policy configuration after observing review diagnostics.
3. Rollback: disable the policy block; no data migration is needed since transitions use the
   existing audit trail. Benchmark token fields require no migration.

## Open Questions

None — thresholds and window sizes are operator-facing configuration values, not spec decisions.
