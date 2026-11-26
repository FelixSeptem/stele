# mcp-scope-profile-context Specification

## Purpose
Provide MCP-compatible agents with a small, optional adapter over Stele's
authoritative OpenAPI contracts while preserving exact scope authorization,
lifecycle-safe context, governed mutations, citations, and PostgreSQL ownership.

## Requirements

### Requirement: MCP adapter is optional and OpenAPI-backed

The service SHALL expose the MCP surface only when explicitly enabled, and every
MCP operation MUST delegate to an existing authoritative OpenAPI/service contract
for authentication, scope, retrieval, context, lifecycle, or governed mutation.
The MCP surface MUST NOT become a second persistence or authorization boundary.

#### Scenario: MCP is disabled by default

- **WHEN** API mode starts without the MCP adapter explicitly enabled
- **THEN** the ordinary OpenAPI service remains available and no MCP endpoint is
  advertised or accepting requests

#### Scenario: Enabled MCP delegates to an existing contract

- **WHEN** an authenticated client invokes an enabled MCP tool
- **THEN** the adapter resolves the same principal and scope context and invokes
  the corresponding OpenAPI/service behavior without a parallel storage path

#### Scenario: Adapter is disabled after deployment

- **WHEN** an operator disables the MCP adapter
- **THEN** MCP requests fail closed while OpenAPI routes, PostgreSQL records, and
  existing runtime/provider operations remain unchanged

### Requirement: MCP scope is server-resolved and grant-bounded

Every scoped MCP operation SHALL use the authenticated principal's exact
`tenant`/`project`/`namespace` grant. A caller-provided explicit scope MAY select
one of the principal's grants; otherwise the adapter MAY use a server-owned
runtime/session active scope. Active scope MUST never widen a grant, and an
explicit authorized scope MUST take precedence over the active default.

#### Scenario: Explicit authorized scope is selected

- **WHEN** a caller supplies a tenant, project, and namespace that match an
  active exact grant
- **THEN** the tool uses that normalized scope for the operation

#### Scenario: Explicit scope is outside grants

- **WHEN** a caller supplies a valid-looking scope outside the principal's exact
  grants
- **THEN** the adapter rejects the operation before reading or writing scoped
  records and does not reveal foreign-resource existence

#### Scenario: Active scope is used as a default

- **WHEN** a caller omits explicit scope and a server-owned active runtime/session
  binding exists
- **THEN** the adapter uses that binding only after validating its grant and
  exact scope, without accepting client-side widening

#### Scenario: Active scope is unavailable

- **WHEN** a caller omits scope and no authorized active binding exists
- **THEN** the adapter returns a bounded missing-scope error and does not guess a
  project, tenant, or namespace

### Requirement: MCP tools have separate bounded contracts

The adapter SHALL expose distinct, schema-validated tools for current identity
and access (`who_am_i`), query-relevant memory search, assembled context/profile,
governed memory write/forget, and lifecycle-safe memory browsing. A tool MUST NOT
silently combine search results with profile/context sections or expose an
unbounded internal service operation.

#### Scenario: Agent requests query-relevant memory

- **WHEN** the caller invokes memory search with a bounded query and authorized
  scope
- **THEN** the response contains only governed ranked hits and citation-safe
  metadata for that scope

#### Scenario: Agent requests assembled context

- **WHEN** the caller invokes context/profile assembly with a bounded budget and
  authorized scope
- **THEN** the adapter returns the existing structured context sections and
  projection-backed profile material without changing section names or budget
  semantics

#### Scenario: Agent requests identity and grants

- **WHEN** the caller invokes `who_am_i`
- **THEN** the response reports bounded principal role, access mode, authorized
  scope summary only for an exact scope verified in this request, and
  active-scope state without claiming to enumerate all principal grants,
  credentials, or hidden records

#### Scenario: Agent browses memories

- **WHEN** the caller invokes lifecycle-safe memory browsing for one authorized
  scope
- **THEN** pagination and filtering use the existing public memory resource
  contract and omit suppressed, forgotten, expired, deleted, or out-of-scope
  content by default

### Requirement: Search and context responses preserve safety contracts

