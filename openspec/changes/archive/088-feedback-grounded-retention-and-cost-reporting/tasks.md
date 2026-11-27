# Tasks: feedback-grounded-retention-and-cost-reporting

## 1. Retention policy and review inputs

- [x] 1.1 Add the feedback-review block to `policy.RetentionPolicy` (enabled flag, negative threshold, review window, task-success extension, max horizon) with validation and disabled-by-default defaults; verify with a unit test covering valid, invalid, and default configurations
- [x] 1.2 Define the bounded `FeedbackReviewSource` aggregate (active negative count in window, last task-success time, scope-safety flag) and the governance-side interface; verify the aggregate validates and rejects zero or out-of-scope inputs with a unit test

## 2. Feedback-grounded retention evaluation

- [x] 2.1 Extend `RetentionProcessor.Evaluate` to consult the optional feedback review source and advance expiry eligibility per the policy gates (threshold, retention-class minimum, task-success extension, disabled path); verify with table-driven unit tests covering each spec scenario
- [x] 2.2 Add bounded review-kind attribution to the forget transition so audit history distinguishes time-based vs feedback-grounded triggers; verify the transition audit records the attribution without new lifecycle states
- [x] 2.3 Implement the postgres adapter for the review aggregate (windowed, supersession-excluded, exact-scope query) and wire it into the app retention processor construction; verify with a repository integration test guarded for live-postgres environments

## 3. Benchmark token-cost metrics

- [x] 3.1 Add the optional token-cost aggregate (prompt/completion/total, availability flag) to benchmark report aggregation with deterministic ordering; verify with a unit test that telemetry-present and telemetry-absent runs produce available and explicitly-unavailable aggregates respectively
- [x] 3.2 Surface token-cost aggregates in strategy-aligned report output and verify a replayed identical run yields identical token aggregate values

## 4. Documentation and governance updates

- [x] 4.1 Update `docs/` maintenance documentation for the feedback-grounded retention behavior (defaults, operator enablement, audit semantics) in the same change; verify with the docs consistency check (`go test ./internal/docscheck/...`)
- [x] 4.2 Update benchmark documentation to describe the token-cost metrics and unavailability semantics; verify by reading the delivered docs and running the docs check

## 5. Verification

- [x] 5.1 Run the full affected test suite (`go test ./internal/governance/... ./internal/policy/... ./internal/jobs/... ./internal/benchmark/... ./internal/docscheck/...`) and record results
- [x] 5.2 Run `openspec validate --change feedback-grounded-retention-and-cost-reporting --strict` and confirm no deltas violations
