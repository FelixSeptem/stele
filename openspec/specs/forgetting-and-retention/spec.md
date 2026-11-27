# forgetting-and-retention Specification

## Purpose
Define auditable suppression, expiration, deletion, and retention behavior for memory.

## Requirements

### Requirement: Distinct forgetting semantics
The service SHALL model forgetting as at least three distinct actions: `suppress`, `expire`, and `delete`.

#### Scenario: Suppress action hides memory
- **WHEN** a suppress action is applied to a candidate or canonical memory
- **THEN** the memory is excluded from default retrieval while remaining available for audit or controlled inspection

#### Scenario: Expiry action follows retention policy
- **WHEN** a memory reaches its retention boundary
- **THEN** the service applies expiry behavior according to retention policy without requiring destructive deletion by default

#### Scenario: Delete action removes payload
- **WHEN** an explicit delete action is applied for compliance or operator reasons
- **THEN** the service removes the memory payload and associated read projections according to deletion policy

### Requirement: Default visibility excludes hidden lifecycle states
Non-admin reads MUST exclude suppressed, forgotten, and expired memories by default.

#### Scenario: Hidden memory is not returned by default reads
- **WHEN** a standard internal read path loads memory for future retrieval or context assembly
- **THEN** suppressed, forgotten, and expired records are excluded unless an explicit administrative or debug path opts in

### Requirement: Retention evaluation consumes feedback-grounded review evidence

Retention evaluation SHALL consume durable usefulness-feedback aggregates as a
bounded, policy-gated review signal alongside the existing retention-class and
time boundary. A memory whose active usefulness summary reaches an approved
negative-feedback review threshold (`irrelevant`, `noisy`, or `stale`
categories) SHALL become eligible for the same expire or suppress transition
that time-based retention applies, subject to the memory's retention-class
minimum. Durable task-success evidence SHALL extend the effective review
boundary by at most the configured bounded extension and never beyond the
retention policy's maximum horizon. Feedback-grounded review MUST NOT create a
new lifecycle state, MUST NOT mutate canonical memory content or versions in
place, and MUST preserve scope, provenance, and append-only transition history.

#### Scenario: Negative feedback advances retention review

- **WHEN** an active canonical memory's usefulness summary accumulates the
  configured count of distinct durable negative feedback records within the
  review window and its retention-class minimum has elapsed
- **THEN** the retention evaluation marks the memory eligible for the policy
  expire transition with feedback-review provenance recorded on the lifecycle
  transition, and default retrieval continues to exclude it after the
  transition exactly as for time-based expiry

#### Scenario: Retention-class minimum blocks premature review

- **WHEN** negative feedback reaches the review threshold while the memory's
  retention-class minimum has not yet elapsed
- **THEN** the service records the review eligibility without applying a
  lifecycle transition until the retention-class minimum passes

#### Scenario: Task-success evidence extends the review boundary

- **WHEN** a memory carries durable task-success evidence within the review
  window and the retention policy enables the bounded extension
- **THEN** the feedback-grounded review boundary is extended by the configured
  bounded amount and negative-threshold eligibility is evaluated against the
  extended boundary without exceeding the policy maximum horizon

#### Scenario: Feedback evidence is out of scope or lifecycle-hidden

- **WHEN** feedback evidence contributing to a retention review references a
  different tenant, project, or namespace, or has been superseded
- **THEN** the review excludes that evidence from the threshold computation and
  records only bounded aggregate counts in diagnostics

#### Scenario: Policy disables feedback-grounded review

- **WHEN** the retention policy disables feedback-grounded review for a scope
  or deployment
- **THEN** retention evaluation applies only the existing retention-class and
  time boundary and no feedback evidence influences lifecycle transitions