MCP search and context tools MUST preserve existing temporal selectors,
lifecycle visibility, exact scope filtering, context budgets, citations, and
projection freshness gates. Ordinary MCP responses MUST omit raw ranking scores,
candidate pools, calibration weights, feedback history, hidden identifiers,
queries, scopes, provider payloads, and diagnostic trajectories.

#### Scenario: Historical search is explicit

- **WHEN** a caller requests `as_of` or `valid_during` through the search tool
- **THEN** the adapter passes the explicit temporal constraint to the existing
  authorized temporal search contract and does not broaden current retrieval

#### Scenario: Projection is stale or foreign

- **WHEN** a context request references a missing, stale, divergent, or foreign
  projection
- **THEN** the adapter fails closed or uses the existing bounded baseline
  fallback without returning the invalid projection or widening scope

#### Scenario: Ordinary caller asks for diagnostics

- **WHEN** a non-admin MCP caller requests calibration, ranking, feedback, or
  retrieval trajectory internals
- **THEN** the adapter preserves the ordinary response contract and omits those
  internals

#### Scenario: Context budget is exceeded

- **WHEN** assembled context or citation material cannot fit the caller's
  bounded budget
- **THEN** the adapter returns the existing bounded omission behavior and does
  not increase the budget or fetch broader evidence

### Requirement: Mutable MCP operations use governed intents and lifecycle APIs

MCP write, update, remember, and forget operations SHALL delegate to governed
memory intents or existing privileged lifecycle contracts. No MCP operation MAY
write canonical memory directly, overwrite a version in place, bypass admission,
or bypass lifecycle and audit controls.

#### Scenario: Agent remembers content

- **WHEN** an authorized caller submits a memory-relevant remember request
- **THEN** the adapter records a scoped governed intent with idempotency and
  provenance metadata and returns its bounded outcome

#### Scenario: Agent requests an update

- **WHEN** an authorized caller requests a change to existing memory
- **THEN** the adapter requires the existing version/concurrency and governance
  controls and preserves prior canonical history

#### Scenario: Agent requests a lifecycle action

- **WHEN** a caller requests suppress, expire, or delete behavior
- **THEN** the adapter allows it only through the existing privileged lifecycle
  authorization and records actor, reason, operation, and timestamp audit data

#### Scenario: Caller attempts direct canonical mutation

- **WHEN** an MCP request attempts to set canonical content or lifecycle state
  outside a governed operation
- **THEN** the adapter rejects it without mutating canonical or projection data

### Requirement: Semantic bulk forgetting is preview-bound and auditable

Any MCP operation that selects memories semantically for forgetting SHALL support
a dry-run preview and SHALL require the apply step to use the caller-reviewed,
exact bounded memory-ID set returned by that preview. The apply operation MUST
remain exact-scope, idempotent, lifecycle-safe, and auditable. Preview manifests
and batch idempotency outcomes MUST survive process restart and be shared across
API replicas using PostgreSQL operational metadata, without storing memory
content.

#### Scenario: Forget preview is requested

- **WHEN** a caller requests semantic forgetting with a query, scope, threshold,
  and maximum count
- **THEN** the adapter returns bounded candidates and a preview identity without
  mutating memory or revealing out-of-scope candidates, and persists only the
  exact scope, principal, IDs, and expiry required to validate a later apply

#### Scenario: Reviewed IDs are applied

- **WHEN** a caller submits the reviewed preview IDs for application within the
  same authorized scope
- **THEN** the adapter forgets only those validated IDs, records one bounded
  audit batch, stores the batch outcome for durable retry, and returns stable
  per-item lifecycle outcomes

#### Scenario: Apply set drifts or is unbounded

- **WHEN** preview IDs are unknown, foreign, stale beyond the documented policy,
  duplicated, or exceed the configured bound
- **THEN** the adapter rejects or safely narrows the request without rerunning an
  unconstrained semantic deletion

### Requirement: MCP operations are replay-safe and errors are bounded

Mutating MCP operations SHALL accept bounded request or idempotency metadata where
the delegated contract supports it. Equivalent retries MUST return the original
durable outcome; conflicting reuse MUST return a machine-readable conflict. All
MCP errors MUST omit credentials, raw SQL, stack traces, hidden-resource
existence, provider payloads, and unbounded diagnostic details.

