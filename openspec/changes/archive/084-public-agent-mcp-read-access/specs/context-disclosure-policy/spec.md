## MODIFIED Requirements

### Requirement: Alternate routes and acknowledgments cannot bypass disclosure

The service MUST enforce a constrained public principal's disclosure ceiling on every protected content or source-identity response, including Provider retrieve/status/sync, native memory/event/context/history/provenance/session/intent reads, MCP read and write/replay results. An MCP read tool MAY serve the constrained principal only when the adapter proves the same current exact-scope classification, source, lifecycle, version, path, and mode enforcement as Provider reads; every other MCP route, including write and lifecycle tools, MUST refuse the constrained principal before protected data lookup. Safe write acknowledgments MUST contain only authorized stable IDs and bounded fixed acceptance/replay metadata, never stored text or unrestricted metadata. Fixed content-free capabilities/runtime initialization remain usable under their existing authorization. Narrowing one content-capable request MUST NOT falsely imply that the credential is reference-only across all routes.

#### Scenario: Reference-only principal uses another content endpoint

- **WHEN** the principal calls retrieve, sync, native search/history, or an MCP read tool requesting bounded content using the same credential and valid scope
- **THEN** the service either proves equivalent permitted reference disclosure or returns a bounded refusal without content, protected identifiers, or hidden counts

#### Scenario: Caller omits Provider runtime headers

- **WHEN** a constrained principal calls an MCP read route directly with explicit exact scope and no Provider runtime binding
- **THEN** exact-scope principal disclosure enforcement still resolves entitlements before lookup and prevents a bypass

#### Scenario: Write replay would echo stored event text

- **WHEN** a constrained principal ingests or replays its own authorized event
- **THEN** it receives only the safe acknowledgment and cannot obtain stored event text, payload metadata, or broader source access through the replay response

#### Scenario: Disclosure dependency is unavailable

- **WHEN** current grant or required metadata authority cannot be read reliably
- **THEN** the service returns a bounded dependency failure and does not switch to legacy content or report a successful empty projection

## ADDED Requirements

### Requirement: MCP read tools share the exact-scope disclosure boundary

MCP read tools SHALL resolve the current exact-scope disclosure entitlement on every call, after principal, explicit-scope or runtime-binding validation and before any retrieval, listing, or candidate lookup. The default projection MUST be reference-only; bounded content MUST require both the current `memory-content-v1` entitlement and an explicit `bounded_content` request. Public results MUST exclude sources that are not disclosable under the current authority, inactive or unversioned records, and records outside the bound exact scope, without revealing their identities or counts. The adapter MUST NOT fall back to native privileged reads, a second memory store, client-side ranking, or a broader credential when the entitlement is absent or unavailable.

#### Scenario: Grant changes after a public read

- **WHEN** a public principal's disclosure grant is narrowed or revoked between calls
- **THEN** the next MCP read uses the current grant and is denied or reduced to an explicitly authorized projection

#### Scenario: Entitlement store cannot be read

- **WHEN** current disclosure entitlements cannot be resolved reliably
- **THEN** MCP reads return a bounded retryable 503 without looking up protected candidates

#### Scenario: Public result would include undisclosable evidence

- **WHEN** a candidate is `high`/`restricted`, missing lineage, inactive, unversioned, or outside the bound exact scope
- **THEN** it is omitted with no identity, count, or reason that reveals its existence