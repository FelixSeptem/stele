## ADDED Requirements

### Requirement: Admin failure responses are bounded and classified

Admin inspection handlers SHALL classify failures into bounded categories and
return stable JSON error responses rather than echoing raw error text. Invalid
request input MUST return a client error with an actionable, non-sensitive
message; missing resources MUST return not-found; unavailable dependencies or
cancelled work MUST return a retryable dependency error; unmapped failures MUST
return a generic internal error. Responses and logs MUST NOT contain SQL
fragments, driver messages, DSNs, connection strings, stack traces, credentials,
or stored memory content.

#### Scenario: Invalid projection rebuild request

- **WHEN** an administrator submits a projection rebuild with an invalid kind,
  limit, schema, or policy
- **THEN** the response is a bounded `400` identifying the invalid input and does
  not include storage-layer text

#### Scenario: Storage dependency fails during admin work

- **WHEN** the backing store is unavailable or the request context is cancelled
- **THEN** the response is a bounded retryable dependency error and the internal
  detail is available only through server-side logging

#### Scenario: Unexpected internal failure

- **WHEN** an admin handler returns an error that does not match a known category
- **THEN** the client receives a generic internal error without raw error text
  or protected data