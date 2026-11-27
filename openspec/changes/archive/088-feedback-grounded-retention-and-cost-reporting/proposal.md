# Proposal: feedback-grounded-retention-and-cost-reporting

## Why

Usefulness feedback is already durable and scoped (`memory-usefulness-feedback`), but retention
decisions ignore it entirely: `RetentionProcessor` expires memory purely by class-and-time policy,
so memories repeatedly marked `noisy`, `stale`, or `irrelevant` never enter retention review, and
memories validated by task success receive no retention consideration. An external review of agent
memory practice (MemoraX blog series, 2026-11) highlights exactly this gap: a long-term memory
system must let usage outcomes influence what is kept, forgotten, or demoted. Separately, benchmark
reports include latency but no token-cost dimension, so retrieval-quality comparisons cannot weigh
context-budget efficiency.

## What Changes

- Retention evaluation gains a bounded, deterministic feedback-grounded review path: durable
  usefulness-feedback aggregates (negative categories and task-success evidence) can advance a
  memory's retention review, producing the same append-only lifecycle transitions as time-based
  expiry. Canonical memory is never mutated in place; default retrieval remains lifecycle-filtered.
- Feedback-grounded review is policy-gated and exact-scope: it runs inside the existing worker
  retention path, honors retention-class minimums, and records review provenance so every
  feedback-driven transition is auditable.
- Benchmark reports gain bounded aggregate token-cost metrics (prompt, completion, and total
  token counts when the run's provider telemetry provides them) aligned by strategy and run mode,
  determinism and provenance rules unchanged.
- No public API shape changes: feedback recording, retrieval responses, and report file layout
  remain compatible; token-cost fields are additive and optional.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `forgetting-and-retention`: add a requirement that retention evaluation SHALL consume durable
  usefulness-feedback evidence as a bounded, policy-gated review signal that can advance expiry
  candidacy, alongside the existing class-and-time boundary.
- `benchmark-qrels-and-reporting`: extend the reporting requirement so reports SHALL include
  bounded aggregate token-cost metrics when provider telemetry is available for the run.

## Impact

- `internal/governance/retention.go` and `internal/policy` retention policy: new feedback-review
  evaluation inputs and gating configuration.
- Worker retention maintenance path (`internal/app` scheduler/worker wiring) passes feedback
  aggregates into retention evaluation.
- `internal/storage/postgres` feedback summary reads reused for retention inputs (no new store).
- Benchmark reporting (`internal/benchmark` report/family-report) gains optional token-cost
  aggregation fields.
- Docs: `docs/best-practices.md` and benchmark docs updated for the new behavior; OpenAPI
  unchanged (no request/response shape change).

## Non-goals

- No change to feedback recording semantics, taxonomy, or supersession behavior.
- No automatic deletion: feedback-grounded review produces the same expire/suppress transitions as
  existing retention policy; destructive deletion remains operator-only.
- No ranking-time behavior change: quality-aware reranking and rollout governance are untouched.
- No new external API surface, SDK, or end-user product logic.
- No new persistence system: retention review reads existing durable feedback aggregates.

## References

- Skills: `openspec-propose` (this proposal), `openspec-apply-change` (implementation),
  `openspec-archive-change` (archive).
- Specs: `openspec/specs/forgetting-and-retention/spec.md`,
  `openspec/specs/memory-usefulness-feedback/spec.md`,
  `openspec/specs/benchmark-qrels-and-reporting/spec.md`.
- Analysis source: MemoraX AI blog review of this repository (2026-11-27 conversation) —
  "usage→lifecycle feedback loop" and "benchmark cost dimension" directions.
