## ADDED Requirements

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