#### Scenario: Equivalent mutation is retried

- **WHEN** a caller retries a governed MCP mutation with the same scope,
  idempotency key, operation kind, and normalized payload
- **THEN** the adapter returns the original durable outcome without duplicate
  intent, lifecycle action, event, or audit side effect

#### Scenario: Idempotency key conflicts

- **WHEN** a caller reuses an idempotency key with a different scope, operation,
  or normalized payload
- **THEN** the adapter returns a bounded conflict and does not reveal or mutate
  the earlier operation's data

#### Scenario: Scope or lifecycle denial is returned

- **WHEN** authentication, scope, lifecycle, validation, or dependency checks
  reject an MCP request
- **THEN** the response uses a stable machine-readable category without
  disclosing foreign-resource existence or internal details

### Requirement: MCP conformance and disablement are independently verifiable

The service SHALL provide bounded conformance coverage for the enabled MCP
adapter, including capability discovery, exact-scope isolation, read-only grant
behavior, explicit-versus-active scope precedence, lifecycle filtering,
idempotent retry, preview-bound forgetting, citation safety, budget handling,
redaction, and adapter disablement. Conformance MUST not require an external
agent or mutate canonical fixture data outside governed test setup/cleanup.

#### Scenario: Conformance passes for an exact scope

- **WHEN** an authorized test runs the MCP conformance suite against one exact
  scope and compatible OpenAPI/provider contract
- **THEN** it records bounded pass/fail categories and cited evidence without
  exposing raw test content or credentials

#### Scenario: Conformance attempts a foreign scope

- **WHEN** a conformance case requests an ungranted scope or hidden memory
- **THEN** it records an isolation/lifecycle failure category, returns no foreign
  content, and leaves canonical records unchanged

#### Scenario: Adapter disablement is tested

- **WHEN** the operator disables the MCP adapter and reruns the conformance
  probe
- **THEN** MCP availability fails closed while ordinary OpenAPI/provider
  behavior and PostgreSQL state remain unchanged

### Requirement: MCP path arguments delegate to the shared path contract
MCP search, context, browse, remember, and forget tools SHALL expose only the bounded path fields supported by their delegated OpenAPI/service contract. `path` SHALL be exact, `path_prefix` SHALL be explicit for descendant matching, and all selectors SHALL be evaluated only inside the server-resolved exact grant.

#### Scenario: MCP exact path search
- **WHEN** an authorized MCP caller supplies `path=agents/research`
- **THEN** the adapter delegates an exact-path operation and returns no descendant records unless the delegated operation explicitly uses `path_prefix`

#### Scenario: MCP prefix search
- **WHEN** an authorized MCP caller supplies `path_prefix=agents/research`
- **THEN** the adapter delegates bounded descendant matching within the verified grant and preserves lifecycle, budget, and citation safety

#### Scenario: MCP path attempts to widen a grant
- **WHEN** a caller uses path syntax to reference a different tenant, project, or namespace
- **THEN** the adapter treats it as invalid or ordinary path data in the selected grant and never broadens scope

#### Scenario: MCP mutation retry includes path
- **WHEN** an equivalent remember or forget operation is retried with the same normalized path and idempotency metadata
- **THEN** the adapter returns the original delegated outcome without duplicate governed side effects

### Requirement: Real-stack MCP conformance is reproducible and bounded

The project SHALL provide an opt-in conformance run that exercises the enabled
MCP adapter through its actual Streamable HTTP transport against an owned
PostgreSQL database with pgvector enabled. The run MUST use governed,
scope-isolated fixtures, bounded timeouts and result sizes, exact cleanup, and
redacted evidence categories; it MUST skip clearly when the required test DSN
is not supplied rather than silently claiming a pass.

#### Scenario: Real-stack prerequisites are absent

- **WHEN** the conformance command runs without the documented PostgreSQL test
  DSN
- **THEN** it reports an explicit skipped result, does not claim conformance,
  and does not mutate a database selected by an implicit default

#### Scenario: Real-stack prerequisites are available

- **WHEN** the conformance command receives a dedicated PostgreSQL test DSN
  whose migrations and pgvector extension can be verified
