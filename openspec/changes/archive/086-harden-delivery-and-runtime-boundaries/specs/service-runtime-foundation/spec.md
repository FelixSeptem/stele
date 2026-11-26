## ADDED Requirements

### Requirement: API runtime supports opt-in bounded request admission

API mode SHALL support an opt-in, per-replica request admission limit configured
through environment settings. When the rate and burst settings are absent or
zero, behavior MUST remain unchanged. When enabled, the runtime MUST validate
both values at startup, reject invalid or unsafe combinations with an actionable
configuration error, and apply a bounded token bucket per client key before
decoding a request body. Exceeding the limit MUST return `429` with a
`Retry-After` header and a bounded error body, MUST NOT persist the request, and
MUST NOT log raw credentials or request content. Liveness, readiness, and
metrics endpoints MUST remain exempt.

#### Scenario: Admission is not configured

- **WHEN** API mode starts without rate-limit settings
- **THEN** requests are served with the existing timeout, header, and body
  semantics and no admission rejection is introduced

#### Scenario: Client exceeds the configured rate

- **WHEN** an enabled limiter receives more requests than the configured rate and
  burst for one client key
- **THEN** the service returns `429` with `Retry-After`, does not invoke the
  protected handler or persist the request, and does not echo the credential

#### Scenario: Rate settings are invalid

- **WHEN** the rate is negative or non-numeric, or a positive rate is supplied
  without a positive burst within documented bounds
- **THEN** startup fails before accepting traffic with an actionable
  configuration error

#### Scenario: Probe endpoints are rate limited

- **WHEN** an operator polls health, readiness, or metrics while the limiter is
  saturated
- **THEN** those endpoints remain available and do not consume the client's
  admission budget