- **THEN** it runs the MCP protocol client against the actual Streamable HTTP
  adapter, uses unique exact scopes for fixtures, and removes only records it
  created before returning

### Requirement: MCP conformance evidence covers the complete governed contract

The real-stack run SHALL exercise and report bounded pass/fail categories for
capability discovery, identity, search, context, browse, remember, forget
preview, forget apply, exact scope isolation, explicit-scope precedence,
read-only grants, temporal and lifecycle visibility, exact path and path-prefix
selection, mutation idempotency, restart/replay/conflict behavior, and response
redaction. Evidence MUST contain stable category names and counts or references
needed for release review without exposing credentials, raw SQL, hidden memory
content, or unbounded protocol payloads.

#### Scenario: Authorized scope passes the matrix

- **WHEN** an enabled adapter is exercised with an authorized exact scope and
  governed fixtures
- **THEN** the report records bounded outcomes for each requested tool and
  policy category, including the visible result and the absence of hidden or
  foreign results

#### Scenario: Foreign or hidden data is probed

- **WHEN** a conformance case requests an ungranted scope, suppressed or
  forgotten memory, or a path outside the selected grant
- **THEN** the adapter returns the existing bounded denial or empty result,
  canonical fixture state remains unchanged, and the report records only the
  isolation or lifecycle category and outcome

#### Scenario: Forget is preview-bound and replay-safe over MCP

- **WHEN** a caller previews semantic forgetting, applies the reviewed fixed
  IDs, retries the same idempotency key after repository recreation, or reuses
  the key with a conflicting payload
- **THEN** the report verifies no preview mutation, exact reviewed-ID
  application, durable replay of the original outcome, and a bounded conflict
  for the divergent request

### Requirement: MCP disablement and OpenAPI non-regression are evidenced

The conformance workflow SHALL verify that disabling the MCP adapter fails
closed at the configured endpoint while ordinary OpenAPI behavior, PostgreSQL
state, and provider/runtime behavior remain available and unchanged. The
workflow MUST keep MCP disabled by default outside the explicitly enabled test
process.

#### Scenario: Adapter is disabled during verification

- **WHEN** the API is started or configured with MCP disabled and the
  conformance probe requests the MCP endpoint
- **THEN** the endpoint is not advertised or accepted, the probe records a
  bounded disabled result, and ordinary OpenAPI routes remain usable

#### Scenario: Adapter is re-enabled for the matrix

- **WHEN** the test process explicitly enables MCP with bounded limits and a
  valid credential
- **THEN** only that process exposes the configured endpoint, and the resulting
  evidence identifies the enabled configuration without exposing the secret or
  internal scope grants

### Requirement: Public principals may use disclosure-filtered MCP read tools

The optional MCP adapter SHALL allow public principals to call `who_am_i`,
`memory_search`, `memory_context`, and `memory_browse` when the caller supplies
an operator-provisioned exact `tenant`/`project`/`namespace` or a server-owned
runtime binding. The adapter MUST resolve current exact-scope disclosure
entitlements after scope and binding validation and before retrieval, listing, or
other protected lookup. It MUST NOT accept caller-supplied scope widening, role
overrides, diagnostics flags, or entitlements.

Public reads SHALL default to `reference_only`. They MAY return bounded content
only when the current grant permits `memory-content-v1` and the caller explicitly
requests `disclosure_profile=memory-content-v1` with
`response_mode=bounded_content`. Public hits MUST be limited to active,
versioned, normalized-path, disclosable (`low`/`medium`) records and MUST omit
raw event identifiers, ranking scores, candidate pools, diagnostics, hidden
counts, external references, and stored content outside bounded mode.
`memory_browse` MUST use the disclosure-filtered listing rather than the
privileged native list.

#### Scenario: Public agent reads with references

- **WHEN** a public principal calls `memory_search` or `memory_context` with an
  authorized exact scope and no explicit mode
- **THEN** the adapter returns only reference-shaped, disclosable records with
  canonical ID/version citations and no content, raw event IDs, scores, or hidden
  counts

#### Scenario: Public agent requests bounded content without entitlement

- **WHEN** a public caller requests `bounded_content` but the current grant does
  not allow `memory-content-v1`
- **THEN** the adapter denies or reduces the response without disclosing content
  or implying that a wider profile exists

#### Scenario: Restricted source is eligible for another principal

- **WHEN** a scoped record exists but is `high`/`restricted`, lacks lineage, is
  inactive, or has an unnormalized path
- **THEN** it is absent from the public result without an existence signal or
  hidden count

#### Scenario: Public browse would otherwise use the native list

- **WHEN** a public principal browses memories for an authorized scope
- **THEN** the adapter filters lifecycle, source, version, class, and path before
  paginating and never invokes the privileged listing contract

### Requirement: MCP writes and lifecycle tools require administrator principals

`memory_remember`, `memory_forget`, `memory_forget_preview`, and
`memory_forget_apply` SHALL require an active administrator principal. A public
caller MUST receive a bounded `auth`/`lifecycle_forbidden` error before any
source, preview, or binding lookup. Administrator behavior for these tools MUST
remain unchanged, including governed intents, preview-bound apply, audit, and
idempotency.

#### Scenario: Public caller attempts a write

- **WHEN** a public principal invokes `memory_remember`
- **THEN** the adapter returns `auth`/`lifecycle_forbidden` without recording an
  intent or reading scoped records

#### Scenario: Public caller attempts forgetting

- **WHEN** a public principal invokes `memory_forget`, `memory_forget_preview`,
  or `memory_forget_apply`
- **THEN** the adapter denies before resolving scope or candidates and discloses
  no memory identity or lifecycle state

#### Scenario: Apply uses the request body binding

- **WHEN** an authorized administrator supplies `runtime_binding_id` in the
  `memory_forget_apply` request body without the binding header
- **THEN** the adapter validates that binding and applies only reviewed, exact
  scope memory IDs

### Requirement: Public browse eligibility uses persisted disclosure metadata

`memory_browse` for a public principal SHALL evaluate eligibility from the
persisted source snapshot, lifecycle state, version, class, and normalized path
inside the storage query that produces the page. It MUST NOT return an empty or
truncated page when disclosable records exist because a read path omitted source
columns. Eligibility MUST be filtered before offset/limit pagination with a
deterministic order, and the adapter MUST re-validate each projected item before
shaping. Non-disclosable records, including restricted, inactive, unversioned,
or unnormalized-path rows, MUST be absent without identities, counts, or
ordering gaps that reveal them.

#### Scenario: Disclosable records exist

- **WHEN** a public principal browses an authorized scope containing active,
  versioned, disclosable records with normalized paths
- **THEN** the page is populated from persisted metadata and returns only those
  records with stable paging

#### Scenario: Page would otherwise be empty

- **WHEN** the underlying listing previously returned rows without source
  columns and shaping discarded them
- **THEN** the persistence-backed listing still returns the disclosable page and
  does not report an empty result

#### Scenario: Restricted record shares the page window

- **WHEN** restricted or inactive records fall inside the requested offset or
  limit range
- **THEN** they are filtered before pagination and do not reduce, shift, or leak
  the visible result set

### Requirement: Configured MCP path cannot shadow protected routes

The service SHALL reject an MCP path that is the root path, empty, a
trailing-slash subtree, contains query, fragment, or control characters, or
collides with a registered native route. The adapter MUST be registered after
native routes, and the runtime MUST verify the exact configured path does not
already resolve to another handler before exposing the adapter. On collision the
runtime MUST fail closed for MCP with a bounded configuration error while
leaving native routes and OpenAPI behavior intact. A public MCP request gate MUST
compare the exact configured path so a subtree cannot bypass the native
principal middleware.

#### Scenario: MCP path targets a native route

- **WHEN** the configured MCP path equals an existing native route path
- **THEN** the adapter is not registered for that path, native behavior is
  preserved, and a bounded configuration error is logged

#### Scenario: MCP path is root or a subtree

- **WHEN** the configured path is `/` or ends with `/`
- **THEN** startup fails or MCP fails closed without intercepting unrelated
  requests

#### Scenario: Valid dedicated MCP path

- **WHEN** the configured path is a dedicated exact path such as `/mcp` or
  `/v1/mcp`
- **THEN** the adapter is registered once and public requests to that exact path
  still reach its own credential and disclosure checks
