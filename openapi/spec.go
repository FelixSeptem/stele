package openapi

import "strings"

func SpecYAML() string {
	return SpecYAMLWithMCPPath("/mcp")
}

func SpecYAMLWithMCPPath(mcpPath string) string {
	mcpPath = "/" + strings.Trim(strings.TrimSpace(mcpPath), "/")
	if mcpPath == "/" {
		mcpPath = "/mcp"
	}
	spec := `openapi: 3.1.0
info:
  title: Stele API
  version: 0.1.0
  description: |
    Authenticated APIs enforce tenant, project, and namespace boundaries from
    the request headers. When the operator enables the per-replica admission
    limiter (STELE_HTTP_RATE_LIMIT_RPS and STELE_HTTP_RATE_LIMIT_BURST),
    excess requests receive 429 with a Retry-After header before the body is
    processed. /health, /livez, /ready, /readyz, and /metrics are exempt, and
    the limiter is not shared across replicas.
paths:
  /openapi.yaml:
    get:
      operationId: getOpenAPI
      responses:
        '200':
          description: Authoritative OpenAPI contract for the running service
          content:
            application/yaml:
              schema:
                type: string
        '304':
          description: Contract has not changed since the supplied ETag
  /version:
    get:
      operationId: getVersion
      responses:
        '200':
          description: Bounded service and schema compatibility metadata
          content:
            application/json:
              schema:
                type: object
  /mcp:
    post:
      operationId: mcpStreamableHTTP
      summary: Optional OpenAPI-backed MCP Streamable HTTP adapter
      description: >-
        Available only when STELE_MCP_ENABLED=true in API mode. The adapter
        resolves the authenticated principal and exact grant before dispatching
        bounded tools; PostgreSQL and the OpenAPI service interfaces remain the
        authoritative storage and authorization boundary.
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              description: MCP JSON-RPC request; tool schemas are discovered through MCP initialize/tools/list.
      responses:
        '200': {description: MCP JSON or streamable response}
        '401': {description: Authentication failed}
        '404': {description: MCP adapter disabled}
        '413': {description: Request exceeds configured MCP payload bound}
        '415': {description: Unsupported MCP content type}
        '422': {description: Bounded tool validation or scope error}
  /v1/provider/capabilities:
    get:
      operationId: getProviderCapabilities
      summary: Discover the enabled memory provider contract
      responses:
        '200':
          description: Bounded provider capabilities, limits, and scope dimensions
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ProviderCapabilityDocument'
        '404':
          description: Provider surface disabled
  /v1/reasoning/capabilities:
    get:
      operationId: getReasoningCapabilities
      summary: Discover the bounded reasoning provider contract
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: >-
            Bounded reasoning capabilities and execution limits. Reserved
            reasoning insight candidates are offline/shadow-only until a
            separate exact-scope activation policy admits them. Goal candidates
            remain review-only and absent from ordinary retrieval/context by
            default; provider output cannot mutate canonical memory or ordinary
            context.
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ReasoningCapability'
        '400':
          description: Exact scope is missing or invalid
        '403':
          description: Authentication or scope grant denied
  /v1/provider/runtime:
    post:
      operationId: initializeProviderRuntime
      description: Create an opaque runtime binding for one exact-scope session. PostgreSQL-backed deployments atomically create the server-owned session record needed by the first Provider turn; an existing session ID may be reused only within the same exact scope.
      security:
        - PublicAPIKey: []
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderRuntimeInitialization'
      responses:
        '201':
          description: Server-owned runtime binding
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ProviderRuntimeBinding'
        '400':
          description: Validation or compatibility error
        '401':
          description: Authentication failed
        '403':
          description: Exact scope grant denied
  /v1/provider/sync:
    post:
      operationId: synchronizeProviderRuntime
      summary: Read a bounded provider snapshot or resume ordered event replay
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderSyncRequest'
      responses:
        '200':
          description: Bounded initial snapshot, ordered event batch, or sync completion response
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ProviderSyncResponse'
        '400': {description: Invalid request or unsupported synchronization schema}
        '403': {description: Runtime binding or exact scope denied}
        '409': {description: Cursor retention gap requires a full resynchronization}
  /v1/provider/events:
    post:
      operationId: providerIngestEvent
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderEventRequest'
      responses:
        '201':
          description: Governed event result
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ProviderEventResponse'
        '400':
          description: Bounded provider error
        '403':
          description: Runtime binding or scope denied
  /v1/provider/intents:
    post:
      operationId: providerSubmitIntent
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderIntentRequest'
      responses:
        '202':
          description: 'Governed memory intent accepted'
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderIntentResponse'}
        '400': {description: 'Bounded provider error'}
        '403': {description: 'Runtime binding or scope denied'}
  /v1/provider/retrieve:
    post:
      operationId: providerRetrieveMemory
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderRetrieveRequest'
      responses:
        '200':
          description: 'Current exact-scope disclosure projection; no scores, diagnostics, hidden candidates or foreign citations'
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderRetrieveResponse'}
        '400': {description: 'Bounded validation or compatibility error'}
        '403': {description: 'Runtime binding or current disclosure denied without record-existence detail'}
        '413': {description: 'The complete projected response exceeds the configured Provider response ceiling; no result is emitted'}
        '503': {description: 'Current disclosure authority unavailable'}
  /v1/provider/context:
    post:
      operationId: providerAssembleContext
      description: Authorized context under context-budget-v1 independent item/content/citation/body allocations. Whole-item admission preserves existing selection and disclosure gates. Success accounting measures the exact JSON body including envelope and repeated evidence. Mandatory empty envelopes that cannot fit fail before retrieval; errors are separately server-bounded and need not fit caller success-body allocations.
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderContextRequest'
      responses:
        '200':
          description: 'Scoped assembled context with citations'
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderContextResponse'}
        '400':
          description: Bounded invalid_request for malformed/null/unknown/token limits, noninteger or overflowing values, aliases, duplicates and trailing JSON. Unsupported base schema uses the existing bounded compatibility outcome.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderErrorResponse'}
              example: {error: {category: validation, code: invalid_request, message: invalid request, retryable: false}}
        '403':
          description: Current exact-scope disclosure authorization denied; no protected evidence or record-existence detail.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderErrorResponse'}
              example: {error: {category: scope, code: disclosure_denied, message: disclosure denied, retryable: false}}
        '409':
          description: Scoped continuity reference unavailable or expired, originating read changed, or stored contract incompatible. No historical body is returned.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderErrorResponse'}
        '413':
          description: Mandatory empty envelope cannot fit effective response limit, or finalized body/accounting fails limit defense. No result or partial projection is emitted.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderErrorResponse'}
              example: {error: {category: validation, code: context_limit_exceeded, message: context response exceeds limit, retryable: false}}
        '503':
          description: Retryable authoritative dependency failure; never an empty or budget-exhausted success.
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderErrorResponse'}
              example: {error: {category: dependency, code: disclosure_unavailable, message: disclosure authority unavailable, retryable: true}}
  /v1/provider/turns:
    post:
      operationId: providerCreateTurn
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderTurnRequest'
      responses:
        '201':
          description: 'Server-issued turn with a disclosure-projected evidence allowlist; raw query is omitted'
          content:
            application/json:
              schema: {$ref: '#/components/schemas/ProviderTurnResponse'}
        '400': {description: 'Bounded validation or compatibility error'}
        '403': {description: 'Runtime binding or current disclosure denied without record-existence detail'}
        '503': {description: 'Current disclosure authority unavailable'}
  /v1/provider/turn-outcomes:
    post:
      operationId: providerRecordTurnOutcome
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ProviderTurnOutcomeRequest'
      responses:
        '200': {description: 'Recorded memory session turn outcome'}
        '400': {description: 'Bounded provider error'}
        '403': {description: 'Runtime binding or scope denied'}
  /v1/provider/lifecycle:
    post:
      operationId: providerApplyLifecycle
      summary: Apply an admin-authorized governed lifecycle action
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              additionalProperties: false
              required: [metadata, memory_id, action, reason]
              properties:
                metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
                memory_id: {type: string, maxLength: 256}
                action: {type: string, enum: [suppress, expire, delete]}
                reason: {type: string, maxLength: 512}
      responses:
        '200': {description: 'Governed lifecycle outcome with citation'}
        '400': {description: 'Validation or compatibility error'}
        '403': {description: 'Admin role, runtime binding, or scope denied'}
  /v1/provider/status:
    get:
      operationId: providerReadStatus
      summary: Read bounded status for the exact runtime scope
      security:
        - PublicAPIKey: []
      parameters:
        - $ref: '#/components/parameters/RuntimeBindingHeader'
        - $ref: '#/components/parameters/RuntimeSessionHeader'
      responses:
        '200':
          description: 'Scoped provider status without principal or operational internals'
          content:
            application/json:
              schema: {type: object}
        '403': {description: 'Runtime binding or scope denied'}
  /health:
    get:
      operationId: getHealth
      responses:
        '200':
          description: Service is alive
  /ready:
    get:
      operationId: getReady
      responses:
        '200':
          description: Service is ready
        '503':
          description: Dependencies are not ready
  /livez:
    get:
      operationId: getLivez
      responses:
        '200':
          description: Runtime process is alive
  /readyz:
    get:
      operationId: getReadyz
      responses:
        '200':
          description: Runtime is ready for its configured mode
        '503':
          description: Runtime dependencies are not ready
  /metrics:
    get:
      operationId: getMetrics
      responses:
        '200':
          description: Prometheus metrics exposition
          content:
            text/plain:
              schema:
                type: string
  /v1/events:
    post:
      operationId: createEvent
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/IdempotencyKeyHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EventIngestRequest'
      responses:
        '200':
          description: Existing event replayed for an equivalent idempotency request
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EventIngestResponse'
        '201':
          description: Event ingested
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EventIngestResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
        '409':
          description: Idempotency key conflicts with another payload or is currently in progress
          headers:
            Retry-After:
              description: Retry delay when the idempotency claim is still leased
              schema: {type: integer, minimum: 1}
        '422':
          description: Admission rejected before an event was persisted
        '429':
          $ref: '#/components/responses/RateLimited'
  /v1/memory-intents:
    post:
      operationId: createMemoryIntent
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/IdempotencyKeyHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/MemoryIntentRequest'
      responses:
        '202':
          description: Intent accepted into the append-only governance ledger
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryIntentRecord'
        '400': {description: Invalid or out-of-scope intent}
        '401': {description: Unauthorized}
  /v1/admin/reflection-reviews:
    post:
      operationId: createReflectionReview
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ReflectionReviewRequest'
      responses:
        '201':
          description: Review decision recorded in the append-only audit ledger
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ReflectionReviewRecord'
        '400': {description: Invalid review decision}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/memory-intents/{intent_id}:
    get:
      operationId: getAdminMemoryIntent
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - name: intent_id
          in: path
          required: true
          schema: {type: string}
      responses:
        '200':
          description: Scoped memory intent and governance status
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryIntentRecord'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
        '404': {description: Intent not found in the authorized scope}
  /v1/admin/memory-intents/{intent_id}/history:
    get:
      operationId: getAdminMemoryIntentHistory
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - name: intent_id
          in: path
          required: true
          schema: {type: string}
      responses:
        '200':
          description: Ordered, redacted intent transition history in the authorized scope
          content:
            application/json:
              schema: {$ref: '#/components/schemas/MemoryIntentHistory'}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
        '404': {description: Intent not found in the authorized scope}
  /v1/admin/reflection-runs/{run_id}:
    get:
      operationId: getAdminReflectionRun
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - name: run_id
          in: path
          required: true
          schema: {type: string}
      responses:
        '200': {description: Scoped durable reflection run}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
        '404': {description: Reflection run not found in the authorized scope}
  /v1/admin/compaction-evidence/{evidence_id}:
    get:
      operationId: getAdminCompactionEvidence
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - name: evidence_id
          in: path
          required: true
          schema: {type: string}
      responses:
        '200': {description: Scoped compaction evidence record}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
        '404': {description: Compaction evidence not found in the authorized scope}
  /v1/admin/principals:
    post:
      operationId: createPrincipal
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PrincipalCreateRequest'
      responses:
        '201':
          description: Principal created with a one-time credential secret
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/IssuedPrincipal'
        '400':
          description: Invalid principal request
        '401':
          description: Unauthorized
        '403':
          description: Scope or role denied
    get:
      operationId: listPrincipals
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Principals visible in the requested scope
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PrincipalListResponse'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/principals/{principal_id}:
    get:
      operationId: readPrincipal
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      responses:
        '200':
          description: Scoped principal projection without credential material
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Principal'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
        '404': {description: Principal not found in the authorized scope}
  /v1/admin/principals/{principal_id}/credentials/rotate:
    post:
      operationId: rotatePrincipalCredential
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PrincipalLifecycleRequest'
      responses:
        '200':
          description: New credential secret, returned exactly once
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/IssuedCredential'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/principals/{principal_id}/disable:
    post:
      operationId: disablePrincipal
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      requestBody:
        required: false
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PrincipalLifecycleRequest'
      responses:
        '204': {description: Principal disabled}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/principals/{principal_id}/expire:
    post:
      operationId: expirePrincipal
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [expires_at]
              properties:
                expires_at: {type: string, format: date-time}
                actor: {type: string, maxLength: 128}
                reason: {type: string, maxLength: 256}
      responses:
        '204': {description: Principal expiry updated}
        '400': {description: Invalid expiry}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/principals/{principal_id}/grants:
    get:
      operationId: listPrincipalGrants
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      responses:
        '200':
          description: Exact grants visible in the requested scope
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GrantListResponse'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
    post:
      operationId: createPrincipalGrant
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/GrantCreateRequest'
      responses:
        '201': {description: Grant created}
        '400': {description: Invalid or out-of-scope grant}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/principals/{principal_id}/grants/{grant_id}/revoke:
    post:
      operationId: revokePrincipalGrant
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - $ref: '#/components/parameters/PrincipalID'
        - $ref: '#/components/parameters/GrantID'
      requestBody:
        required: false
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/PrincipalLifecycleRequest'
      responses:
        '204': {description: Grant revoked}
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/admin/access-audit:
    get:
      operationId: listAccessAudit
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: principal_id
          schema: {type: string}
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Bounded access audit records without secret material
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AccessAuditResponse'
        '401': {description: Unauthorized}
        '403': {description: Scope or role denied}
  /v1/memories:
    get:
      operationId: listMemories
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: class
          required: false
          style: form
          explode: true
          schema:
            type: array
            items:
              type: string
        - in: query
          name: time_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: time_to
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: path
          required: false
          schema: {type: string, maxLength: 512}
          description: Exact normalized memory path. Mutually exclusive with path_prefix.
        - in: query
          name: path_prefix
          required: false
          schema: {type: string, maxLength: 512}
          description: Explicit segment-boundary descendant selector.
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Canonical memories visible in the caller scope
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/memories/{memory_id}:
    get:
      operationId: getMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Canonical memory resource
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CanonicalMemory'
        '401':
          description: Missing or invalid API key
        '404':
          description: Memory not found or not visible
  /v1/memories/{memory_id}/history:
    get:
      operationId: getMemoryHistory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Lifecycle-safe append-only version history
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryHistory'
        '401':
          description: Missing or invalid API key
        '404':
          description: Memory not found or not visible
  /v1/memories/{memory_id}/provenance:
    get:
      operationId: getMemoryProvenance
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Lifecycle-safe provenance lineage for the memory
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryProvenanceResponse'
        '401':
          description: Missing or invalid API key
        '404':
          description: Memory not found or not visible
  /v1/memories/search:
    post:
      operationId: searchMemories
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/MemorySearchRequest'
      responses:
        '200':
          description: Search results
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySearchResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
        '429':
          $ref: '#/components/responses/RateLimited'
  /v1/context/assemble:
    post:
      operationId: assembleContext
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ContextAssembleRequest'
      responses:
        '200':
          description: Assembled context
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ContextAssembleResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
        '429':
          $ref: '#/components/responses/RateLimited'
  /v1/memory-sessions:
    get:
      operationId: listMemorySessions
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped memory sessions
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionListResponse'
        '401':
          description: Missing or invalid API key
    post:
      operationId: createMemorySession
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateMemorySessionRequest'
      responses:
        '201':
          description: Memory session created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionRun'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/memory-sessions/{session_id}:
    get:
      operationId: getMemorySession
      parameters:
        - $ref: '#/components/parameters/SessionIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Memory session detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionRun'
        '401':
          description: Missing or invalid API key
        '404':
          description: Session not found
  /v1/memory-sessions/{session_id}/report:
    get:
      operationId: getMemorySessionReport
      parameters:
        - $ref: '#/components/parameters/SessionIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Memory session report with bounded evidence and next actions
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionReport'
        '401':
          description: Missing or invalid API key
        '404':
          description: Session not found
  /v1/memory-sessions/{session_id}/turns:
    post:
      operationId: createMemorySessionTurn
      parameters:
        - $ref: '#/components/parameters/SessionIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateMemorySessionTurnRequest'
      responses:
        '201':
          description: Session turn created with assembled context evidence
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionTurn'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/memory-sessions/{session_id}/turns/{turn_id}:outcome:
    post:
      operationId: recordMemorySessionTurnOutcome
      parameters:
        - $ref: '#/components/parameters/SessionIDPath'
        - $ref: '#/components/parameters/TurnIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RecordMemorySessionOutcomeRequest'
      responses:
        '200':
          description: External turn outcome recorded
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionTurn'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/memory-sessions/{session_id}:verify:
    post:
      operationId: requestMemorySessionVerification
      parameters:
        - $ref: '#/components/parameters/SessionIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RequestMemorySessionVerificationRequest'
      responses:
        '202':
          description: Session verification requested
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemorySessionVerification'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/usefulness-feedback:
    post:
      operationId: createUsefulnessFeedback
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UsefulnessFeedbackCreateRequest'
      responses:
        '201':
          description: Usefulness feedback recorded as scoped append-only evidence
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UsefulnessFeedback'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/task-evaluations:
    post:
      operationId: createTaskEvaluation
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TaskEvaluationCreateRequest'
      responses:
        '201':
          description: Task evaluation recorded as scoped evidence
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TaskEvaluation'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid API key
  /v1/task-evaluations/{evaluation_id}/report:
    get:
      operationId: getTaskEvaluationReport
      parameters:
        - in: path
          name: evaluation_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Task evaluation report with bounded evidence and next actions
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TaskEvaluationReport'
        '401':
          description: Missing or invalid API key
        '404':
          description: Task evaluation not found
  /v1/admin/task-evaluations:
    get:
      operationId: listAdminTaskEvaluations
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: verdict
          required: false
          schema:
            $ref: '#/components/schemas/TaskEvaluationVerdict'
        - in: query
          name: contribution_category
          required: false
          schema:
            $ref: '#/components/schemas/TaskContributionCategory'
        - in: query
          name: evidence_target_kind
          required: false
          schema:
            $ref: '#/components/schemas/TaskEvidenceTargetKind'
        - in: query
          name: evidence_target_id
          required: false
          schema:
            type: string
        - in: query
          name: include_superseded
          required: false
          schema:
            type: boolean
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped task evaluations for admin inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TaskEvaluationListResponse'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/task-evaluations/summary:
    get:
      operationId: summarizeAdminTaskEvaluations
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: evidence_target_kind
          required: false
          schema:
            $ref: '#/components/schemas/TaskEvidenceTargetKind'
        - in: query
          name: evidence_target_id
          required: false
          schema:
            type: string
      responses:
        '200':
          description: Scoped task summary for admin inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TaskEvaluationSummary'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/task-evaluations/{evaluation_id}:
    get:
      operationId: getAdminTaskEvaluation
      parameters:
        - in: path
          name: evaluation_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Task evaluation detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/TaskEvaluation'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Task evaluation not found
  /v1/admin/task-evaluations/{evaluation_id}/supersede:
    post:
      operationId: supersedeAdminTaskEvaluation
      parameters:
        - in: path
          name: evaluation_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/TaskEvaluationSupersedeRequest'
      responses:
        '202':
          description: Task evaluation superseded while preserving history
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Task evaluation not found
  /v1/admin/usefulness-feedback:
    get:
      operationId: listAdminUsefulnessFeedback
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: type
          required: false
          schema:
            $ref: '#/components/schemas/UsefulnessFeedbackType'
        - in: query
          name: subject_kind
          required: false
          schema:
            $ref: '#/components/schemas/UsefulnessFeedbackSubjectKind'
        - in: query
          name: subject_id
          required: false
          schema:
            type: string
        - in: query
          name: expected_recall_kind
          required: false
          schema:
            $ref: '#/components/schemas/ExpectedRecallTargetKind'
        - in: query
          name: expected_recall_id
          required: false
          schema:
            type: string
        - in: query
          name: opaque_token
          required: false
          schema:
            type: string
        - in: query
          name: include_superseded
          required: false
          schema:
            type: boolean
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped usefulness feedback records
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UsefulnessFeedbackListResponse'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/usefulness-feedback/summary:
    get:
      operationId: summarizeAdminUsefulnessFeedback
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: subject_kind
          required: true
          schema:
            $ref: '#/components/schemas/UsefulnessFeedbackSubjectKind'
        - in: query
          name: subject_id
          required: false
          schema:
            type: string
        - in: query
          name: expected_recall_kind
          required: false
          schema:
            $ref: '#/components/schemas/ExpectedRecallTargetKind'
        - in: query
          name: expected_recall_id
          required: false
          schema:
            type: string
        - in: query
          name: opaque_token
          required: false
          schema:
            type: string
      responses:
        '200':
          description: Active-only usefulness summary for an authorized subject
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UsefulnessFeedbackSummary'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/usefulness-feedback/{feedback_id}:
    get:
      operationId: getAdminUsefulnessFeedback
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: path
          name: feedback_id
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Scoped usefulness feedback detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UsefulnessFeedback'
        '404':
          description: Feedback not found or not visible
  /v1/admin/usefulness-feedback/{feedback_id}:supersede:
    post:
      operationId: supersedeAdminUsefulnessFeedback
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: path
          name: feedback_id
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/UsefulnessFeedbackSupersedeRequest'
      responses:
        '202':
          description: Feedback superseded while preserving audit history
        '404':
          description: Feedback not found or not visible
  /v1/admin/ranking-rollouts:
    get:
      operationId: listRankingRollouts
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout policies
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicyListResponse'
    post:
      operationId: createRankingRollout
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RankingRolloutPolicyCreateRequest'
      responses:
        '201':
          description: Ranking rollout created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicy'
  /v1/admin/ranking-rollouts/{policy_id}:
    get:
      operationId: getRankingRollout
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout policy
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicy'
  /v1/admin/ranking-rollouts/{policy_id}/impact:
    get:
      operationId: getRankingRolloutImpact
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout impact
          content:
            application/json:
              schema: {type: object}
  /v1/admin/ranking-rollouts/{policy_id}/dry-run:
    post:
      operationId: dryRunRankingRollout
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout dry run
          content:
            application/json:
              schema: {type: object}
  /v1/admin/ranking-rollouts/{policy_id}/activate:
    post:
      operationId: activateRankingRollout
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout activated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicy'
  /v1/admin/ranking-rollouts/{policy_id}/disable:
    post:
      operationId: disableRankingRollout
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout disabled
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicy'
  /v1/admin/ranking-rollouts/{policy_id}/rollback:
    post:
      operationId: rollbackRankingRollout
      parameters:
        - in: path
          name: policy_id
          required: true
          schema: {type: string}
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Ranking rollout rolled back
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RankingRolloutPolicy'
  /v1/admin/assurance/ingestion-freshness:
    get:
      operationId: inspectAdminIngestionFreshness
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: fixture_reference
          required: true
          schema:
            type: string
            format: uuid
            minLength: 1
            maxLength: 128
      responses:
        '200':
          description: Exact-scope redacted ingestion freshness evidence
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/IngestionFreshnessReport'
        '400':
          description: Invalid fixture reference
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Fixture is unavailable in the exact scope
        '503':
          description: Freshness inspection is unavailable
  /v1/admin/assurance/health-evaluations:
    get:
      operationId: listAdminAssuranceHealthEvaluations
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped health evaluations for admin inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/HealthEvaluationListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminAssuranceHealthEvaluation
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/HealthEvaluationCreateRequest'
      responses:
        '201':
          description: Health evaluation created without mutating source evidence
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/HealthEvaluation'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/health-evaluations/{health_evaluation_id}:
    get:
      operationId: getAdminAssuranceHealthEvaluation
      parameters:
        - in: path
          name: health_evaluation_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Health evaluation detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/HealthEvaluation'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Health evaluation not found or outside scope
  /v1/admin/assurance/incidents:
    get:
      operationId: listAdminAssuranceIncidents
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          required: false
          schema:
            $ref: '#/components/schemas/IncidentStatus'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped incidents for admin inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/IncidentListResponse'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/incidents/{incident_id}:
    get:
      operationId: getAdminAssuranceIncident
      parameters:
        - in: path
          name: incident_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Incident detail with runbook hints and bounded evidence references
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Incident'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Incident not found or outside scope
  /v1/admin/assurance/incidents/{incident_id}/{incident_action}:
    post:
      operationId: applyAdminAssuranceIncidentAction
      parameters:
        - in: path
          name: incident_id
          required: true
          schema:
            type: string
        - in: path
          name: incident_action
          required: true
          schema:
            $ref: '#/components/schemas/IncidentAction'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/IncidentActionRequest'
      responses:
        '202':
          description: Incident transition recorded with audit attribution
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/Incident'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Incident not found or outside scope
  /v1/admin/assurance/alert-candidates:
    get:
      operationId: listAdminAssuranceAlertCandidates
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped alert candidates with redacted delivery target information
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AlertCandidateListResponse'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/alert-candidates/{alert_candidate_id}:
    get:
      operationId: getAdminAssuranceAlertCandidate
      parameters:
        - in: path
          name: alert_candidate_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Alert candidate detail with redacted delivery target fields
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AlertCandidate'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Alert candidate not found or outside scope
  /v1/admin/assurance/alert-candidates/{alert_candidate_id}/delivery-attempts:
    get:
      operationId: listAdminAssuranceAlertDeliveryAttempts
      parameters:
        - in: path
          name: alert_candidate_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Alert delivery attempts without webhook URLs, headers, tokens, or recipients; redacted delivery target metadata only
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/AlertDeliveryAttemptListResponse'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Alert candidate not found or outside scope
  /v1/admin/assurance/conformance-profiles:
    get:
      operationId: listAdminAssuranceConformanceProfiles
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          required: false
          schema:
            $ref: '#/components/schemas/ConformanceProfileStatus'
      responses:
        '200':
          description: Scoped conformance profiles
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceProfileListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminAssuranceConformanceProfile
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ConformanceProfileRequest'
      responses:
        '201':
          description: Conformance profile created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceProfile'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/conformance-profiles/{conformance_profile_id}:
    get:
      operationId: getAdminAssuranceConformanceProfile
      parameters:
        - in: path
          name: conformance_profile_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Conformance profile detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceProfile'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Conformance profile not found or outside scope
    patch:
      operationId: updateAdminAssuranceConformanceProfile
      parameters:
        - in: path
          name: conformance_profile_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ConformanceProfileRequest'
      responses:
        '200':
          description: Conformance profile updated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceProfile'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Conformance profile not found or outside scope
  /v1/admin/assurance/conformance-profiles/{conformance_profile_id}/disable:
    post:
      operationId: disableAdminAssuranceConformanceProfile
      parameters:
        - in: path
          name: conformance_profile_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/IncidentActionRequest'
      responses:
        '202':
          description: Conformance profile disabled
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceProfile'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Conformance profile not found or outside scope
  /v1/admin/assurance/conformance-runs:
    get:
      operationId: listAdminAssuranceConformanceRuns
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: profile_id
          required: false
          schema:
            type: string
      responses:
        '200':
          description: Scoped conformance runs
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceRunListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminAssuranceConformanceRun
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ConformanceRunCreateRequest'
      responses:
        '201':
          description: Conformance run created with bounded diagnostics
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceRunCreateResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Profile not found or outside scope
  /v1/admin/assurance/conformance-runs/{conformance_run_id}:
    get:
      operationId: getAdminAssuranceConformanceRun
      parameters:
        - in: path
          name: conformance_run_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Conformance run detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ConformanceRun'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Conformance run not found or outside scope
  /v1/admin/assurance/readiness-reports:
    get:
      operationId: listAdminAssuranceReadinessReports
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped readiness reports
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ReadinessReportListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminAssuranceReadinessReport
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ReadinessReportCreateRequest'
      responses:
        '201':
          description: Scope readiness report created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ReadinessReport'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/readiness-reports/{readiness_report_id}:
    get:
      operationId: getAdminAssuranceReadinessReport
      parameters:
        - in: path
          name: readiness_report_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Readiness report detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ReadinessReport'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Readiness report not found or outside scope
  /v1/admin/assurance/recovery-verifications:
    get:
      operationId: listAdminAssuranceRecoveryVerifications
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped recovery verifications
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RecoveryVerificationListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminAssuranceRecoveryVerification
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RecoveryVerificationCreateRequest'
      responses:
        '201':
          description: Recovery verification created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RecoveryVerification'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/assurance/recovery-verifications/{recovery_verification_id}:
    get:
      operationId: getAdminAssuranceRecoveryVerification
      parameters:
        - in: path
          name: recovery_verification_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Recovery verification detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RecoveryVerification'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Recovery verification not found or outside scope
  /v1/admin/jobs/governance/status:
    get:
      operationId: getAdminGovernanceStatus
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
      responses:
        '200':
          description: Governance backlog snapshot
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceStatus'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/governance/raw-events:
    get:
      operationId: listAdminGovernanceRawEvents
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: state
          required: false
          schema:
            $ref: '#/components/schemas/GovernanceRawEventState'
        - in: query
          name: event_type
          required: false
          schema:
            type: string
        - in: query
          name: attempt_gte
          required: false
          schema:
            type: integer
        - in: query
          name: attempt_lte
          required: false
          schema:
            type: integer
        - in: query
          name: failed_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: failed_to
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: next_attempt_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: next_attempt_to
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: limit
          required: false
          schema:
            type: integer
        - in: query
          name: cursor
          required: false
          schema:
            type: string
      responses:
        '200':
          description: Filtered governance raw event inspection page
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRawEventListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/governance/raw-events/{raw_event_id}:
    get:
      operationId: getAdminGovernanceRawEvent
      parameters:
        - $ref: '#/components/parameters/RawEventIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Governance raw event detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRawEvent'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Raw event not found
  /v1/admin/governance/raw-events/{raw_event_id}/recovery-history:
    get:
      operationId: listAdminGovernanceRecoveryHistory
      parameters:
        - $ref: '#/components/parameters/RawEventIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Governance recovery history for one raw event
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRecoveryHistoryResponse'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Raw event not found
  /v1/admin/governance/raw-events/{raw_event_id}:retry:
    post:
      operationId: retryAdminGovernanceRawEvent
      parameters:
        - $ref: '#/components/parameters/RawEventIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/GovernanceRecoveryActionRequest'
      responses:
        '200':
          description: Governance raw event recovery applied
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRecoveryOutcome'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Raw event not found
        '409':
          description: Recovery conflict
        '422':
          description: Recovery rejected
  /v1/admin/governance/raw-events/{raw_event_id}:reschedule:
    post:
      operationId: rescheduleAdminGovernanceRawEvent
      parameters:
        - $ref: '#/components/parameters/RawEventIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/GovernanceRecoveryActionRequest'
      responses:
        '200':
          description: Governance raw event recovery applied
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRecoveryOutcome'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Raw event not found
        '409':
          description: Recovery conflict
        '422':
          description: Recovery rejected
  /v1/admin/governance/raw-events/{raw_event_id}:requeue:
    post:
      operationId: requeueAdminGovernanceRawEvent
      parameters:
        - $ref: '#/components/parameters/RawEventIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/GovernanceRecoveryActionRequest'
      responses:
        '200':
          description: Governance raw event recovery applied
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/GovernanceRecoveryOutcome'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Raw event not found
        '409':
          description: Recovery conflict
        '422':
          description: Recovery rejected
  /v1/admin/jobs/status:
    get:
      operationId: getAdminJobStatus
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Recent worker and scheduler execution records
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/JobExecutionListResponse'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/release-evidence/reconciliation:
    get:
      operationId: listAdminReleaseEvidenceReconciliation
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
            maximum: 100
      responses:
        '200':
          description: Exact-scope release evidence eligibility state
          content:
            application/json:
              schema:
                type: object
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Reconciliation state unavailable for the requested scope
    post:
      operationId: triggerAdminReleaseEvidenceReconciliation
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [actor, reason]
              properties:
                actor:
                  type: string
                reason:
                  type: string
      responses:
        '202':
          description: Reconciliation queued
          content:
            application/json:
              schema:
                type: object
        '400':
          description: Invalid trigger
        '401':
          description: Missing or invalid admin API key
        '422':
          description: Reconciliation could not be queued
  /v1/admin/derived-work/status:
    get:
      operationId: getAdminDerivedWorkStatus
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Exact-scope bounded derived queue status
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedWorkStatus'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Queue status unavailable for the requested scope
  /v1/admin/derived-work:
    get:
      operationId: listAdminDerivedWork
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          schema:
            type: integer
            maximum: 100
        - in: query
          name: cursor
          schema:
            type: string
      responses:
        '200':
          description: Exact-scope paginated derived work detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedWorkPage'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/jobs/run-history:
    get:
      operationId: listAdminSchedulerRunHistory
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
            maximum: 100
        - in: query
          name: cursor
          required: false
          schema:
            type: string
        - in: query
          name: job_class
          required: false
          schema:
            type: string
        - in: query
          name: state
          required: false
          schema:
            type: string
        - in: query
          name: recovery
          required: false
          schema:
            type: string
        - in: query
          name: observed_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: observed_to
          required: false
          schema:
            type: string
            format: date-time
      responses:
        '200':
          description: Exact-scope durable scheduler run history page
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/SchedulerRunHistoryPage'
        '400':
          description: Invalid scope, filter, or cursor
        '401':
          description: Missing or invalid admin API key
  /v1/admin/jobs/run-history/{run_key}:
    get:
      operationId: readAdminSchedulerRunHistory
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: path
          name: run_key
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Bounded scheduler run summary and attempts
          content:
            application/json:
              schema:
                type: object
                required: [run, attempts]
                properties:
                  run:
                    $ref: '#/components/schemas/SchedulerRunSummary'
                  attempts:
                    type: array
                    items:
                      $ref: '#/components/schemas/SchedulerRunAttempt'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Scheduler run not found in the exact scope
    post:
      operationId: applyAdminSchedulerRunAction
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: path
          name: run_key
          required: true
          schema:
            type: string
        - in: query
          name: action
          required: true
          schema:
            type: string
            enum: [cancel, recover]
      responses:
        '200':
          description: Governed scheduler run action accepted
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/SchedulerRunActionResponse'
        '401':
          description: Missing or invalid admin API key
        '409':
          description: Lease or terminal-state conflict
  /v1/admin/scope-proofs:
    get:
      operationId: listAdminScopeProofs
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped proof run summaries
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ScopeProofListResponse'
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminScopeProof
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateScopeProofRequest'
      responses:
        '201':
          description: Scope proof run created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ScopeProofRun'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/scope-proofs/{proof_run_id}:
    get:
      operationId: getAdminScopeProof
      parameters:
        - $ref: '#/components/parameters/ProofRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scope proof run detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ScopeProofRun'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Proof run not found
  /v1/admin/scope-proofs/{proof_run_id}/report:
    get:
      operationId: getAdminScopeProofReport
      parameters:
        - $ref: '#/components/parameters/ProofRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scope proof report with durable evidence links and next actions
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ScopeProofReport'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Proof run not found
  /v1/admin/scope-proofs/{proof_run_id}:rerun:
    post:
      operationId: rerunAdminScopeProof
      parameters:
        - $ref: '#/components/parameters/ProofRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RerunScopeProofRequest'
      responses:
        '201':
          description: New proof run created from prior proof template
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ScopeProofRun'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Proof run not found
  /v1/admin/memories/{memory_id}/history:
    get:
      operationId: getAdminMemoryHistory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Full memory history including hidden lifecycle states
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/MemoryHistory'
        '401':
          description: Missing or invalid admin API key
  /v1/admin/reasoning/activation-decisions:
    get:
      operationId: listAdminReasoningActivationDecisions
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
      responses:
        '200':
          description: Bounded scoped activation decisions without provider payloads or secrets
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ActivationDecisionListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/retrieval/integrity-reports:
    get:
      operationId: listAdminRetrievalIntegrityReports
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
            minimum: 1
            maximum: 100
      responses:
        '200':
          description: Scoped redacted retrieval trajectory and information-integrity reports
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RetrievalIntegrityReportListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '403':
          description: Authenticated principal lacks the required admin role or exact scope grant
        '500':
          description: Retrieval integrity evidence could not be listed
        '503':
          description: Retrieval integrity inspection is not configured
  /v1/admin/derived-insights:
    get:
      operationId: listAdminDerivedInsights
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: type
          required: false
          schema:
            $ref: '#/components/schemas/DerivedInsightType'
        - in: query
          name: state
          required: false
          schema:
            $ref: '#/components/schemas/DerivedInsightState'
        - in: query
          name: min_confidence
          required: false
          schema:
            type: number
            minimum: 0
            maximum: 1
        - in: query
          name: min_evidence_count
          required: false
          schema:
            type: integer
            minimum: 0
        - in: query
          name: include_hidden
          required: false
          schema:
            type: boolean
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped derived insight summaries for admin inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/goals/review:
    get:
      operationId: listGoalReviews
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: limit
          schema:
            type: integer
            maximum: 100
      responses:
        '200':
          description: Bounded exact-scope goal review diagnostics without goal content
        '401':
          description: Missing or invalid admin API key
  /v1/admin/derived-insights/{insight_id}:
    get:
      operationId: getAdminDerivedInsight
      parameters:
        - in: path
          name: insight_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: include_hidden
          required: false
          schema:
            type: boolean
      responses:
        '200':
          description: Derived insight detail including evidence and lifecycle history
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightDetail'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Derived insight not found
  /v1/admin/derived-insights/{insight_id}/feedback:
    get:
      operationId: listAdminDerivedInsightFeedback
      parameters:
        - in: path
          name: insight_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: type
          required: false
          schema:
            $ref: '#/components/schemas/InsightFeedbackType'
        - in: query
          name: include_superseded
          required: false
          schema:
            type: boolean
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped derived insight feedback records
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightFeedbackListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminDerivedInsightFeedback
      parameters:
        - in: path
          name: insight_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DerivedInsightFeedbackCreateRequest'
      responses:
        '201':
          description: Feedback recorded and audited
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightFeedback'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Derived insight not found
  /v1/admin/derived-insight-feedback/{feedback_id}:supersede:
    post:
      operationId: supersedeAdminDerivedInsightFeedback
      parameters:
        - in: path
          name: feedback_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DerivedInsightFeedbackSupersedeRequest'
      responses:
        '200':
          description: Feedback superseded and removed from active summaries
          content:
            application/json:
              schema:
                type: object
                properties:
                  status:
                    type: string
                  feedback_id:
                    type: string
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Derived insight feedback not found
  /v1/admin/derived-insights/{insight_id}:suppress:
    post:
      operationId: suppressAdminDerivedInsight
      parameters:
        - in: path
          name: insight_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DerivedInsightSuppressRequest'
      responses:
        '200':
          description: Derived insight suppressed and audited
          content:
            application/json:
              schema:
                type: object
                properties:
                  status:
                    type: string
                  insight_id:
                    type: string
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Derived insight not found
  /v1/admin/derived-insight-replays:dry-run:
    post:
      operationId: planAdminDerivedInsightReplay
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DerivedInsightReplayRequest'
      responses:
        '200':
          description: Replay dry-run plan without mutations
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightReplayReport'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/derived-insight-replays:
    get:
      operationId: listAdminDerivedInsightReplays
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          required: false
          schema:
            $ref: '#/components/schemas/DerivedInsightReplayStatus'
        - in: query
          name: mode
          required: false
          schema:
            $ref: '#/components/schemas/DerivedInsightReplayMode'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped derived insight replay runs
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightReplayListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: applyAdminDerivedInsightReplay
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/DerivedInsightReplayRequest'
      responses:
        '202':
          description: Replay apply was accepted as durable background work
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightReplayRun'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/derived-insight-replays/{replay_run_id}:
    get:
      operationId: getAdminDerivedInsightReplay
      parameters:
        - in: path
          name: replay_run_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Derived insight replay run detail
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightReplayRun'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Replay run not found
  /v1/admin/derived-insight-replays/{replay_run_id}/report:
    get:
      operationId: getAdminDerivedInsightReplayReport
      parameters:
        - in: path
          name: replay_run_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Derived insight replay report
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/DerivedInsightReplayReport'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Replay report not found
  /v1/admin/memory-quality/evaluations:
    post:
      operationId: createMemoryQualityEvaluation
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/QualityEvaluationCreateRequest'
      responses:
        '201':
          description: Quality evaluation created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/QualityEvaluationRun'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/memory-quality/evaluations/{evaluation_run_id}:
    get:
      operationId: getMemoryQualityEvaluation
      parameters:
        - in: path
          name: evaluation_run_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Quality evaluation run
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/QualityEvaluationRun'
        '404':
          description: Evaluation not found in scope
  /v1/admin/memory-quality/evaluations/{evaluation_run_id}/findings:
    get:
      operationId: listMemoryQualityEvaluationFindings
      parameters:
        - in: path
          name: evaluation_run_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Quality evaluation findings
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/QualityEvaluationFindingListResponse'
  /v1/admin/memory-quality/repair-plans:
    post:
      operationId: createMemoryQualityRepairPlan
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RepairPlanCreateRequest'
      responses:
        '201':
          description: Repair plan created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RepairPlan'
        '422':
          description: Repair action rejected by safety policy
  /v1/admin/memory-quality/repair-plans/{repair_plan_id}:
    get:
      operationId: getMemoryQualityRepairPlan
      parameters:
        - in: path
          name: repair_plan_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Repair plan
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RepairPlan'
  /v1/admin/memory-quality/repair-plans/{repair_plan_id}:approve:
    post:
      operationId: approveMemoryQualityRepairPlan
      parameters:
        - in: path
          name: repair_plan_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RepairPlanApproveRequest'
      responses:
        '200':
          description: Repair plan approved
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RepairPlan'
  /v1/admin/memory-quality/repair-plans/{repair_plan_id}:verify:
    post:
      operationId: verifyMemoryQualityRepairPlan
      parameters:
        - in: path
          name: repair_plan_id
          required: true
          schema:
            type: string
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RepairPlanVerifyRequest'
      responses:
        '200':
          description: Repair plan verified
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/RepairPlan'
  /v1/admin/memory-quality/diagnostics:
    get:
      operationId: getMemoryQualityDiagnostics
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Bounded memory quality diagnostics
          content:
            application/json:
              schema:
                type: object
        '401':
          description: Missing or invalid admin API key
  /v1/admin/embedding/rebuilds:
    get:
      operationId: listAdminEmbeddingRebuilds
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          required: false
          schema:
            type: string
            enum: [pending, rebuilding, failed, current]
        - in: query
          name: requested_provider
          required: false
          schema:
            type: string
        - in: query
          name: requested_model
          required: false
          schema:
            type: string
        - in: query
          name: drifted
          required: false
          schema:
            type: boolean
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped embedding rebuild backlog inspection
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingRebuildListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/context-projections:rebuild:
    post:
      operationId: rebuildAdminContextProjection
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ContextProjectionRebuildRequest'
      responses:
        '201':
          description: Append-only context projection rebuild completed
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ContextProjection'
        '400':
          description: Invalid scoped rebuild request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/embedding/rebuilds/{memory_id}:retry:
    post:
      operationId: retryAdminEmbeddingRebuild
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingRecoveryActionRequest'
      responses:
        '200':
          description: Embedding recovery applied
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingRecoveryOutcome'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
        '409':
          description: Recovery conflict
  /v1/admin/embedding/rebuilds/{memory_id}:requeue:
    post:
      operationId: requeueAdminEmbeddingRebuild
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingRecoveryActionRequest'
      responses:
        '200':
          description: Embedding recovery applied
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingRecoveryOutcome'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
        '409':
          description: Recovery conflict
  /v1/admin/embedding/recovery-history:
    get:
      operationId: listAdminEmbeddingRecoveryHistory
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: action
          required: false
          schema:
            $ref: '#/components/schemas/EmbeddingRecoveryAction'
        - in: query
          name: actor
          required: false
          schema:
            type: string
        - in: query
          name: cutover_plan_id
          required: false
          schema:
            type: string
        - in: query
          name: occurred_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: occurred_to
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Scoped embedding recovery audit history
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingRecoveryHistoryResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/embedding/cutovers:
    get:
      operationId: listAdminEmbeddingCutoverPlans
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          required: false
          schema:
            $ref: '#/components/schemas/EmbeddingCutoverPlanStatus'
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Recent and active embedding cutover plans
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlanListResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
    post:
      operationId: createAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingCutoverPlanRequest'
      responses:
        '201':
          description: Embedding cutover plan created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlan'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/embedding/cutovers/{cutover_plan_id}:
    get:
      operationId: getAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/CutoverPlanIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: One embedding cutover plan with progress and item state
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlan'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Cutover plan not found
  /v1/admin/embedding/cutovers/{cutover_plan_id}:preflight:
    post:
      operationId: preflightAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/CutoverPlanIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Immediate embedding cutover admission report
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPreflightReport'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Cutover plan not found
  /v1/admin/embedding/cutovers/{cutover_plan_id}:activate:
    post:
      operationId: activateAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/CutoverPlanIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingCutoverActionRequest'
      responses:
        '200':
          description: Embedding cutover plan activated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlan'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Cutover plan not found
        '409':
          description: Cutover conflict
        '422':
          description: Cutover activation rejected by admission
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPreflightReport'
  /v1/admin/embedding/cutovers/{cutover_plan_id}:pause:
    post:
      operationId: pauseAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/CutoverPlanIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingCutoverActionRequest'
      responses:
        '200':
          description: Embedding cutover plan paused
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlan'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Cutover plan not found
        '409':
          description: Cutover conflict
  /v1/admin/embedding/cutovers/{cutover_plan_id}:cancel:
    post:
      operationId: cancelAdminEmbeddingCutoverPlan
      parameters:
        - $ref: '#/components/parameters/CutoverPlanIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/EmbeddingCutoverActionRequest'
      responses:
        '200':
          description: Embedding cutover plan cancelled
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingCutoverPlan'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Cutover plan not found
        '409':
          description: Cutover conflict
  /v1/admin/memories/{memory_id}/embedding:
    get:
      operationId: getAdminMemoryEmbedding
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Embedding rebuild and revision inspection for one memory
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingMemoryInspection'
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
  /v1/admin/memories/{memory_id}/embedding/recovery-history:
    get:
      operationId: listAdminMemoryEmbeddingRecoveryHistory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: action
          required: false
          schema:
            $ref: '#/components/schemas/EmbeddingRecoveryAction'
        - in: query
          name: actor
          required: false
          schema:
            type: string
        - in: query
          name: cutover_plan_id
          required: false
          schema:
            type: string
        - in: query
          name: occurred_from
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: occurred_to
          required: false
          schema:
            type: string
            format: date-time
        - in: query
          name: limit
          required: false
          schema:
            type: integer
      responses:
        '200':
          description: Recovery audit history for one memory
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/EmbeddingRecoveryHistoryResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
  /v1/admin/memories:
    post:
      operationId: createAdminMemory
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/AdminCreateMemoryRequest'
      responses:
        '201':
          description: Canonical memory was created manually
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CanonicalMemory'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/memories/{memory_id}:
    patch:
      operationId: updateAdminMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/AdminUpdateMemoryRequest'
      responses:
        '200':
          description: Canonical memory was updated manually
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CanonicalMemory'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
        '409':
          description: Expected version does not match current version
  /v1/admin/memories/{memory_id}:merge:
    post:
      operationId: mergeAdminMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/AdminMergeMemoryRequest'
      responses:
        '200':
          description: Canonical memory merge completed
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CanonicalMemory'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
        '409':
          description: Expected version does not match current version
  /v1/admin/memories/{memory_id}:reclassify:
    post:
      operationId: reclassifyAdminMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/AdminReclassifyMemoryRequest'
      responses:
        '200':
          description: Canonical memory class was updated
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/CanonicalMemory'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
        '404':
          description: Memory not found
        '409':
          description: Expected version does not match current version
  /v1/admin/memories/{memory_id}:suppress:
    post:
      operationId: suppressMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/LifecycleActionRequest'
      responses:
        '200':
          description: Memory was suppressed
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/LifecycleActionResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/memories/{memory_id}:expire:
    post:
      operationId: expireMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/LifecycleActionRequest'
      responses:
        '200':
          description: Memory was expired
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/LifecycleActionResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/admin/memories/{memory_id}:delete:
    post:
      operationId: deleteMemory
      parameters:
        - $ref: '#/components/parameters/MemoryIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/ActorHeader'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/LifecycleActionRequest'
      responses:
        '200':
          description: Memory was deleted
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/LifecycleActionResponse'
        '400':
          description: Invalid request
        '401':
          description: Missing or invalid admin API key
  /v1/workflows/runs:
    post:
      operationId: startWorkflowRun
      parameters:
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/WorkflowRunCreateRequest'
      responses:
        '201':
          description: Workflow run started or resumed by idempotency key
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PublicWorkflowRun'
        '400': {description: Invalid scoped workflow request}
        '401': {description: Missing or invalid API key}
        '404': {description: Active workflow template not found in scope}
  /v1/workflows/runs/{workflow_run_id}:
    get:
      operationId: getWorkflowRun
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped workflow run state
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PublicWorkflowRun'
        '401': {description: Missing or invalid API key}
        '404': {description: Workflow run not found in scope}
  /v1/workflows/runs/{workflow_run_id}/steps:
    post:
      operationId: recordWorkflowStep
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/WorkflowStepRecordRequest'
      responses:
        '201':
          description: Append-only workflow step record
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PublicWorkflowStepRecord'
        '400': {description: Invalid workflow step or evidence link}
        '401': {description: Missing or invalid API key}
        '404': {description: Workflow run not found in scope}
  /v1/workflows/runs/{workflow_run_id}/next-actions:
    get:
      operationId: listWorkflowNextActions
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/PublicAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          schema:
            $ref: '#/components/schemas/WorkflowNextActionStatus'
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Identifier-free next action guidance for the scoped integration
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/PublicWorkflowNextActionListResponse'
        '400': {description: Invalid query parameters}
        '401': {description: Missing or invalid API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/templates:
    get:
      operationId: listAdminWorkflowTemplates
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          schema: {$ref: '#/components/schemas/WorkflowTemplateStatus'}
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Scoped workflow templates
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowTemplateListResponse'}
        '401': {description: Missing or invalid admin API key}
    post:
      operationId: createAdminWorkflowTemplate
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: '#/components/schemas/WorkflowTemplateCreateRequest'}
      responses:
        '201':
          description: Workflow template created
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowTemplate'}
        '400': {description: Invalid bounded template contract}
        '401': {description: Missing or invalid admin API key}
  /v1/admin/workflows/templates/{workflow_template_id}:
    get:
      operationId: getAdminWorkflowTemplate
      parameters:
        - $ref: '#/components/parameters/WorkflowTemplateIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped workflow template
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowTemplate'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow template not found in scope}
    patch:
      operationId: updateAdminWorkflowTemplate
      parameters:
        - $ref: '#/components/parameters/WorkflowTemplateIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: '#/components/schemas/WorkflowTemplateUpdateRequest'}
      responses:
        '200':
          description: Workflow template updated
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowTemplate'}
        '400': {description: Invalid bounded template contract}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow template not found in scope}
  /v1/admin/workflows/templates/{workflow_template_id}/disable:
    post:
      operationId: disableAdminWorkflowTemplate
      parameters:
        - $ref: '#/components/parameters/WorkflowTemplateIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: '#/components/schemas/WorkflowActorReasonRequest'}
      responses:
        '200':
          description: Workflow template disabled
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowTemplate'}
        '400': {description: Invalid request}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow template not found in scope}
  /v1/admin/workflows/runs:
    get:
      operationId: listAdminWorkflowRuns
      parameters:
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: template_id
          schema: {type: string}
        - in: query
          name: status
          schema: {$ref: '#/components/schemas/WorkflowRunStatus'}
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Scoped workflow runs
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowRunListResponse'}
        '401': {description: Missing or invalid admin API key}
  /v1/admin/workflows/runs/{workflow_run_id}:
    get:
      operationId: getAdminWorkflowRun
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped workflow run with administrative detail
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowRun'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/runs/{workflow_run_id}/steps:
    get:
      operationId: listAdminWorkflowSteps
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      responses:
        '200':
          description: Scoped append-only workflow step records
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowStepRecordListResponse'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/runs/{workflow_run_id}/evidence-links:
    get:
      operationId: listAdminWorkflowEvidenceLinks
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          schema: {$ref: '#/components/schemas/WorkflowEvidenceLinkStatus'}
      responses:
        '200':
          description: Scoped workflow evidence links
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowEvidenceLinkListResponse'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/runs/{workflow_run_id}/diagnostics:
    get:
      operationId: listAdminWorkflowDiagnostics
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: category
          schema: {$ref: '#/components/schemas/WorkflowDiagnosticCategory'}
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Scoped bounded workflow gap diagnostics
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowGapDiagnosticListResponse'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/runs/{workflow_run_id}/next-actions:
    get:
      operationId: listAdminWorkflowNextActions
      parameters:
        - $ref: '#/components/parameters/WorkflowRunIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
        - in: query
          name: status
          schema: {$ref: '#/components/schemas/WorkflowNextActionStatus'}
        - in: query
          name: limit
          schema: {type: integer, minimum: 1, maximum: 100}
      responses:
        '200':
          description: Scoped workflow next actions including administrative detail
          content:
            application/json:
              schema: {$ref: '#/components/schemas/WorkflowNextActionListResponse'}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Workflow run not found in scope}
  /v1/admin/workflows/evidence-links/{evidence_link_id}/supersede:
    post:
      operationId: supersedeAdminWorkflowEvidenceLink
      parameters:
        - $ref: '#/components/parameters/WorkflowEvidenceLinkIDPath'
        - $ref: '#/components/parameters/AdminAPIKey'
        - $ref: '#/components/parameters/TenantHeader'
        - $ref: '#/components/parameters/ProjectHeader'
        - $ref: '#/components/parameters/NamespaceHeader'
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: '#/components/schemas/WorkflowEvidenceLinkSupersedeRequest'}
      responses:
        '202': {description: Evidence link supersession accepted with append-only history}
        '400': {description: Invalid request}
        '401': {description: Missing or invalid admin API key}
        '404': {description: Evidence link not found in scope}
components:
  responses:
    RateLimited:
      description: Opt-in per-replica admission control rejected the request before it was processed
      headers:
        Retry-After:
          description: Seconds to wait before retrying
          schema: {type: integer, minimum: 1}
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/RateLimitError'
  parameters:
    PublicAPIKey:
      in: header
      name: X-API-Key
      required: true
      schema:
        type: string
    AdminAPIKey:
      in: header
      name: X-API-Key
      required: true
      schema:
        type: string
    TenantHeader:
      in: header
      name: X-Stele-Tenant
      required: true
      schema:
        type: string
    ProjectHeader:
      in: header
      name: X-Stele-Project
      required: true
      schema:
        type: string
    NamespaceHeader:
      in: header
      name: X-Stele-Namespace
      required: true
      schema:
        type: string
    IdempotencyKeyHeader:
      in: header
      name: Idempotency-Key
      required: true
      schema:
        type: string
        maxLength: 256
    RuntimeBindingHeader:
      in: header
      name: X-Stele-Runtime-Binding
      required: true
      schema: {type: string}
    RuntimeSessionHeader:
      in: header
      name: X-Stele-Runtime-Session
      required: true
      schema: {type: string}
    ActorHeader:
      in: header
      name: X-Stele-Actor
      required: true
      schema:
        type: string
    MemoryIDPath:
      in: path
      name: memory_id
      required: true
      schema:
        type: string
    RawEventIDPath:
      in: path
      name: raw_event_id
      required: true
      schema:
        type: string
    ProofRunIDPath:
      in: path
      name: proof_run_id
      required: true
      schema:
        type: string
    SessionIDPath:
      in: path
      name: session_id
      required: true
      schema:
        type: string
    TurnIDPath:
      in: path
      name: turn_id
      required: true
      schema:
        type: string
    WorkflowTemplateIDPath:
      in: path
      name: workflow_template_id
      required: true
      schema:
        type: string
    WorkflowRunIDPath:
      in: path
      name: workflow_run_id
      required: true
      schema:
        type: string
    WorkflowEvidenceLinkIDPath:
      in: path
      name: evidence_link_id
      required: true
      schema:
        type: string
    CutoverPlanIDPath:
      in: path
      name: cutover_plan_id
      required: true
      schema:
        type: string
    PrincipalID:
      in: path
      name: principal_id
      required: true
      schema:
        type: string
    GrantID:
      in: path
      name: grant_id
      required: true
      schema:
        type: string
  schemas:
    RateLimitError:
      type: object
      additionalProperties: false
      required: [error]
      properties:
        error: {type: string, enum: [rate_limited]}
    ProviderOperationMetadata:
      type: object
      additionalProperties: false
      required: [request_id, operation_id, schema_version]
      properties:
        request_id: {type: string, maxLength: 256}
        operation_id: {type: string, maxLength: 256}
        idempotency_key: {type: string, maxLength: 256}
        event_seq: {type: integer, minimum: 0}
        schema_version: {type: string, maxLength: 64}
        memory_path: {type: string, maxLength: 512}
        precedence_version: {type: string}
        precedence_stage: {type: string}
        precedence_outcome: {type: string}
    ProviderCapabilityDocument:
      type: object
      additionalProperties: false
      required: [context_digest, context_continuity, context_turn_binding, corrections, durable_references, projections, provider_version, schema_version, operations, scope_dimensions, limits, synchronization, schema_digest, disclosure_policy_version, source_metadata_version, response_modes, disclosure_profiles, context_budget_version, context_packing_policy_version, token_budget_supported]
      properties:
        context_digest: {$ref: '#/components/schemas/ProviderContextDigestCapabilities'}
        context_continuity: {$ref: '#/components/schemas/ProviderContextContinuityCapabilities'}
        context_turn_binding: {$ref: '#/components/schemas/ProviderContextTurnBindingCapabilities'}
        corrections: {$ref: '#/components/schemas/ProviderCorrectionCapabilities'}
        durable_references: {$ref: '#/components/schemas/ProviderDurableReferenceCapabilities'}
        projections: {$ref: '#/components/schemas/ProviderProjectionCapabilities'}
        context_budget_version: {type: string, enum: [context-budget-v1]}
        context_packing_policy_version: {type: string, enum: [context-packing-v1], description: Fixed deterministic admission and conservative accounting-reserve policy identity; not a context digest or privileged ranking-plan identity.}
        token_budget_supported: {type: boolean, enum: [false], description: Byte allocations are not model token budgets; token/tokenizer request fields are rejected.}
        disclosure_policy_version: {type: string, enum: [context-disclosure-v1]}
        source_metadata_version: {type: string, enum: [source-metadata-v1]}
        response_modes: {type: array, items: {type: string, enum: [reference_only, bounded_content]}}
        disclosure_profiles: {type: array, items: {type: string, enum: [memory-reference-v1, memory-content-v1]}}
        provider_version: {type: string}
        schema_version: {type: string}
        service_version: {type: string}
        build_id: {type: string}
        operations: {type: array, maxItems: 32, items: {type: string}}
        scope_dimensions: {type: array, maxItems: 16, items: {type: string}}
        limits: {$ref: '#/components/schemas/ProviderLimits'}
        synchronization:
          type: object
          additionalProperties: false
          required: [enabled, contract_version, transports, event_kinds, max_batch_events, max_snapshot_bytes, max_cursor_bytes, retention_window_hours]
          properties:
            enabled: {type: boolean}
            contract_version: {type: string, maxLength: 64}
            transports: {type: array, maxItems: 8, items: {type: string, maxLength: 64}}
            event_kinds: {type: array, maxItems: 64, items: {type: string, maxLength: 64}}
            max_batch_events: {type: integer, minimum: 1, maximum: 1000}
            max_snapshot_bytes: {type: integer, minimum: 1, maximum: 4194304}
            max_cursor_bytes: {type: integer, minimum: 1, maximum: 512}
            retention_window_hours: {type: integer, minimum: 1}
        schema_digest: {type: string}
    ProviderLimits:
      type: object
      additionalProperties: false
      required: [max_event_bytes, max_intent_bytes, max_retrieval_results, max_context_items, max_context_content_bytes, max_context_bytes, max_citations, max_metadata_bytes]
      description: Resolved independent service ceilings. Invalid settings fail startup. Omitted content configuration inherits the resolved response ceiling; explicit content zero is valid, and content must not exceed response bytes. Retrieval-result limits retain their separate meaning.
      properties:
        max_event_bytes: {type: integer, minimum: 1, maximum: 1048576, default: 1048576}
        max_intent_bytes: {type: integer, minimum: 1, maximum: 1048576, default: 1048576}
        max_retrieval_results: {type: integer, minimum: 1, maximum: 1000, default: 100}
        max_context_items: {type: integer, minimum: 1, maximum: 1000, default: 100, description: Maximum returned context item placements.}
        max_context_content_bytes: {type: integer, minimum: 0, maximum: 4194304, description: Returned UTF-8 content-byte ceiling; inherits max_context_bytes when unconfigured (1048576 by default).}
        max_context_bytes: {type: integer, minimum: 1, maximum: 4194304, default: 1048576, description: Complete uncompressed context JSON body-byte ceiling including accounting.}
        max_citations: {type: integer, minimum: 1, maximum: 1000, default: 100, description: Unique canonical citation-identity ceiling.}
        max_metadata_bytes: {type: integer, minimum: 1, maximum: 1048576, default: 65536}
    ReasoningCapability:
      type: object
      additionalProperties: false
      required: [provider_version, service_version, build_id, schema_version, schema_digest, enabled, mode, operations, limits]
      properties:
        provider_version: {type: string, maxLength: 128}
        model: {type: string, maxLength: 256}
        service_version: {type: string, maxLength: 128}
        build_id: {type: string, maxLength: 128}
        schema_version: {type: string, maxLength: 128}
        schema_digest: {type: string, maxLength: 128}
        enabled: {type: boolean}
        mode: {type: string, enum: [disabled, offline, shadow, live]}
        operations: {type: array, maxItems: 16, items: {type: string, maxLength: 128}}
        limits:
          type: object
          additionalProperties: false
          required: [max_input_bytes, max_output_bytes, max_evidence, max_metadata_bytes, max_operation_bytes, max_concurrent, max_deadline_seconds]
          properties:
            max_input_bytes: {type: integer, minimum: 1, maximum: 1048576}
            max_output_bytes: {type: integer, minimum: 1, maximum: 1048576}
            max_evidence: {type: integer, minimum: 1, maximum: 1000}
            max_metadata_bytes: {type: integer, minimum: 1, maximum: 1048576}
            max_operation_bytes: {type: integer, minimum: 1, maximum: 1024}
            max_concurrent: {type: integer, minimum: 1, maximum: 128}
            max_deadline_seconds: {type: integer, minimum: 1, maximum: 3600}
    ProviderRuntimeInitialization:
      type: object
      additionalProperties: false
      required: [scope, agent_id, session_id]
      properties:
        scope: {$ref: '#/components/schemas/Scope'}
        agent_id: {type: string, maxLength: 256}
        session_id: {type: string, maxLength: 256}
        conversation_id: {type: string, maxLength: 256}
        provider_instance_id: {type: string, maxLength: 256}
    ProviderRuntimeBinding:
      type: object
      required: [binding_id, scope, agent_id, session_id, provider_instance_id, expires_at]
      properties:
        binding_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        agent_id: {type: string}
        session_id: {type: string}
        conversation_id: {type: string}
        provider_instance_id: {type: string}
        expires_at: {type: string, format: date-time}
    ProviderEventRequest:
      type: object
      additionalProperties: false
      required: [metadata, event_type, content]
      properties:
        source_metadata: {$ref: '#/components/schemas/SourceMetadata', description: 'Optional source disclosure labels. Omission defaults to untrusted/restricted and is excluded from public retrieval and context.'}
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        event_type: {type: string}
        content: {type: string}
        memory_path: {type: string, maxLength: 512}
        metadata_map: {type: object}
    ProviderSyncRequest:
      type: object
      additionalProperties: false
      required: [schema_version]
      properties:
        schema_version: {type: string, maxLength: 64}
        cursor: {type: string, maxLength: 512}
        max_events: {type: integer, minimum: 1, maximum: 1000}
        max_snapshot_bytes: {type: integer, minimum: 1, maximum: 4194304}
    ProviderSyncEvent:
      type: object
      required: [sequence, replay_id, kind, schema_version, source_watermark, available]
      properties:
        sequence: {type: integer, minimum: 1}
        replay_id: {type: string, maxLength: 128}
        kind: {type: string, maxLength: 64}
        schema_version: {type: string, maxLength: 64}
        source_watermark: {type: string, maxLength: 128}
        payload: {type: object}
        available: {type: boolean}
    ProviderSyncResponse:
      type: object
      required: [schema_version, status, sync_id, sync_complete]
      properties:
        schema_version: {type: string, maxLength: 64}
        status: {type: string, enum: [snapshot, delta, complete, resync_required]}
        sync_id: {type: string, maxLength: 128}
        snapshot: {type: object}
        events: {type: array, maxItems: 1000, items: {$ref: '#/components/schemas/ProviderSyncEvent'}}
        cursor: {type: string, maxLength: 512}
        next_cursor: {type: string, maxLength: 512}
        sync_complete: {type: boolean}
        reason: {type: string, maxLength: 64}
    ProviderEventResponse:
      type: object
      required: [event_id, replayed, metadata]
      properties:
        event_id: {type: string}
        replayed: {type: boolean}
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
    ProviderIntentRequest:
      type: object
      additionalProperties: false
      required: [metadata, intent]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        intent: {$ref: '#/components/schemas/MemoryIntentRequest'}
    ProviderRetrieveRequest:
      type: object
      additionalProperties: false
      required: [metadata, input]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        input: {$ref: '#/components/schemas/ProviderRetrieveInput'}
    ProviderRetrieveInput:
      type: object
      additionalProperties: false
      required: [query]
      properties:
        query: {type: string, minLength: 1}
        path: {type: string, maxLength: 512}
        path_prefix: {type: string, maxLength: 512}
        query_embedding: {type: array, items: {type: number}}
        classes: {type: array, items: {type: string, enum: [profile, episodic, procedural, summary, relation]}}
        time_from: {type: string, format: date-time}
        time_to: {type: string, format: date-time}
        top_k: {type: integer, minimum: 1}
        include_summaries: {type: boolean, default: false}
        include_relations: {type: boolean, default: false}
        as_of: {type: string, format: date-time}
        valid_from: {type: string, format: date-time}
        valid_to: {type: string, format: date-time}
        disclosure_profile: {type: string, enum: [memory-reference-v1, memory-content-v1], description: Defaults to the current grant's configured profile.}
        response_mode: {type: string, enum: [reference_only, bounded_content], default: reference_only}
    ProviderContextRequest:
      type: object
      additionalProperties: false
      required: [metadata, input]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        input: {$ref: '#/components/schemas/ProviderContextInput'}
    ProviderIntentResponse:
      type: object
      required: [metadata, result]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        result: {type: object}
        citations: {type: array, items: {$ref: '#/components/schemas/ProviderCitation'}}
    ProviderOperationResponse:
      type: object
      required: [metadata, result]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        result: {type: object}
        citations: {type: array, items: {$ref: '#/components/schemas/ProviderCitation'}}
    ProviderRetrieveResponse:
      type: object
      additionalProperties: false
      required: [metadata, result, citations]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        result: {$ref: '#/components/schemas/ProviderRetrieveResult'}
        citations: {type: array, items: {$ref: '#/components/schemas/ProviderCitation'}}
    ProviderRetrieveResult:
      type: object
      additionalProperties: false
      required: [disclosure_profile, response_mode, matches]
      properties:
        disclosure_profile: {type: string, enum: [memory-reference-v1, memory-content-v1]}
        response_mode: {type: string, enum: [reference_only, bounded_content]}
        matches: {type: array, items: {$ref: '#/components/schemas/ProviderRetrieveMatch'}}
    ProviderRetrieveMatch:
      type: object
      additionalProperties: false
      required: [memory_id, memory_path, class, state, version, source_metadata]
      properties:
        memory_id: {type: string, maxLength: 128}
        memory_path: {type: string, maxLength: 512}
        class: {type: string, enum: [profile, episodic, procedural, summary, relation]}
        state: {type: string, enum: [active]}
        version: {type: integer, minimum: 1}
        source_metadata: {$ref: '#/components/schemas/SourceMetadata'}
        content: {type: string, description: Present only with authorized memory-content-v1 and explicit bounded_content.}
    ProviderTurnRequest:
      type: object
      additionalProperties: false
      required: [metadata, input]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        input: {$ref: '#/components/schemas/ProviderTurnInput'}
    ProviderTurnInput:
      type: object
      additionalProperties: false
      required: [query]
      properties:
        query: {type: string, minLength: 1}
        idempotency_key: {type: string, maxLength: 128}
        context_budget: {type: integer, minimum: 0, description: 'Maximum context item placements; not tokens.'}
        include_relations: {type: boolean, default: false}
        disclosure_profile: {type: string, enum: [memory-reference-v1, memory-content-v1], description: Defaults to the current grant's configured profile.}
        response_mode: {type: string, enum: [reference_only, bounded_content], default: reference_only}
    ProviderTurnResponse:
      type: object
      additionalProperties: false
      required: [metadata, result]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        result: {$ref: '#/components/schemas/ProviderTurnResult'}
    ProviderTurnResult:
      type: object
      additionalProperties: false
      required: [turn_id, session_id, status, disclosure_profile, response_mode, context_evidence]
      properties:
        turn_id: {type: string, maxLength: 128}
        session_id: {type: string, maxLength: 128}
        status: {$ref: '#/components/schemas/MemorySessionTurnStatus'}
        disclosure_profile: {type: string, enum: [memory-reference-v1, memory-content-v1]}
        response_mode: {type: string, enum: [reference_only, bounded_content]}
        context_evidence: {$ref: '#/components/schemas/ProviderTurnContextEvidence'}
    ProviderTurnContextEvidence:
      type: object
      additionalProperties: false
      required: [memory_ids, citations]
      properties:
        memory_ids: {type: array, maxItems: 100, items: {type: string, maxLength: 128}}
        citations: {type: array, maxItems: 100, items: {type: string, maxLength: 128}}
        summary: {type: string, maxLength: 4096, description: Present only with authorized memory-content-v1 and explicit bounded_content.}
    ProviderTurnOutcomeRequest:
      type: object
      additionalProperties: false
      required: [metadata, input]
      properties:
        metadata: {$ref: '#/components/schemas/ProviderOperationMetadata'}
        input: {type: object}
    ProviderCitation:
      type: object
      required: [source_kind, reference, availability]
      properties:
        source_kind: {type: string}
        reference: {type: string}
        version: {type: string}
        watermark: {type: string}
        availability: {type: string}
    ProviderError:
      type: object
      required: [category, code, message, retryable]
      properties:
        category: {type: string, enum: [authentication, scope, compatibility, validation, conflict, lifecycle, stale, dependency, retryable, resync_required]}
        code: {type: string, maxLength: 64}
        message: {type: string, maxLength: 256}
        retryable: {type: boolean}
        supported_versions: {type: array, maxItems: 16, items: {type: string, maxLength: 64}}
    ProviderErrorResponse:
      type: object
      additionalProperties: false
      required: [error]
      properties:
        error: {$ref: '#/components/schemas/ProviderError'}
    Principal:
      type: object
      required: [id, role, status, label, created_at]
      properties:
        id: {type: string}
        role: {type: string, enum: [public, admin]}
        status: {type: string, enum: [active, disabled]}
        label: {type: string, maxLength: 128}
        expires_at: {type: string, format: date-time}
        created_at: {type: string, format: date-time}
        updated_at: {type: string, format: date-time}
    CredentialProjection:
      type: object
      required: [id, principal_id, status, credential_id, created_at]
      properties:
        id: {type: string}
        principal_id: {type: string}
        status: {type: string, enum: [active, disabled, revoked]}
        credential_id: {type: string}
        expires_at: {type: string, format: date-time}
        created_at: {type: string, format: date-time}
        disabled_at: {type: string, format: date-time}
    ScopeGrant:
      type: object
      required: [id, principal_id, scope, status, access_mode, created_at]
      properties:
        id: {type: string}
        principal_id: {type: string}
        scope:
          type: object
          required: [tenant, project, namespace]
          properties:
            tenant: {type: string}
            project: {type: string}
            namespace: {type: string}
        status: {type: string, enum: [active, revoked]}
        access_mode: {type: string, enum: [read_only, read_write]}
        created_at: {type: string, format: date-time}
        revoked_at: {type: string, format: date-time}
        disclosure: {$ref: '#/components/schemas/DisclosureEntitlements'}
    AuditRecord:
      type: object
      required: [id, action, result, created_at]
      properties:
        id: {type: string}
        principal_id: {type: string}
        credential_id: {type: string}
        scope:
          type: object
          required: [tenant, project, namespace]
          properties:
            tenant: {type: string}
            project: {type: string}
            namespace: {type: string}
        action: {type: string}
        result: {type: string}
        actor: {type: string, maxLength: 128}
        reason: {type: string, maxLength: 512}
        created_at: {type: string, format: date-time}
    PrincipalCreateRequest:
      type: object
      required: [role, label]
      properties:
        role: {type: string, enum: [public, admin]}
        label: {type: string, maxLength: 128}
        actor: {type: string, maxLength: 128}
        reason: {type: string, maxLength: 256}
    PrincipalLifecycleRequest:
      type: object
      properties:
        actor: {type: string, maxLength: 128}
        reason: {type: string, maxLength: 256}
    GrantCreateRequest:
      type: object
      required: [tenant, project, namespace]
      properties:
        tenant: {type: string}
        project: {type: string}
        namespace: {type: string}
        access_mode: {type: string, enum: [read_only, read_write], default: read_write}
        actor: {type: string, maxLength: 128}
        reason: {type: string, maxLength: 256}
    IssuedCredential:
      type: object
      required: [credential, credential_secret]
      properties:
        credential:
          $ref: '#/components/schemas/CredentialProjection'
        credential_secret:
          type: string
          description: Returned exactly once and never available through inspection endpoints
    IssuedPrincipal:
      type: object
      required: [principal, credential, grants, credential_secret]
      properties:
        principal:
          $ref: '#/components/schemas/Principal'
        credential:
          $ref: '#/components/schemas/CredentialProjection'
        grants:
          type: array
          items:
            $ref: '#/components/schemas/ScopeGrant'
        credential_secret:
          type: string
          description: Returned exactly once and never persisted or logged
    PrincipalListResponse:
      type: object
      required: [principals]
      properties:
        principals:
          type: array
          items:
            $ref: '#/components/schemas/Principal'
    GrantListResponse:
      type: object
      required: [grants]
      properties:
        grants:
          type: array
          items:
            $ref: '#/components/schemas/ScopeGrant'
    AccessAuditResponse:
      type: object
      required: [audit]
      properties:
        audit:
          type: array
          items:
            $ref: '#/components/schemas/AuditRecord'
    WorkflowTemplateStatus:
      type: string
      enum: [active, disabled]
    WorkflowRunStatus:
      type: string
      enum: [running, completed, blocked, expired, abandoned]
    WorkflowStepKind:
      type: string
      enum: [session_started, context_requested, turn_outcome_recorded, session_verification_recorded, usefulness_feedback_recorded, task_evaluation_recorded, quality_checked, repair_reviewed, ranking_rollout_checked, conformance_checked, readiness_checked, recovery_verified]
    WorkflowStepRequirement:
      type: string
      enum: [required, optional, repeatable]
    WorkflowStepStatus:
      type: string
      enum: [pending, satisfied, blocked, stale, invalid]
    WorkflowStepResult:
      type: string
      enum: [recorded, duplicate, out_of_order, rejected]
    WorkflowEvidenceKind:
      type: string
      enum: [session, turn, context, outcome, verification, usefulness_feedback, task_evaluation, proof, quality_finding, repair_plan, ranking_rollout, conformance_run, readiness_report, incident, recovery_verification, opaque]
    WorkflowEvidenceSource:
      type: string
      enum: [public_api, admin_api, worker, scheduler, opaque]
    WorkflowEvidenceLinkStatus:
      type: string
      enum: [active, superseded, invalid]
    WorkflowDiagnosticCategory:
      type: string
      enum: [missing, stale, out_of_order, duplicate, hidden, opaque_only, contradictory, invalid, subject_missing, insufficient_evidence, out_of_scope]
    WorkflowReadinessImpact:
      type: string
      enum: [ready, degraded, unknown, blocked]
    WorkflowNextActionCategory:
      type: string
      enum: [start_session, request_context, record_outcome, record_verification, record_feedback, record_task_evaluation, run_scope_proof, inspect_quality, review_repair, check_ranking_rollout, run_conformance, read_readiness, verify_recovery, none]
    WorkflowRouteCategory:
      type: string
      enum: [memory_sessions, memory_session_outcome, memory_session_verification, usefulness_feedback, task_evaluations, admin_scope_proofs, admin_quality, admin_repair, admin_ranking_rollouts, admin_conformance, admin_readiness, admin_recovery, none]
    WorkflowNextActionStatus:
      type: string
      enum: [open, satisfied, superseded]
    WorkflowIntegrationKind:
      type: string
      enum: [agent_turn, agent_task, integration_job]
    WorkflowCompletionPolicy:
      type: string
      enum: [strict, permissive]
    WorkflowTemplateStepRequest:
      type: object
      required: [kind, requirement, allowed_evidence, minimum_count, freshness_window, completion_window, position]
      properties:
        kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        requirement: {$ref: '#/components/schemas/WorkflowStepRequirement'}
        allowed_evidence:
          type: array
          minItems: 1
          items: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        minimum_count: {type: integer, minimum: 1}
        requires_internal: {type: boolean}
        freshness_window: {type: string, description: Go duration of at least one minute}
        completion_window: {type: string, description: Go duration of at least one minute}
        position: {type: integer, minimum: 1}
        metadata: {type: object, additionalProperties: true}
    WorkflowTemplateCreateRequest:
      type: object
      required: [steps, integration_kind, completion_policy, actor, reason]
      properties:
        steps:
          type: array
          minItems: 1
          items: {$ref: '#/components/schemas/WorkflowTemplateStepRequest'}
        integration_kind: {$ref: '#/components/schemas/WorkflowIntegrationKind'}
        completion_policy: {$ref: '#/components/schemas/WorkflowCompletionPolicy'}
        actor: {type: string}
        reason: {type: string}
        metadata: {type: object, additionalProperties: true}
    WorkflowTemplateUpdateRequest:
      allOf:
        - $ref: '#/components/schemas/WorkflowTemplateCreateRequest'
    WorkflowActorReasonRequest:
      type: object
      required: [actor, reason]
      properties:
        actor: {type: string}
        reason: {type: string}
    WorkflowRunCreateRequest:
      type: object
      required: [template_id, idempotency_key, actor, reason]
      properties:
        template_id: {type: string}
        idempotency_key: {type: string}
        actor: {type: string}
        reason: {type: string}
        metadata: {type: object, additionalProperties: true}
        expires_at: {type: string, format: date-time}
    WorkflowEvidenceLinkRequest:
      type: object
      required: [kind, source]
      properties:
        kind: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        source: {$ref: '#/components/schemas/WorkflowEvidenceSource'}
        target_id: {type: string}
        opaque_token: {type: string}
        metadata: {type: object, additionalProperties: true}
    WorkflowStepRecordRequest:
      type: object
      required: [kind, actor, reason]
      properties:
        kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        actor: {type: string}
        reason: {type: string}
        observed_at: {type: string, format: date-time}
        metadata: {type: object, additionalProperties: true}
        evidence_links:
          type: array
          items: {$ref: '#/components/schemas/WorkflowEvidenceLinkRequest'}
    WorkflowTemplateStep:
      type: object
      required: [id, template_id, scope, kind, requirement, allowed_evidence, minimum_count, requires_internal, freshness_window, completion_window, position, created_at]
      properties:
        id: {type: string}
        template_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        requirement: {$ref: '#/components/schemas/WorkflowStepRequirement'}
        allowed_evidence: {type: array, items: {$ref: '#/components/schemas/WorkflowEvidenceKind'}}
        minimum_count: {type: integer}
        requires_internal: {type: boolean}
        freshness_window: {type: integer, description: Duration in nanoseconds}
        completion_window: {type: integer, description: Duration in nanoseconds}
        position: {type: integer}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
    WorkflowTemplate:
      type: object
      required: [id, scope, status, integration_kind, completion_policy, actor, reason, created_at, updated_at]
      properties:
        id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        status: {$ref: '#/components/schemas/WorkflowTemplateStatus'}
        steps: {type: array, items: {$ref: '#/components/schemas/WorkflowTemplateStep'}}
        integration_kind: {$ref: '#/components/schemas/WorkflowIntegrationKind'}
        completion_policy: {$ref: '#/components/schemas/WorkflowCompletionPolicy'}
        actor: {type: string}
        reason: {type: string}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
        updated_at: {type: string, format: date-time}
        disabled_at: {type: string, format: date-time}
    WorkflowRun:
      type: object
      required: [id, template_id, scope, status, integration_kind, idempotency_key, actor, reason, created_at, updated_at, started_at]
      properties:
        id: {type: string}
        template_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        status: {$ref: '#/components/schemas/WorkflowRunStatus'}
        integration_kind: {$ref: '#/components/schemas/WorkflowIntegrationKind'}
        idempotency_key: {type: string}
        actor: {type: string}
        reason: {type: string}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
        updated_at: {type: string, format: date-time}
        started_at: {type: string, format: date-time}
        completed_at: {type: string, format: date-time}
        expires_at: {type: string, format: date-time}
    PublicWorkflowRun:
      type: object
      required: [status, integration_kind, created_at, updated_at, started_at]
      properties:
        id: {type: string}
        status: {$ref: '#/components/schemas/WorkflowRunStatus'}
        integration_kind: {$ref: '#/components/schemas/WorkflowIntegrationKind'}
        created_at: {type: string, format: date-time}
        updated_at: {type: string, format: date-time}
        started_at: {type: string, format: date-time}
        completed_at: {type: string, format: date-time}
        expires_at: {type: string, format: date-time}
    WorkflowEvidenceLink:
      type: object
      required: [id, run_id, scope, kind, status, source, created_at]
      properties:
        id: {type: string}
        run_id: {type: string}
        step_record_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        kind: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        status: {$ref: '#/components/schemas/WorkflowEvidenceLinkStatus'}
        source: {$ref: '#/components/schemas/WorkflowEvidenceSource'}
        target_id: {type: string}
        opaque_token: {type: string}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
        superseded_at: {type: string, format: date-time}
    WorkflowStepRecord:
      type: object
      required: [id, run_id, scope, kind, status, result, actor, reason, observed_at, created_at]
      properties:
        id: {type: string}
        run_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        status: {$ref: '#/components/schemas/WorkflowStepStatus'}
        result: {$ref: '#/components/schemas/WorkflowStepResult'}
        actor: {type: string}
        reason: {type: string}
        metadata: {type: object, additionalProperties: true}
        observed_at: {type: string, format: date-time}
        created_at: {type: string, format: date-time}
    PublicWorkflowStepRecord:
      type: object
      required: [kind, status, result, observed_at, created_at]
      properties:
        kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        status: {$ref: '#/components/schemas/WorkflowStepStatus'}
        result: {$ref: '#/components/schemas/WorkflowStepResult'}
        observed_at: {type: string, format: date-time}
        created_at: {type: string, format: date-time}
        evidence_links: {type: array, items: {$ref: '#/components/schemas/WorkflowEvidenceLink'}}
    WorkflowGapDiagnostic:
      type: object
      required: [id, run_id, scope, step_kind, evidence_kind, category, readiness_impact, created_at]
      properties:
        id: {type: string}
        run_id: {type: string}
        step_record_id: {type: string}
        evidence_link_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        step_kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        evidence_kind: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        category: {$ref: '#/components/schemas/WorkflowDiagnosticCategory'}
        readiness_impact: {$ref: '#/components/schemas/WorkflowReadinessImpact'}
        status: {type: string}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
        resolved_at: {type: string, format: date-time}
    WorkflowNextAction:
      type: object
      required: [id, run_id, scope, category, step_kind, evidence_kind, route_category, status, created_at]
      properties:
        id: {type: string}
        run_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        category: {$ref: '#/components/schemas/WorkflowNextActionCategory'}
        step_kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        evidence_kind: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        route_category: {$ref: '#/components/schemas/WorkflowRouteCategory'}
        status: {$ref: '#/components/schemas/WorkflowNextActionStatus'}
        metadata: {type: object, additionalProperties: true}
        created_at: {type: string, format: date-time}
        resolved_at: {type: string, format: date-time}
    PublicWorkflowNextAction:
      type: object
      required: [category, step_kind, evidence_kind, route_category, status]
      properties:
        category: {$ref: '#/components/schemas/WorkflowNextActionCategory'}
        step_kind: {$ref: '#/components/schemas/WorkflowStepKind'}
        evidence_kind: {$ref: '#/components/schemas/WorkflowEvidenceKind'}
        route_category: {$ref: '#/components/schemas/WorkflowRouteCategory'}
        status: {$ref: '#/components/schemas/WorkflowNextActionStatus'}
    WorkflowTemplateListResponse:
      type: object
      required: [templates]
      properties:
        templates: {type: array, items: {$ref: '#/components/schemas/WorkflowTemplate'}}
    WorkflowRunListResponse:
      type: object
      required: [runs]
      properties:
        runs: {type: array, items: {$ref: '#/components/schemas/WorkflowRun'}}
    WorkflowStepRecordListResponse:
      type: object
      required: [steps]
      properties:
        steps: {type: array, items: {$ref: '#/components/schemas/WorkflowStepRecord'}}
    WorkflowEvidenceLinkListResponse:
      type: object
      required: [evidence_links]
      properties:
        evidence_links: {type: array, items: {$ref: '#/components/schemas/WorkflowEvidenceLink'}}
    WorkflowGapDiagnosticListResponse:
      type: object
      required: [diagnostics]
      properties:
        diagnostics: {type: array, items: {$ref: '#/components/schemas/WorkflowGapDiagnostic'}}
    WorkflowNextActionListResponse:
      type: object
      required: [next_actions]
      properties:
        next_actions: {type: array, items: {$ref: '#/components/schemas/WorkflowNextAction'}}
    PublicWorkflowNextActionListResponse:
      type: object
      required: [next_actions]
      properties:
        next_actions: {type: array, items: {$ref: '#/components/schemas/PublicWorkflowNextAction'}}
    WorkflowEvidenceLinkSupersedeRequest:
      allOf:
        - $ref: '#/components/schemas/WorkflowActorReasonRequest'
    MemoryIntentRequest:
      type: object
      required: [type, reason, operation_id, idempotency_key]
      properties:
        type:
          type: string
          enum: [remember, update, forget, contradiction, feedback]
        memory_path:
          type: string
          maxLength: 512
        target_memory_id: {type: string}
        target_version: {type: integer, minimum: 1}
        content: {type: string}
        reason: {type: string, maxLength: 256}
        operation_id: {type: string, maxLength: 256}
        idempotency_key: {type: string, maxLength: 256}
        provenance:
          type: object
          additionalProperties: true
        target_insight_id: {type: string, maxLength: 256}
        evidence:
          type: array
          maxItems: 16
          items: {$ref: '#/components/schemas/MemoryIntentEvidence'}
    MemoryIntentRecord:
      type: object
      required: [id, scope, type, status, actor, reason, request_id, operation_id, idempotency_key, created_at]
      properties:
        id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        type: {type: string, enum: [remember, update, forget, contradiction, feedback]}
        status: {type: string, enum: [pending, accepted, candidate, active, suppressed, rejected, failed, replayed]}
        target_memory_id: {type: string}
        target_version: {type: integer}
        content: {type: string}
        actor: {type: string}
        reason: {type: string}
        request_id: {type: string}
        operation_id: {type: string}
        idempotency_key: {type: string}
        target_insight_id: {type: string}
        request_fingerprint: {type: string}
        evidence: {type: array, items: {$ref: '#/components/schemas/MemoryIntentEvidence'}}
        correction_attribution: {$ref: '#/components/schemas/MemoryIntentCorrectionAttribution'}
        created_at: {type: string, format: date-time}
    MemoryIntentCorrectionAttribution:
      type: object
      additionalProperties: false
      required: [projection_id, source_revision, state]
      properties:
        projection_id: {type: string, format: uuid}
        source_revision: {type: integer, minimum: 2}
        state: {type: string, enum: [verified]}
    MemoryIntentEvidence:
      type: object
      required: [scope, kind, id]
      properties:
        scope: {$ref: '#/components/schemas/Scope'}
        kind: {type: string, maxLength: 256}
        id: {type: string, maxLength: 256}
        version: {type: integer, minimum: 0}
    MemoryIntentHistory:
      type: object
      required: [intent, transitions]
      properties:
        intent: {$ref: '#/components/schemas/MemoryIntentRecord'}
        transitions:
          type: array
          items: {$ref: '#/components/schemas/MemoryIntentTransition'}
    MemoryIntentTransition:
      type: object
      required: [intent_id, scope, sequence, to_status, actor, reason, diagnostic_category, occurred_at]
      properties:
        intent_id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        sequence: {type: integer, minimum: 1}
        from_status: {type: string}
        to_status: {type: string, enum: [pending, accepted, candidate, active, suppressed, rejected, failed, replayed]}
        actor: {type: string, maxLength: 256}
        reason: {type: string, maxLength: 2048}
        diagnostic_category: {type: string, enum: [accepted, pending, rejected, suppressed, failed, replayed, scope_denied, target_stale, evidence_incomplete, policy_disabled, retry_exhausted, rolled_back]}
        work_reference: {type: string, maxLength: 256}
        outcome_reference: {type: string, maxLength: 256}
        occurred_at: {type: string, format: date-time}
    ReflectionReviewRequest:
      type: object
      required: [candidate_id, decision, reason, policy_version]
      properties:
        candidate_id: {type: string}
        decision: {type: string, enum: [accept, suppress, reject, request_more_evidence]}
        reason: {type: string, maxLength: 256}
        policy_version: {type: string, maxLength: 128}
    ReflectionReviewRecord:
      type: object
      required: [id, scope, candidate_id, decision, reviewer, reason, policy_version, created_at]
      properties:
        id: {type: string}
        scope: {$ref: '#/components/schemas/Scope'}
        candidate_id: {type: string}
        decision: {type: string, enum: [accept, suppress, reject, request_more_evidence]}
        reviewer: {type: string}
        reason: {type: string}
        policy_version: {type: string}
        created_at: {type: string, format: date-time}
    Scope:
      type: object
      required:
        - tenant
        - project
        - namespace
      properties:
        tenant:
          type: string
        project:
          type: string
        namespace:
          type: string
    HealthStatus:
      type: string
      enum: [healthy, degraded, unhealthy, unknown, stale]
    ReadinessStatus:
      type: string
      enum: [ready, degraded, unknown, blocked]
    Severity:
      type: string
      enum: [info, warning, critical]
    HealthComponent:
      type: string
      enum: [runtime, backlog, dependency, proof, session, feedback, task, repair, ranking_rollout, conformance, workflow, capacity_load, backup_restore]
    ReasonCategory:
      type: string
      enum: [runtime_ready, backlog_pressure, capacity_within_thresholds, capacity_threshold_exceeded, backup_restore_fresh, backup_restore_stale, conformance_missing_evidence, workflow_gap, unknown]
    IncidentStatus:
      type: string
      enum: [open, acknowledged, suppressed, resolved]
    IncidentAction:
      type: string
      enum: [acknowledge, suppress, resolve, reopen, verify]
    AlertAdapterKind:
      type: string
      enum: [disabled, stdout, webhook]
    AlertDeliveryResult:
      type: string
      enum: [disabled, skipped, success, retry, failed]
    ConformanceProfileStatus:
      type: string
      enum: [active, disabled]
    ConformanceResult:
      type: string
      enum: [passed, degraded, failed, unknown]
    ExpectedEvidenceKind:
      type: string
      enum: [session, context, outcome, verification, usefulness_feedback, task_evaluation, proof, repair, ranking_rollout, workflow]
    MissingEvidenceCategory:
      type: string
      enum: [session_without_outcome, turn_without_context, verification_missing, feedback_without_subject, task_evaluation_missing_evidence, repair_without_verification, rollout_without_dry_run, workflow_incomplete, out_of_scope, stale, opaque_only, contradictory, hidden]
    RecoveryVerificationTarget:
      type: string
      enum: [incident, alert_candidate, conformance_run, repair_result, ranking_rollback, proof_run, session_verification, capacity_load_proof, backup_restore_proof, workflow_run]
    RunbookHintCategory:
      type: string
      enum: [review_backlog, review_repair, review_conformance_profile, review_capacity_proof, review_backup_restore_proof, review_alert_delivery, review_workflow]
    HealthObservation:
      type: object
      properties:
        status:
          $ref: '#/components/schemas/HealthStatus'
        severity:
          $ref: '#/components/schemas/Severity'
        reason:
          $ref: '#/components/schemas/ReasonCategory'
        observed_at:
          type: string
          format: date-time
        fresh_through:
          type: string
          format: date-time
        evidence:
          type: object
          additionalProperties: true
    HealthEvaluationCreateRequest:
      type: object
      properties:
        runtime_readiness:
          $ref: '#/components/schemas/HealthObservation'
        backlog_state:
          $ref: '#/components/schemas/HealthObservation'
        embedding_health:
          $ref: '#/components/schemas/HealthObservation'
        proof_session_verdict:
          $ref: '#/components/schemas/HealthObservation'
        usefulness_feedback:
          $ref: '#/components/schemas/HealthObservation'
        task_evaluation_summary:
          $ref: '#/components/schemas/HealthObservation'
        repair_status:
          $ref: '#/components/schemas/HealthObservation'
        ranking_rollout_state:
          $ref: '#/components/schemas/HealthObservation'
        conformance_status:
          $ref: '#/components/schemas/HealthObservation'
        workflow_health:
          $ref: '#/components/schemas/HealthObservation'
        capacity_load_proof:
          $ref: '#/components/schemas/HealthObservation'
        backup_restore_proof:
          $ref: '#/components/schemas/HealthObservation'
    HealthComponentSummary:
      type: object
      properties:
        id:
          type: string
        evaluation_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        component:
          $ref: '#/components/schemas/HealthComponent'
        status:
          $ref: '#/components/schemas/HealthStatus'
        severity:
          $ref: '#/components/schemas/Severity'
        reason:
          $ref: '#/components/schemas/ReasonCategory'
        observed_at:
          type: string
          format: date-time
        fresh_through:
          type: string
          format: date-time
        evidence:
          type: object
          additionalProperties: true
    HealthEvaluation:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/HealthStatus'
        severity:
          $ref: '#/components/schemas/Severity'
        reason:
          $ref: '#/components/schemas/ReasonCategory'
        components:
          type: array
          items:
            $ref: '#/components/schemas/HealthComponentSummary'
        created_at:
          type: string
          format: date-time
    HealthEvaluationListResponse:
      type: object
      required:
        - health_evaluations
      properties:
        health_evaluations:
          type: array
          items:
            $ref: '#/components/schemas/HealthEvaluation'
    Incident:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/IncidentStatus'
        severity:
          $ref: '#/components/schemas/Severity'
        component:
          $ref: '#/components/schemas/HealthComponent'
        reason:
          $ref: '#/components/schemas/ReasonCategory'
        deduplication_key:
          type: string
        latest_evaluation_id:
          type: string
        runbook_hints:
          type: array
          items:
            $ref: '#/components/schemas/RunbookHintCategory'
        metadata:
          type: object
          additionalProperties: true
        opened_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        resolved_at:
          type: string
          format: date-time
    IncidentListResponse:
      type: object
      required:
        - incidents
      properties:
        incidents:
          type: array
          items:
            $ref: '#/components/schemas/Incident'
    IncidentActionRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
        suppress_until:
          type: string
          format: date-time
    AlertCandidate:
      type: object
      description: Alert candidate detail with redacted delivery target configuration.
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        incident_id:
          type: string
        evaluation_id:
          type: string
        severity:
          $ref: '#/components/schemas/Severity'
        component:
          $ref: '#/components/schemas/HealthComponent'
        reason:
          $ref: '#/components/schemas/ReasonCategory'
        deduplication_key:
          type: string
        delivery_policy:
          type: string
        payload:
          type: object
          additionalProperties: true
        created_at:
          type: string
          format: date-time
        next_attempt_at:
          type: string
          format: date-time
        suppressed_until:
          type: string
          format: date-time
    AlertCandidateListResponse:
      type: object
      required:
        - alert_candidates
      properties:
        alert_candidates:
          type: array
          items:
            $ref: '#/components/schemas/AlertCandidate'
    AlertDeliveryAttempt:
      type: object
      description: Delivery attempt result without webhook URLs, headers, tokens, recipients, or other secret delivery target fields.
      properties:
        id:
          type: string
        alert_candidate_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        adapter:
          $ref: '#/components/schemas/AlertAdapterKind'
        result:
          $ref: '#/components/schemas/AlertDeliveryResult'
        failure_category:
          type: string
        attempt:
          type: integer
        worker_id:
          type: string
        lease_until:
          type: string
          format: date-time
        next_attempt_at:
          type: string
          format: date-time
        payload_hash:
          type: string
        attempted_at:
          type: string
          format: date-time
        completed_at:
          type: string
          format: date-time
    AlertDeliveryAttemptListResponse:
      type: object
      required:
        - delivery_attempts
      properties:
        delivery_attempts:
          type: array
          items:
            $ref: '#/components/schemas/AlertDeliveryAttempt'
    ExpectedEvidence:
      type: object
      required:
        - kind
        - minimum_count
        - freshness_window
      properties:
        kind:
          $ref: '#/components/schemas/ExpectedEvidenceKind'
        minimum_count:
          type: integer
        freshness_window:
          type: string
          description: Go duration string such as 24h.
    ConformanceProfileRequest:
      type: object
      required:
        - expected_evidence
        - actor
        - reason
      properties:
        expected_evidence:
          type: array
          items:
            $ref: '#/components/schemas/ExpectedEvidence'
        actor:
          type: string
        reason:
          type: string
    ConformanceProfile:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/ConformanceProfileStatus'
        expected_evidence:
          type: array
          items:
            $ref: '#/components/schemas/ExpectedEvidence'
        actor:
          type: string
        reason:
          type: string
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        disabled_at:
          type: string
          format: date-time
    ConformanceProfileListResponse:
      type: object
      required:
        - conformance_profiles
      properties:
        conformance_profiles:
          type: array
          items:
            $ref: '#/components/schemas/ConformanceProfile'
    ConformanceRun:
      type: object
      properties:
        id:
          type: string
        profile_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        result:
          $ref: '#/components/schemas/ConformanceResult'
        evidence_counts:
          type: object
          additionalProperties: true
        started_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
        created_at:
          type: string
          format: date-time
    IngestionFreshnessStage:
      type: object
      additionalProperties: false
      required: [kind, disposition, freshness, slo]
      properties:
        kind:
          type: string
          enum: [admitted, governance_completed, canonical_active, public_retrievable]
        disposition:
          type: string
          enum: [complete, pending, retrying, exhausted, ineligible, hidden, unavailable, invalid]
        latency_bucket:
          type: string
          enum: [zero, under_1s, 1s_10s, 10s_1m, 1m_5m, 5m_plus]
        freshness:
          type: string
          enum: [fresh, missing, pending, retrying, exhausted, ineligible, hidden, unavailable, invalid]
        slo:
          type: string
          enum: [within_window, outside_window, not_evaluated]
    IngestionFreshnessReport:
      type: object
      additionalProperties: false
      required: [contract_version, fixture_hash, identity_hash, result, slo, stages]
      properties:
        contract_version:
          type: string
          enum: [ingestion-freshness-v1]
        fixture_hash:
          type: string
          pattern: '^[0-9a-f]{64}$'
        identity_hash:
          type: string
          pattern: '^[0-9a-f]{64}$'
        result:
          type: string
          enum: [fresh, degraded, invalid]
        slo:
          type: string
          enum: [within_window, outside_window, not_evaluated]
        stages:
          type: array
          minItems: 4
          maxItems: 4
          items:
            $ref: '#/components/schemas/IngestionFreshnessStage'
    MissingEvidenceDiagnostic:
      type: object
      properties:
        id:
          type: string
        conformance_run_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        evidence_kind:
          $ref: '#/components/schemas/ExpectedEvidenceKind'
        category:
          $ref: '#/components/schemas/MissingEvidenceCategory'
        readiness_impact:
          $ref: '#/components/schemas/ReadinessStatus'
        metadata:
          type: object
          additionalProperties: true
        created_at:
          type: string
          format: date-time
    ConformanceRunCreateRequest:
      type: object
      required:
        - profile_id
      properties:
        profile_id:
          type: string
        dry_run:
          type: boolean
    ConformanceRunCreateResponse:
      type: object
      required:
        - run
        - diagnostics
      properties:
        run:
          $ref: '#/components/schemas/ConformanceRun'
        diagnostics:
          type: array
          items:
            $ref: '#/components/schemas/MissingEvidenceDiagnostic'
    ConformanceRunListResponse:
      type: object
      required:
        - conformance_runs
      properties:
        conformance_runs:
          type: array
          items:
            $ref: '#/components/schemas/ConformanceRun'
    ReadinessReportCreateRequest:
      type: object
      properties:
        health_evaluation_id:
          type: string
        conformance_run_id:
          type: string
    ReadinessReport:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/ReadinessStatus'
        health_evaluation_id:
          type: string
        conformance_run_id:
          type: string
        component_summary:
          type: object
          additionalProperties: true
        recommended_actions:
          type: array
          items:
            $ref: '#/components/schemas/RunbookHintCategory'
        generated_at:
          type: string
          format: date-time
        created_at:
          type: string
          format: date-time
    ReadinessReportListResponse:
      type: object
      required:
        - readiness_reports
      properties:
        readiness_reports:
          type: array
          items:
            $ref: '#/components/schemas/ReadinessReport'
    RecoveryVerificationCreateRequest:
      type: object
      required:
        - target
        - target_id
        - status
        - result_category
        - actor
        - reason
      properties:
        target:
          $ref: '#/components/schemas/RecoveryVerificationTarget'
        target_id:
          type: string
        status:
          $ref: '#/components/schemas/HealthStatus'
        checked_surfaces:
          type: array
          items:
            type: string
        result_category:
          type: string
        linked_evidence:
          type: object
          additionalProperties: true
        actor:
          type: string
        reason:
          type: string
    RecoveryVerification:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        target:
          $ref: '#/components/schemas/RecoveryVerificationTarget'
        target_id:
          type: string
        status:
          $ref: '#/components/schemas/HealthStatus'
        checked_surfaces:
          type: array
          items:
            type: string
        result_category:
          type: string
        linked_evidence:
          type: object
          additionalProperties: true
        actor:
          type: string
        reason:
          type: string
        created_at:
          type: string
          format: date-time
        verified_at:
          type: string
          format: date-time
    RecoveryVerificationListResponse:
      type: object
      required:
        - recovery_verifications
      properties:
        recovery_verifications:
          type: array
          items:
            $ref: '#/components/schemas/RecoveryVerification'
    ScopeProofStatus:
      type: string
      enum: [pending, running, completed, failed, manual_review]
    ScopeProofStepStatus:
      type: string
      enum: [pending, running, completed, failed, skipped, manual_review, exhausted]
    ScopeProofVerdict:
      type: string
      enum: [pending, passed, passed_degraded, failed, manual_review]
    ScopeProofCheck:
      type: string
      enum: [scope_resolution, ingestion, governance, retrieval, context, replay, quality, repair]
    ScopeProofFixtureMode:
      type: string
      enum: [smoke, operator_provided, none]
    ProofFailureCategory:
      type: string
      enum: [scope, ingestion, governance, retrieval, context, replay, quality, repair, worker, unsupported]
    CreateScopeProofRequest:
      type: object
      required:
        - checks
        - actor
        - reason
      properties:
        checks:
          type: array
          items:
            $ref: '#/components/schemas/ScopeProofCheck'
        fixture_mode:
          $ref: '#/components/schemas/ScopeProofFixtureMode'
        actor:
          type: string
        reason:
          type: string
    RerunScopeProofRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    ScopeProofStep:
      type: object
      properties:
        id:
          type: string
        proof_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        step:
          type: string
        status:
          $ref: '#/components/schemas/ScopeProofStepStatus'
        verdict:
          $ref: '#/components/schemas/ScopeProofVerdict'
        failure_category:
          $ref: '#/components/schemas/ProofFailureCategory'
        evidence:
          type: object
          additionalProperties: true
        attempt:
          type: integer
        worker_id:
          type: string
        lease_until:
          type: string
          format: date-time
        last_error:
          type: string
        next_attempt_at:
          type: string
          format: date-time
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        completed_at:
          type: string
          format: date-time
    ScopeProofRun:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/ScopeProofStatus'
        verdict:
          $ref: '#/components/schemas/ScopeProofVerdict'
        checks:
          type: array
          items:
            $ref: '#/components/schemas/ScopeProofCheck'
        fixture_mode:
          $ref: '#/components/schemas/ScopeProofFixtureMode'
        actor:
          type: string
        reason:
          type: string
        rerun_of:
          type: string
        linked_session_id:
          type: string
        failure_category:
          $ref: '#/components/schemas/ProofFailureCategory'
        summary:
          type: object
          additionalProperties: true
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        started_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
        steps:
          type: array
          items:
            $ref: '#/components/schemas/ScopeProofStep'
    ScopeProofListResponse:
      type: object
      required:
        - runs
      properties:
        runs:
          type: array
          items:
            $ref: '#/components/schemas/ScopeProofRun'
    LoopReportEvidence:
      type: object
      properties:
        quality_evaluation_ids:
          type: array
          items:
            type: string
        quality_finding_ids:
          type: array
          items:
            type: string
        quality_finding_codes:
          type: array
          items:
            type: string
        replay_run_ids:
          type: array
          items:
            type: string
        repair_plan_ids:
          type: array
          items:
            type: string
        failure_categories:
          type: array
          items:
            $ref: '#/components/schemas/ProofFailureCategory'
    ScopeProofReport:
      type: object
      required:
        - run
      properties:
        run:
          $ref: '#/components/schemas/ScopeProofRun'
        evidence:
          $ref: '#/components/schemas/LoopReportEvidence'
        next_actions:
          type: array
          items:
            type: string
    MemorySessionStatus:
      type: string
      enum: [active, verifying, completed, failed, manual_review]
    MemorySessionTurnStatus:
      type: string
      enum: [pending, context_assembled, outcome_recorded, verifying, verified, failed]
    CreateMemorySessionRequest:
      type: object
      properties:
        actor:
          type: string
        reason:
          type: string
        metadata:
          type: object
          additionalProperties: true
    CreateMemorySessionTurnRequest:
      type: object
      required:
        - query
      properties:
        idempotency_key:
          type: string
        turn_id:
          type: string
        query:
          type: string
        context_budget:
          type: integer
        include_relations:
          type: boolean
        include_experience_insights:
          type: boolean
        include_goal_context:
          type: boolean
          description: Explicit opt-in to the separately governed experimental goal_context section; disabled unless an exact-scope policy and all authorization and freshness gates pass.
        include_diagnostics:
          type: boolean
        include_feedback_diagnostics:
          type: boolean
        feedback_aware_ranking:
          type: boolean
    RecordMemorySessionOutcomeRequest:
      type: object
      properties:
        idempotency_key:
          type: string
        outcome_event_ids:
          type: array
          items:
            type: string
        event_payloads:
          type: array
          items:
            $ref: '#/components/schemas/MemorySessionOutcomeEventPayload'
        expected_recall:
          type: array
          items:
            type: string
    MemorySessionOutcomeEventPayload:
      type: object
      required:
        - event_type
        - content
      properties:
        event_type:
          type: string
        content:
          type: string
        metadata:
          type: object
          additionalProperties: true
        source_timestamp:
          type: string
          format: date-time
    RequestMemorySessionVerificationRequest:
      type: object
      properties:
        turn_id:
          type: string
        expected_recall:
          type: array
          items:
            type: string
    MemorySessionTurn:
      type: object
      properties:
        id:
          type: string
        session_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/MemorySessionTurnStatus'
        query:
          type: string
        context_evidence:
          type: object
          additionalProperties: true
        outcome_event_ids:
          type: array
          items:
            type: string
        expected_recall:
          type: array
          items:
            type: string
        verification_status:
          $ref: '#/components/schemas/ScopeProofVerdict'
        failure_category:
          $ref: '#/components/schemas/ProofFailureCategory'
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        verified_at:
          type: string
          format: date-time
    MemorySessionRun:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/MemorySessionStatus'
        verdict:
          $ref: '#/components/schemas/ScopeProofVerdict'
        actor:
          type: string
        reason:
          type: string
        metadata:
          type: object
          additionalProperties: true
        failure_category:
          $ref: '#/components/schemas/ProofFailureCategory'
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        started_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
        turns:
          type: array
          items:
            $ref: '#/components/schemas/MemorySessionTurn'
        verifications:
          type: array
          items:
            $ref: '#/components/schemas/MemorySessionVerification'
    MemorySessionListResponse:
      type: object
      required:
        - sessions
      properties:
        sessions:
          type: array
          items:
            $ref: '#/components/schemas/MemorySessionRun'
    MemorySessionVerification:
      type: object
      properties:
        id:
          type: string
        session_id:
          type: string
        turn_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          $ref: '#/components/schemas/ScopeProofStepStatus'
        verdict:
          $ref: '#/components/schemas/ScopeProofVerdict'
        expected_recall:
          type: array
          items:
            type: string
        evidence:
          type: object
          additionalProperties: true
        failure_category:
          $ref: '#/components/schemas/ProofFailureCategory'
        attempt:
          type: integer
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        completed_at:
          type: string
          format: date-time
    MemorySessionReport:
      type: object
      required:
        - session
      properties:
        session:
          $ref: '#/components/schemas/MemorySessionRun'
        evidence:
          $ref: '#/components/schemas/LoopReportEvidence'
        feedback_summaries:
          type: array
          items:
            $ref: '#/components/schemas/UsefulnessFeedbackSummary'
        next_actions:
          type: array
          items:
            type: string
    UsefulnessFeedbackType:
      type: string
      enum:
        - useful
        - irrelevant
        - noisy
        - stale
        - missing_expected
        - unsafe_or_hidden
        - needs_review
    UsefulnessFeedbackSourceSurface:
      type: string
      enum:
        - search
        - context
        - session
        - verification
        - admin
    UsefulnessFeedbackSubjectKind:
      type: string
      enum:
        - memory
        - raw_event
        - citation
        - derived_insight
        - session
        - turn
        - verification
        - expected_recall
    ExpectedRecallTargetKind:
      type: string
      enum:
        - event
        - memory
        - citation
        - insight
        - session
        - turn
        - verification
        - opaque
    ExpectedRecallTarget:
      type: object
      required:
        - kind
      properties:
        kind:
          $ref: '#/components/schemas/ExpectedRecallTargetKind'
        id:
          type: string
          description: Required for known evidence targets and forbidden for opaque targets.
        opaque_token:
          type: string
          description: Required for opaque expected recall targets and not treated as an internal identifier.
    UsefulnessFeedbackSubject:
      type: object
      required:
        - kind
      properties:
        kind:
          $ref: '#/components/schemas/UsefulnessFeedbackSubjectKind'
        id:
          type: string
        expected_recall_target:
          $ref: '#/components/schemas/ExpectedRecallTarget'
    UsefulnessQuality:
      type: string
      enum:
        - unknown
        - positive
        - negative
        - needs_review
        - mixed
    UsefulnessFeedback:
      type: object
      required:
        - id
        - scope
        - type
        - source_surface
        - subjects
        - actor
        - reason
        - created_at
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        type:
          $ref: '#/components/schemas/UsefulnessFeedbackType'
        source_surface:
          $ref: '#/components/schemas/UsefulnessFeedbackSourceSurface'
        task_evaluation_id:
          type: string
        subjects:
          type: array
          items:
            $ref: '#/components/schemas/UsefulnessFeedbackSubject'
        actor:
          type: string
        reason:
          type: string
        idempotency_key:
          type: string
        metadata:
          type: object
          additionalProperties: true
        created_at:
          type: string
          format: date-time
        superseded_at:
          type: string
          format: date-time
        superseded_by_actor:
          type: string
        superseded_by_reason:
          type: string
    UsefulnessFeedbackCreateRequest:
      type: object
      required:
        - type
        - source_surface
        - subjects
        - actor
        - reason
      properties:
        type:
          $ref: '#/components/schemas/UsefulnessFeedbackType'
        source_surface:
          $ref: '#/components/schemas/UsefulnessFeedbackSourceSurface'
        task_evaluation_id:
          type: string
        subjects:
          type: array
          items:
            $ref: '#/components/schemas/UsefulnessFeedbackSubject'
        actor:
          type: string
        reason:
          type: string
        idempotency_key:
          type: string
        metadata:
          type: object
          additionalProperties: true
    UsefulnessFeedbackListResponse:
      type: object
      required:
        - feedback
      properties:
        feedback:
          type: array
          items:
            $ref: '#/components/schemas/UsefulnessFeedback'
    UsefulnessFeedbackSupersedeRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    UsefulnessFeedbackSummary:
      type: object
      required:
        - subject
        - counts
        - total_active
        - effective_quality
      properties:
        subject:
          $ref: '#/components/schemas/UsefulnessFeedbackSubject'
        counts:
          type: object
          additionalProperties:
            type: integer
        total_active:
          type: integer
        positive_count:
          type: integer
        negative_count:
          type: integer
        needs_review_count:
          type: integer
        effective_quality:
          $ref: '#/components/schemas/UsefulnessQuality'
        last_feedback_at:
          type: string
          format: date-time
    TaskEvaluationVerdict:
      type: string
      enum:
        - succeeded
        - failed
        - partial
        - inconclusive
    TaskContributionCategory:
      type: string
      enum:
        - memory_missing
        - memory_noisy
        - memory_stale
        - memory_irrelevant
        - hidden_memory
        - external_tool
        - agent_runtime
        - unknown
    TaskEvidenceTargetKind:
      type: string
      enum:
        - session
        - turn
        - raw_event
        - outcome_event
        - verification
        - procedural_verification
        - expected_recall
        - usefulness_feedback
        - context_citation
        - derived_insight
        - memory
        - quality_finding
        - repair_plan
        - opaque
    TaskEvidenceLink:
      type: object
      required:
        - kind
      properties:
        kind:
          $ref: '#/components/schemas/TaskEvidenceTargetKind'
        id:
          type: string
        opaque_token:
          type: string
        metadata:
          type: object
          additionalProperties: true
    TaskEvaluation:
      type: object
      required:
        - id
        - scope
        - objective
        - success_criteria
        - verdict
        - evidence
        - actor
        - reason
        - created_at
        - updated_at
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        objective:
          type: string
        success_criteria:
          type: array
          items:
            type: string
        verdict:
          $ref: '#/components/schemas/TaskEvaluationVerdict'
        contribution_categories:
          type: array
          items:
            $ref: '#/components/schemas/TaskContributionCategory'
        evidence:
          type: array
          items:
            $ref: '#/components/schemas/TaskEvidenceLink'
        actor:
          type: string
        reason:
          type: string
        idempotency_key:
          type: string
        metadata:
          type: object
          additionalProperties: true
        correction_state:
          type: string
          enum: [active, superseded]
        superseded_at:
          type: string
          format: date-time
        superseded_by_task_evaluation_id:
          type: string
        superseded_by_actor:
          type: string
        superseded_by_reason:
          type: string
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
    TaskEvaluationCreateRequest:
      type: object
      required:
        - objective
        - success_criteria
        - verdict
        - evidence
        - actor
        - reason
      properties:
        objective:
          type: string
        success_criteria:
          type: array
          items:
            type: string
        verdict:
          $ref: '#/components/schemas/TaskEvaluationVerdict'
        contribution_categories:
          type: array
          items:
            $ref: '#/components/schemas/TaskContributionCategory'
        evidence:
          type: array
          items:
            $ref: '#/components/schemas/TaskEvidenceLink'
        actor:
          type: string
        reason:
          type: string
        idempotency_key:
          type: string
        metadata:
          type: object
          additionalProperties: true
    TaskEvaluationListResponse:
      type: object
      required:
        - task_evaluations
      properties:
        task_evaluations:
          type: array
          items:
            $ref: '#/components/schemas/TaskEvaluation'
    TaskEvaluationSummary:
      type: object
      required:
        - scope
        - total_evaluations
        - active_evaluations
        - verdict_counts
        - contribution_counts
      properties:
        scope:
          $ref: '#/components/schemas/Scope'
        evidence_target_kind:
          $ref: '#/components/schemas/TaskEvidenceTargetKind'
        evidence_target_id:
          type: string
        total_evaluations:
          type: integer
        active_evaluations:
          type: integer
        verdict_counts:
          type: object
          additionalProperties:
            type: integer
        contribution_counts:
          type: object
          additionalProperties:
            type: integer
        last_evaluation_at:
          type: string
          format: date-time
    TaskEvaluationReport:
      type: object
      required:
        - evaluation
        - summary
      properties:
        evaluation:
          $ref: '#/components/schemas/TaskEvaluation'
        summary:
          $ref: '#/components/schemas/TaskEvaluationSummary'
        evidence:
          type: array
          items:
            $ref: '#/components/schemas/TaskEvidenceLink'
        linked_session_ids:
          type: array
          items:
            type: string
        linked_turn_ids:
          type: array
          items:
            type: string
        linked_raw_event_ids:
          type: array
          items:
            type: string
        linked_outcome_event_ids:
          type: array
          items:
            type: string
        linked_verification_ids:
          type: array
          items:
            type: string
        linked_expected_recall_ids:
          type: array
          items:
            type: string
        linked_feedback_ids:
          type: array
          items:
            type: string
        linked_context_citation_ids:
          type: array
          items:
            type: string
        linked_derived_insight_ids:
          type: array
          items:
            type: string
        linked_memory_ids:
          type: array
          items:
            type: string
        linked_quality_finding_ids:
          type: array
          items:
            type: string
        linked_repair_plan_ids:
          type: array
          items:
            type: string
        memory_contribution_categories:
          type: array
          items:
            $ref: '#/components/schemas/TaskContributionCategory'
        next_actions:
          type: array
          items:
            type: string
    TaskEvaluationSupersedeRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    DerivedInsightType:
      type: string
      enum:
        - failure_pattern
        - lesson
        - hypothesis
        - goal
        - contradiction
        - causal_link
    DerivedInsightState:
      type: string
      enum:
        - candidate
        - active
        - suppressed
        - forgotten
        - deleted
    InsightFeedbackType:
      type: string
      enum:
        - useful
        - noisy
        - incorrect
        - stale
        - redundant
        - needs_review
    DerivedInsightConfidence:
      type: object
      required:
        - score
      properties:
        score:
          type: number
          minimum: 0
          maximum: 1
        method:
          type: string
    DerivedInsightDerivation:
      type: object
      required:
        - source
        - derivation_fingerprint
        - derived_at
      properties:
        source:
          type: string
        derivation_fingerprint:
          type: string
        fingerprint:
          type: string
          deprecated: true
        evidence_window_start:
          type: string
          format: date-time
        evidence_window_end:
          type: string
          format: date-time
        derived_at:
          type: string
          format: date-time
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightEvidenceRef:
      type: object
      required:
        - kind
        - id
        - relation
      properties:
        kind:
          type: string
          enum:
            - raw_event
            - canonical_memory
            - procedural_memory
            - summary_memory
            - relation_memory
            - job_execution
            - embedding_rebuild
            - recovery_record
        id:
          type: string
        relation:
          type: string
          enum:
            - supports
            - updates
        observed_at:
          type: string
          format: date-time
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightLesson:
      type: object
      required:
        - source_failure_pattern_id
        - guidance
      properties:
        source_failure_pattern_id:
          type: string
        guidance:
          type: string
        avoid:
          type: array
          items:
            type: string
        prefer:
          type: array
          items:
            type: string
    DerivedInsight:
      type: object
      required:
        - id
        - scope
        - type
        - state
        - title
        - summary
        - confidence
        - derivation
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        type:
          $ref: '#/components/schemas/DerivedInsightType'
        state:
          $ref: '#/components/schemas/DerivedInsightState'
        title:
          type: string
        summary:
          type: string
        confidence:
          $ref: '#/components/schemas/DerivedInsightConfidence'
        payload:
          type: object
          additionalProperties: true
        lesson:
          $ref: '#/components/schemas/DerivedInsightLesson'
        derivation:
          $ref: '#/components/schemas/DerivedInsightDerivation'
        evidence:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightEvidenceRef'
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        last_observed_at:
          type: string
          format: date-time
    DerivedInsightListResponse:
      type: object
      required:
        - items
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsight'
    ActivationDecision:
      type: object
      required:
        - id
        - scope
        - policy_version
        - candidate_fingerprint
        - insight_type
        - disposition
        - reason
        - created_at
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        policy_version:
          type: string
        candidate_fingerprint:
          type: string
        idempotency_key:
          type: string
        insight_type:
          $ref: '#/components/schemas/DerivedInsightType'
        disposition:
          type: string
          enum: [activated, would_activate, rejected, quarantined, type_disabled, stale, duplicate]
        insight_id:
          type: string
        reason:
          type: string
        source_watermark:
          type: string
        created_at:
          type: string
          format: date-time
    ActivationDecisionListResponse:
      type: object
      required:
        - items
        - scope
        - limit
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/ActivationDecision'
        scope:
          $ref: '#/components/schemas/Scope'
        limit:
          type: integer
    RetrievalIntegrityReport:
      type: object
      required:
        - scope_hash
        - identity
        - action
        - action_success
        - integrity_success
        - verdict
        - findings
        - created_at
      properties:
        scope_hash:
          type: string
        identity:
          $ref: '#/components/schemas/RetrievalIntegrityIdentity'
        action:
          type: string
        action_success:
          type: boolean
        integrity_success:
          type: boolean
        verdict:
          type: string
          enum: [passed, degraded, skipped, rejected]
        findings:
          type: object
          additionalProperties: false
          properties:
            expected-recall:
              type: integer
            missing:
              type: integer
            altered:
              type: integer
            unexpected-duplicate:
              type: integer
            misplaced:
              type: integer
            foreign-scope:
              type: integer
            hidden-lifecycle:
              type: integer
            stale-watermark:
              type: integer
            nondeterministic:
              type: integer
            rollback-incomplete:
              type: integer
            unknown:
              type: integer
        created_at:
          type: string
          format: date-time
    RetrievalIntegrityIdentity:
      type: object
      additionalProperties: false
      required:
        - fixture_version
        - policy_version
        - strategy
        - renderer
        - provider
        - source_watermark
      properties:
        fixture_version:
          type: string
        policy_version:
          type: string
        strategy:
          type: string
        renderer:
          type: string
        provider:
          type: string
        source_watermark:
          type: string
    RetrievalIntegrityReportListResponse:
      type: object
      required:
        - items
        - limit
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/RetrievalIntegrityReport'
        limit:
          type: integer
    DerivedInsightLifecycleRecord:
      type: object
      required:
        - insight_id
        - to_state
        - actor
        - reason
        - occurred_at
      properties:
        id:
          type: string
        insight_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        from_state:
          $ref: '#/components/schemas/DerivedInsightState'
        to_state:
          $ref: '#/components/schemas/DerivedInsightState'
        actor:
          type: string
        reason:
          type: string
        occurred_at:
          type: string
          format: date-time
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightDetail:
      type: object
      required:
        - insight
        - evidence
        - lifecycle
      properties:
        insight:
          $ref: '#/components/schemas/DerivedInsight'
        evidence:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightEvidenceRef'
        lifecycle:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightLifecycleRecord'
        feedback_summary:
          $ref: '#/components/schemas/DerivedInsightFeedbackSummary'
    DerivedInsightSuppressRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    DerivedInsightFeedback:
      type: object
      required:
        - id
        - insight_id
        - scope
        - type
        - actor
        - reason
        - created_at
      properties:
        id:
          type: string
        insight_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        type:
          $ref: '#/components/schemas/InsightFeedbackType'
        actor:
          type: string
        reason:
          type: string
        quality_score:
          type: number
          minimum: 0
          maximum: 1
        created_at:
          type: string
          format: date-time
        superseded_at:
          type: string
          format: date-time
        superseded_by_actor:
          type: string
        superseded_by_reason:
          type: string
        request_id:
          type: string
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightFeedbackCreateRequest:
      type: object
      required:
        - type
        - actor
        - reason
      properties:
        type:
          $ref: '#/components/schemas/InsightFeedbackType'
        actor:
          type: string
        reason:
          type: string
        quality_score:
          type: number
          minimum: 0
          maximum: 1
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightFeedbackListResponse:
      type: object
      required:
        - items
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightFeedback'
    DerivedInsightFeedbackSupersedeRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    DerivedInsightFeedbackSummary:
      type: object
      required:
        - counts
        - total_active
        - positive_count
        - negative_count
        - needs_review
      properties:
        insight_id:
          type: string
        counts:
          type: object
          additionalProperties:
            type: integer
        total_active:
          type: integer
        positive_count:
          type: integer
        negative_count:
          type: integer
        needs_review:
          type: boolean
        last_feedback_at:
          type: string
          format: date-time
    DerivedInsightReplayMode:
      type: string
      enum:
        - dry_run
        - apply
    DerivedInsightReplayStatus:
      type: string
      enum:
        - pending
        - running
        - completed
        - failed
        - continuation_required
    DerivedInsightReplayDecisionKind:
      type: string
      enum:
        - create
        - update
        - suppress
        - preserve
        - skip
        - would_activate
        - quarantine
        - reject
        - stale
        - incomplete
    DerivedInsightReplayReason:
      type: string
      enum:
        - repeated_evidence
        - insufficient_evidence
        - unsupported_type
        - feedback_policy
        - lifecycle_hidden
        - out_of_scope
        - idempotent_duplicate
        - execution_failed
        - activation_policy_stale
        - activation_incompatible
        - activation_would_apply
        - activation_quarantined
    DerivedInsightReplayRequest:
      type: object
      required:
        - evidence_window_start
        - evidence_window_end
        - evidence_limit
        - actor
        - reason
      properties:
        insight_types:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightType'
        evidence_window_start:
          type: string
          format: date-time
        evidence_window_end:
          type: string
          format: date-time
        evidence_limit:
          type: integer
          minimum: 1
        actor:
          type: string
        reason:
          type: string
        activation_policy_version:
          type: string
        activation_provider_version:
          type: string
        activation_source_watermark:
          type: string
        idempotency_key:
          type: string
        metadata:
          type: object
          additionalProperties: true
    DerivedInsightReplayCounters:
      type: object
      properties:
        evidence_evaluated:
          type: integer
        created:
          type: integer
        updated:
          type: integer
        suppressed:
          type: integer
        preserved:
          type: integer
        skipped:
          type: integer
        failed:
          type: integer
        would_activate:
          type: integer
        quarantined:
          type: integer
        stale:
          type: integer
        incomplete:
          type: integer
    DerivedInsightReplayDecision:
      type: object
      required:
        - insight_type
        - fingerprint
        - decision
        - reason
      properties:
        insight_id:
          type: string
        insight_type:
          $ref: '#/components/schemas/DerivedInsightType'
        fingerprint:
          type: string
        decision:
          $ref: '#/components/schemas/DerivedInsightReplayDecisionKind'
        reason:
          $ref: '#/components/schemas/DerivedInsightReplayReason'
        evidence_count:
          type: integer
        message:
          type: string
    DerivedInsightReplayReport:
      type: object
      required:
        - run_id
        - scope
        - counters
        - generated_at
      properties:
        run_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        counters:
          $ref: '#/components/schemas/DerivedInsightReplayCounters'
        decisions:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightReplayDecision'
        failure:
          type: string
        generated_at:
          type: string
          format: date-time
    DerivedInsightReplayRun:
      type: object
      required:
        - id
        - scope
        - mode
        - status
        - request
        - actor
        - reason
        - created_at
        - updated_at
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        mode:
          $ref: '#/components/schemas/DerivedInsightReplayMode'
        status:
          $ref: '#/components/schemas/DerivedInsightReplayStatus'
        request:
          $ref: '#/components/schemas/DerivedInsightReplayRequest'
        report:
          $ref: '#/components/schemas/DerivedInsightReplayReport'
        actor:
          type: string
        reason:
          type: string
        failure:
          type: string
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
        started_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
    DerivedInsightReplayListResponse:
      type: object
      required:
        - items
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/DerivedInsightReplayRun'
    EventIngestRequest:
      type: object
      required:
        - event_type
        - content
      properties:
        source_metadata: {$ref: '#/components/schemas/SourceMetadata'}
        event_type:
          type: string
        memory_path:
          type: string
          maxLength: 512
        content:
          type: string
        metadata:
          type: object
          additionalProperties: true
        source_timestamp:
          type: string
          format: date-time
    EventIngestResponse:
      type: object
      required: [event_id, replayed]
      properties:
        event_id:
          type: string
        admission:
          $ref: '#/components/schemas/AdmissionPressureReport'
        replayed:
          type: boolean
    AdmissionPressureReport:
      type: object
      properties:
        operation:
          type: string
          enum: [ingest, repair]
        decision:
          type: string
          enum: [accept, accept_degraded, queue, reject]
        findings:
          type: array
          items:
            $ref: '#/components/schemas/QualityFinding'
        observed_at:
          type: string
          format: date-time
    QualityFinding:
      type: object
      properties:
        code:
          type: string
          enum: [intent_not_writable, governance_backlog_high, worker_lease_pressure_high, semantic_projection_degraded, lifecycle_hidden_returned, expected_recall_missing, unsupported_automatic_repair, canonical_rewrite_required]
        severity:
          type: string
          enum: [blocker, warning]
        component:
          type: string
        category:
          type: string
        message:
          type: string
        suggested_action_category:
          type: string
    QualityEvaluationCreateRequest:
      type: object
      required:
        - checks
        - actor
      properties:
        checks:
          type: array
          items:
            type: string
            enum: [retrieval, context, admission_pressure, repair_pressure]
        actor:
          type: string
        reason:
          type: string
    QualityEvaluationRun:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        status:
          type: string
          enum: [pending, running, completed, failed, manual_review]
        checks:
          type: array
          items:
            type: string
        actor:
          type: string
        reason:
          type: string
        created_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
    QualityEvaluationFinding:
      allOf:
        - $ref: '#/components/schemas/QualityFinding'
        - type: object
          properties:
            id:
              type: string
            evaluation_run_id:
              type: string
            scope:
              $ref: '#/components/schemas/Scope'
            created_at:
              type: string
              format: date-time
    QualityEvaluationFindingListResponse:
      type: object
      properties:
        findings:
          type: array
          items:
            $ref: '#/components/schemas/QualityEvaluationFinding'
    RepairPlanCreateRequest:
      type: object
      required:
        - evaluation_run_id
        - actor
        - reason
      properties:
        evaluation_run_id:
          type: string
        actor:
          type: string
        reason:
          type: string
        dry_run:
          type: boolean
    RepairPlanApproveRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        actor:
          type: string
        reason:
          type: string
    RepairPlanVerifyRequest:
      type: object
      required:
        - actor
        - reason
      properties:
        checks:
          type: array
          items:
            type: string
            enum: [retrieval, context, admission_pressure, repair_pressure]
        actor:
          type: string
        reason:
          type: string
    RepairPlan:
      type: object
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        evaluation_run_id:
          type: string
        status:
          type: string
          enum: [draft, approved, running, completed, failed, manual_review]
        verification_status:
          type: string
          enum: [pending, passed, failed, manual_review]
        dry_run:
          type: boolean
        actions:
          type: array
          items:
            $ref: '#/components/schemas/RepairAction'
    RepairAction:
      type: object
      properties:
        id:
          type: string
        plan_id:
          type: string
        category:
          type: string
          enum: [embedding_retry, governance_requeue, derived_insight_replay, manual_review]
        status:
          type: string
          enum: [pending, running, completed, failed, skipped, manual_review, exhausted]
        reason_code:
          type: string
    CanonicalMemory:
      type: object
      required:
        - id
        - scope
        - memory_path
        - class
        - state
        - content
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        memory_path:
          type: string
          maxLength: 512
        class:
          type: string
        state:
          type: string
        content:
          type: string
        created_at:
          type: string
          format: date-time
        modified_at:
          type: string
          format: date-time
    ContextProjectionRebuildRequest:
      type: object
      required: [kind, limit, schema_version, policy_version, renderer_version]
      properties:
        kind:
          type: string
          enum: [always_visible, session, retrieval, archival_history]
        limit:
          type: integer
          minimum: 1
        schema_version:
          type: string
        policy_version:
          type: string
        renderer_version:
          type: string
    ContextProjection:
      type: object
      required: [id, scope, kind, version, schema_version, policy_version, renderer_version, source_watermark, status, items]
      properties:
        id:
          type: string
          format: uuid
        scope:
          $ref: '#/components/schemas/Scope'
        kind:
          type: string
          enum: [always_visible, session, retrieval, archival_history]
        version:
          type: integer
          format: int64
        schema_version:
          type: string
        policy_version:
          type: string
        renderer_version:
          type: string
        source_watermark:
          type: object
        status:
          type: string
          enum: [building, active, superseded, failed]
        items:
          type: array
          items:
            type: object
            properties:
              id:
                type: string
              text:
                type: string
              class:
                type: string
              lifecycle_state:
                type: string
              sort_key:
                type: string
    MemoryListResponse:
      type: object
      required:
        - items
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/CanonicalMemory'
    MemorySearchRequest:
      type: object
      required:
        - query
      properties:
        query:
          type: string
        path:
          type: string
          maxLength: 512
          description: Exact normalized memory path; mutually exclusive with path_prefix.
        path_prefix:
          type: string
          maxLength: 512
          description: Explicit segment-boundary descendant selector.
        query_embedding:
          type: array
          items:
            type: number
        time_from:
          type: string
          format: date-time
        time_to:
          type: string
          format: date-time
        top_k:
          type: integer
        include_summaries:
          type: boolean
        include_relations:
          type: boolean
        include_feedback_diagnostics:
          type: boolean
        feedback_aware_ranking:
          type: boolean
        feedback_ranking_policy:
          type: string
          description: Scope-wide feedback ranking policies are rejected in this change; use per-request feedback_aware_ranking.
        classes:
          type: array
          items:
            type: string
        as_of:
          type: string
          format: date-time
          description: Fact-valid time selector. Selects versions whose validity interval contains this instant. Mutually exclusive with valid_from and valid_to.
        valid_from:
          type: string
          format: date-time
          description: Inclusive start of a fact-valid interval selector. Must be supplied together with valid_to and must be strictly before it.
        valid_to:
          type: string
          format: date-time
          description: Exclusive end of a fact-valid interval selector. Must be supplied together with valid_from.
    MemoryCitation:
      type: object
      required:
        - memory_id
        - operation
      properties:
        memory_id:
          type: string
        raw_event_id:
          type: string
        operation:
          type: string
    MemoryScore:
      type: object
      required:
        - overall
        - lexical
        - semantic
        - relation
      properties:
        overall:
          type: number
        lexical:
          type: number
        semantic:
          type: number
        relation:
          type: number
    MemorySearchHit:
      type: object
      required:
        - memory
        - score
        - citations
      properties:
        memory:
          $ref: '#/components/schemas/CanonicalMemory'
        score:
          $ref: '#/components/schemas/MemoryScore'
        citations:
          type: array
          items:
            $ref: '#/components/schemas/MemoryCitation'
    MemorySearchTemporalSelection:
      type: object
      description: Bounded record of how one search resolved fact-valid time. It reports the selector that was applied and how many candidates the valid-time predicate removed, and never intervals, identities, or content.
      required:
        - mode
        - omitted
      properties:
        mode:
          type: string
          enum:
            - current
            - as_of
            - valid_during
        omitted:
          type: integer
          description: Number of candidates the valid-time predicate removed. It is a bare count, so a caller can see the selector bit without learning which memories were involved.
    MemorySearchResponse:
      type: object
      required:
        - hits
      properties:
        hits:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        diagnostics:
          type: array
          items:
            $ref: '#/components/schemas/ContextDiagnostic'
        temporal:
          $ref: '#/components/schemas/MemorySearchTemporalSelection'
    ContextAssembleRequest:
      type: object
      required:
        - query
        - budget
      properties:
        query:
          type: string
        path:
          type: string
          maxLength: 512
        path_prefix:
          type: string
          maxLength: 512
        budget:
          type: integer
        include_relations:
          type: boolean
        include_experience_insights:
          type: boolean
        include_diagnostics:
          type: boolean
        include_feedback_diagnostics:
          type: boolean
        feedback_aware_ranking:
          type: boolean
        feedback_ranking_policy:
          type: string
          description: Scope-wide feedback ranking policies are rejected in this change; use per-request feedback_aware_ranking.
    InsightCitation:
      type: object
      required:
        - insight_id
        - evidence_kind
        - evidence_id
        - relation
      properties:
        insight_id:
          type: string
        evidence_kind:
          type: string
        evidence_id:
          type: string
        relation:
          type: string
    ExperienceInsightContext:
      type: object
      required:
        - insight
        - citations
      properties:
        insight:
          $ref: '#/components/schemas/DerivedInsight'
        citations:
          type: array
          items:
            $ref: '#/components/schemas/InsightCitation'
    GoalContextItem:
      type: object
      required:
        - title
        - summary
        - state
        - review_state
        - policy_version
      properties:
        title:
          type: string
        summary:
          type: string
        state:
          type: string
          enum: [proposed, active]
        review_state:
          type: string
          enum: [review_required, review_approved, review_rejected]
        policy_version:
          type: string
    ContextDiagnostic:
      type: object
      required:
        - section
        - status
      properties:
        section:
          type: string
        insight_type:
          type: string
        status:
          type: string
        reason:
          type: string
        available:
          type: integer
        included:
          type: integer
        omitted:
          type: integer
        hidden:
          type: integer
    ContextAssembleResponse:
      type: object
      required:
        - profile
        - recent_session
        - recent_episodes
        - relevant_summaries
        - related_entities
        - citations
      properties:
        profile:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        recent_session:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        recent_episodes:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        relevant_summaries:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        related_entities:
          type: array
          items:
            $ref: '#/components/schemas/MemorySearchHit'
        citations:
          type: array
          items:
            $ref: '#/components/schemas/MemoryCitation'
        known_failures:
          type: array
          items:
            $ref: '#/components/schemas/ExperienceInsightContext'
        experience_lessons:
          type: array
          items:
            $ref: '#/components/schemas/ExperienceInsightContext'
        goal_context:
          type: array
          description: Independently governed experimental section. It is absent by default and never changes ordinary retrieval sections.
          items:
            $ref: '#/components/schemas/GoalContextItem'
        diagnostics:
          type: array
          items:
            $ref: '#/components/schemas/ContextDiagnostic'
    GovernanceStatus:
      type: object
      required:
        - pending_raw_events
        - leased_raw_events
        - processed_raw_events
      properties:
        pending_raw_events:
          type: integer
        leased_raw_events:
          type: integer
        processed_raw_events:
          type: integer
        oldest_pending_created_at:
          type: string
          format: date-time
        observed_at:
          type: string
          format: date-time
    GovernanceRawEventState:
      type: string
      enum: [pending, retry_wait, leased, exhausted, processed]
    GovernanceRecoveryAction:
      type: string
      enum: [retry, reschedule, requeue]
    GovernanceRawEvent:
      type: object
      required:
        - id
        - scope
        - event_type
        - content
        - created_at
        - state
        - attempt
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        event_type:
          type: string
        content:
          type: string
        source_timestamp:
          type: string
          format: date-time
        created_at:
          type: string
          format: date-time
        state:
          $ref: '#/components/schemas/GovernanceRawEventState'
        attempt:
          type: integer
        worker_id:
          type: string
        claimed_at:
          type: string
          format: date-time
        lease_until:
          type: string
          format: date-time
        last_failed_at:
          type: string
          format: date-time
        last_error:
          type: string
        next_attempt_at:
          type: string
          format: date-time
        exhausted_at:
          type: string
          format: date-time
        processed_at:
          type: string
          format: date-time
    GovernanceRawEventListResponse:
      type: object
      required:
        - items
      properties:
        items:
          type: array
          items:
            $ref: '#/components/schemas/GovernanceRawEvent'
        next_cursor:
          type: string
    GovernanceRecoverySnapshot:
      type: object
      required:
        - state
        - attempt
      properties:
        state:
          $ref: '#/components/schemas/GovernanceRawEventState'
        attempt:
          type: integer
        worker_id:
          type: string
        claimed_at:
          type: string
          format: date-time
        lease_until:
          type: string
          format: date-time
        last_failed_at:
          type: string
          format: date-time
        last_error:
          type: string
        next_attempt_at:
          type: string
          format: date-time
        exhausted_at:
          type: string
          format: date-time
        processed_at:
          type: string
          format: date-time
    GovernanceRecoveryRecord:
      type: object
      required:
        - id
        - raw_event_id
        - scope
        - action
        - actor
        - reason
        - before
        - after
        - occurred_at
      properties:
        id:
          type: string
        raw_event_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        action:
          $ref: '#/components/schemas/GovernanceRecoveryAction'
        actor:
          type: string
        reason:
          type: string
        before:
          $ref: '#/components/schemas/GovernanceRecoverySnapshot'
        after:
          $ref: '#/components/schemas/GovernanceRecoverySnapshot'
        occurred_at:
          type: string
          format: date-time
    GovernanceRecoveryHistoryResponse:
      type: object
      required:
        - history
      properties:
        history:
          type: array
          items:
            $ref: '#/components/schemas/GovernanceRecoveryRecord'
    GovernanceRecoveryActionRequest:
      type: object
      required:
        - reason
      properties:
        reason:
          type: string
        scheduled_for:
          type: string
          format: date-time
    GovernanceRecoveryOutcome:
      type: object
      required:
        - raw_event
        - recovery
      properties:
        raw_event:
          $ref: '#/components/schemas/GovernanceRawEvent'
        recovery:
          $ref: '#/components/schemas/GovernanceRecoveryRecord'
    EmbeddingRuntimeStatus:
      type: object
      required:
        - configured
        - semantic_rebuild_enabled
      properties:
        configured:
          type: boolean
        semantic_rebuild_enabled:
          type: boolean
        registered_providers:
          type: array
          items:
            type: string
        reason:
          type: string
    EmbeddingRebuildView:
      type: object
      required:
        - memory_id
        - scope
        - class
        - state
        - status
        - drifted
      properties:
        memory_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        class:
          type: string
        state:
          type: string
        status:
          type: string
          enum: [pending, rebuilding, failed, current]
        requested_provider:
          type: string
        requested_model:
          type: string
        requested_dimensions:
          type: integer
        active_vector_revision_id:
          type: string
        active_provider:
          type: string
        active_model:
          type: string
        active_dimensions:
          type: integer
        failure_reason:
          type: string
        drifted:
          type: boolean
        requested_at:
          type: string
          format: date-time
        last_attempted_at:
          type: string
          format: date-time
    EmbeddingRebuildListResponse:
      type: object
      required:
        - runtime
        - items
      properties:
        runtime:
          $ref: '#/components/schemas/EmbeddingRuntimeStatus'
        items:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingRebuildView'
    EmbeddingMemorySummary:
      type: object
      required:
        - id
        - scope
        - class
        - state
        - current_source_version
        - current_content_hash
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        class:
          type: string
        state:
          type: string
        current_source_version:
          type: integer
        current_content_hash:
          type: string
    EmbeddingVectorRevision:
      type: object
      required:
        - id
        - provider
        - model
        - dimensions
        - status
        - source_version
        - content_hash
        - generated_at
      properties:
        id:
          type: string
        provider:
          type: string
        model:
          type: string
        dimensions:
          type: integer
        status:
          type: string
          enum: [generated, active, superseded, failed]
        failure_reason:
          type: string
        superseded_by:
          type: string
        source_version:
          type: integer
        content_hash:
          type: string
        generated_at:
          type: string
          format: date-time
        activated_at:
          type: string
          format: date-time
        last_rebuild_request_at:
          type: string
          format: date-time
    EmbeddingRecoveryAction:
      type: string
      enum: [retry, requeue]
    EmbeddingRecoveryActionRequest:
      type: object
      required:
        - reason
      properties:
        reason:
          type: string
    EmbeddingRecoverySnapshot:
      type: object
      required:
        - status
      properties:
        status:
          type: string
          enum: [pending, rebuilding, failed, current]
        requested_provider:
          type: string
        requested_model:
          type: string
        requested_dimensions:
          type: integer
        failure_reason:
          type: string
        requested_at:
          type: string
          format: date-time
        last_attempted_at:
          type: string
          format: date-time
        active_vector_revision_id:
          type: string
        active_provider:
          type: string
        active_model:
          type: string
        active_dimensions:
          type: integer
    EmbeddingRecoveryRecord:
      type: object
      required:
        - id
        - memory_id
        - scope
        - action
        - actor
        - reason
        - before
        - after
        - occurred_at
      properties:
        id:
          type: string
        memory_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        cutover_plan_id:
          type: string
        action:
          $ref: '#/components/schemas/EmbeddingRecoveryAction'
        actor:
          type: string
        reason:
          type: string
        before:
          $ref: '#/components/schemas/EmbeddingRecoverySnapshot'
        after:
          $ref: '#/components/schemas/EmbeddingRecoverySnapshot'
        occurred_at:
          type: string
          format: date-time
    EmbeddingRecoveryOutcome:
      type: object
      required:
        - rebuild
        - recovery
      properties:
        rebuild:
          $ref: '#/components/schemas/EmbeddingRebuildView'
        recovery:
          $ref: '#/components/schemas/EmbeddingRecoveryRecord'
    EmbeddingRecoveryHistoryResponse:
      type: object
      required:
        - history
      properties:
        history:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingRecoveryRecord'
    EmbeddingCutoverPlanStatus:
      type: string
      enum: [draft, active, paused, cancelled, completed]
    EmbeddingCutoverItemStatus:
      type: string
      enum: [queued, rebuilding, current, failed, skipped, paused, cancelled]
    EmbeddingCutoverTarget:
      type: object
      required:
        - provider
        - model
        - dimensions
      properties:
        provider:
          type: string
        model:
          type: string
        dimensions:
          type: integer
    EmbeddingCutoverProgress:
      type: object
      required:
        - total
        - queued
        - rebuilding
        - current
        - failed
        - skipped
        - paused
        - cancelled
      properties:
        total:
          type: integer
        queued:
          type: integer
        rebuilding:
          type: integer
        current:
          type: integer
        failed:
          type: integer
        skipped:
          type: integer
        paused:
          type: integer
        cancelled:
          type: integer
    EmbeddingCutoverItem:
      type: object
      required:
        - plan_id
        - memory_id
        - scope
        - class
        - status
      properties:
        plan_id:
          type: string
        memory_id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        class:
          type: string
        status:
          $ref: '#/components/schemas/EmbeddingCutoverItemStatus'
        failure_reason:
          type: string
        active_vector_revision_id:
          type: string
        active_provider:
          type: string
        active_model:
          type: string
        active_dimensions:
          type: integer
        requested_at:
          type: string
          format: date-time
        last_attempted_at:
          type: string
          format: date-time
        updated_at:
          type: string
          format: date-time
    EmbeddingCutoverPlanRequest:
      type: object
      required:
        - target
        - wave_size
        - reason
      properties:
        target:
          $ref: '#/components/schemas/EmbeddingCutoverTarget'
        classes:
          type: array
          items:
            type: string
        wave_size:
          type: integer
        reason:
          type: string
    EmbeddingCutoverActionRequest:
      type: object
      required:
        - reason
      properties:
        reason:
          type: string
    DiagnosticFinding:
      type: object
      required:
        - severity
        - code
      properties:
        severity:
          type: string
          enum: [blocker, warning]
        code:
          type: string
        message:
          type: string
        component:
          type: string
        metadata:
          type: object
          additionalProperties:
            type: string
    EmbeddingCutoverClassBreakdown:
      type: object
      required:
        - class
        - eligible
        - drifted
        - missing_active_vector
        - missing_route
      properties:
        class:
          type: string
        eligible:
          type: integer
        drifted:
          type: integer
        missing_active_vector:
          type: integer
        missing_route:
          type: integer
    EmbeddingCutoverPlanSummary:
      type: object
      required:
        - id
        - status
      properties:
        id:
          type: string
        status:
          $ref: '#/components/schemas/EmbeddingCutoverPlanStatus'
    EmbeddingCutoverPreflightReport:
      type: object
      required:
        - component
        - decision
        - target
        - scope
        - eligible_total
        - observed_at
      properties:
        component:
          type: string
        decision:
          type: string
          enum: [allow, deny]
        blockers:
          type: array
          items:
            $ref: '#/components/schemas/DiagnosticFinding'
        warnings:
          type: array
          items:
            $ref: '#/components/schemas/DiagnosticFinding'
        target:
          $ref: '#/components/schemas/EmbeddingCutoverTarget'
        scope:
          $ref: '#/components/schemas/Scope'
        eligible_total:
          type: integer
        class_breakdown:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingCutoverClassBreakdown'
        conflicting_plan:
          $ref: '#/components/schemas/EmbeddingCutoverPlanSummary'
        observed_at:
          type: string
          format: date-time
    EmbeddingCutoverPlan:
      type: object
      required:
        - id
        - scope
        - target
        - wave_size
        - status
        - reason
        - created_by
        - created_at
        - progress
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        target:
          $ref: '#/components/schemas/EmbeddingCutoverTarget'
        classes:
          type: array
          items:
            type: string
        wave_size:
          type: integer
        status:
          $ref: '#/components/schemas/EmbeddingCutoverPlanStatus'
        reason:
          type: string
        created_by:
          type: string
        created_at:
          type: string
          format: date-time
        last_action_by:
          type: string
        last_action_reason:
          type: string
        last_action_at:
          type: string
          format: date-time
        activated_at:
          type: string
          format: date-time
        paused_at:
          type: string
          format: date-time
        cancelled_at:
          type: string
          format: date-time
        completed_at:
          type: string
          format: date-time
        progress:
          $ref: '#/components/schemas/EmbeddingCutoverProgress'
        items:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingCutoverItem'
    EmbeddingCutoverPlanListResponse:
      type: object
      required:
        - plans
      properties:
        plans:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingCutoverPlan'
    EmbeddingMemoryInspection:
      type: object
      required:
        - runtime
        - memory
        - rebuild
        - revisions
      properties:
        runtime:
          $ref: '#/components/schemas/EmbeddingRuntimeStatus'
        memory:
          $ref: '#/components/schemas/EmbeddingMemorySummary'
        rebuild:
          $ref: '#/components/schemas/EmbeddingRebuildView'
        revisions:
          type: array
          items:
            $ref: '#/components/schemas/EmbeddingVectorRevision'
    MemoryVersion:
      type: object
      required:
        - id
        - memory_id
        - version
        - state
        - content
      properties:
        id:
          type: string
        memory_id:
          type: string
        version:
          type: integer
        state:
          type: string
        content:
          type: string
        created_at:
          type: string
          format: date-time
        modified_by:
          type: string
    ProvenanceRecord:
      type: object
      required:
        - id
        - scope
        - operation
      properties:
        id:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        raw_event_id:
          type: string
        candidate_memory_id:
          type: string
        memory_id:
          type: string
        request_id:
          type: string
        actor:
          type: string
        operation:
          type: string
        created_at:
          type: string
          format: date-time
        source_context:
          type: object
          additionalProperties: true
    MemoryHistory:
      type: object
      required:
        - memory
        - versions
        - provenance
        - temporal
        - hidden
      properties:
        memory:
          $ref: '#/components/schemas/CanonicalMemory'
        versions:
          type: array
          items:
            $ref: '#/components/schemas/MemoryVersion'
        provenance:
          type: array
          items:
            $ref: '#/components/schemas/ProvenanceRecord'
        temporal:
          $ref: '#/components/schemas/TemporalHistoryMetadata'
        hidden:
          type: boolean
          description: Whether this read was authorized to include hidden records
    TemporalMetadata:
      type: object
      description: |
        Bounded temporal summary. It reports interval shape and provenance class
        without exposing raw recorded/valid instants. The origin field
        distinguishes an interval asserted by a writer (explicit) from one
        inferred by the service from recorded time (inferred), or no interval at
        all (none).
      required:
        - set
        - open_ended
        - origin
      properties:
        set:
          type: boolean
        open_ended:
          type: boolean
        origin:
          type: string
          enum:
            - none
            - explicit
            - inferred
        validity_source:
          type: string
          enum:
            - explicit
            - legacy_current_compatible
            - migrated
        malformed:
          type: boolean
          description: Present and true when the stored snapshot failed interval validation
    TemporalHistoryMetadata:
      allOf:
        - $ref: '#/components/schemas/TemporalMetadata'
        - type: object
          required:
            - version_count
            - explicit_version_count
            - inferred_version_count
            - corrections
            - has_inferred_validity
          properties:
            version_count:
              type: integer
            explicit_version_count:
              type: integer
            inferred_version_count:
              type: integer
            corrections:
              type: integer
            has_inferred_validity:
              type: boolean
    MemoryProvenanceResponse:
      type: object
      required:
        - provenance
      properties:
        provenance:
          type: array
          items:
            $ref: '#/components/schemas/ProvenanceRecord'
        temporal:
          $ref: '#/components/schemas/TemporalMetadata'
    AdminCreateMemoryRequest:
      type: object
      required:
        - class
        - content
        - reason
      properties:
        class:
          type: string
        content:
          type: string
        reason:
          type: string
    AdminUpdateMemoryRequest:
      type: object
      required:
        - content
        - expected_version
        - reason
      properties:
        content:
          type: string
        expected_version:
          type: integer
        reason:
          type: string
    AdminMergeMemoryRequest:
      type: object
      required:
        - source_memory_id
        - content
        - expected_version
        - reason
      properties:
        source_memory_id:
          type: string
        content:
          type: string
        expected_version:
          type: integer
        reason:
          type: string
    AdminReclassifyMemoryRequest:
      type: object
      required:
        - target_class
        - expected_version
        - reason
      properties:
        target_class:
          type: string
        expected_version:
          type: integer
        reason:
          type: string
    LifecycleActionRequest:
      type: object
      required:
        - reason
      properties:
        reason:
          type: string
    LifecycleActionResponse:
      type: object
      required:
        - memory_id
        - action
        - reason
      properties:
        memory_id:
          type: string
        action:
          type: string
        reason:
          type: string
    JobExecutionRecord:
      type: object
      required:
        - job_name
        - scope
        - trigger_source
        - idempotency_key
        - status
        - attempt
        - processed_count
        - started_at
      properties:
        job_name:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        trigger_source:
          type: string
        idempotency_key:
          type: string
        status:
          type: string
          enum: [running, completed, failed]
        attempt:
          type: integer
        processed_count:
          type: integer
        error_message:
          type: string
        started_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
    JobExecutionListResponse:
      type: object
      required:
        - executions
      properties:
        executions:
          type: array
          items:
            $ref: '#/components/schemas/JobExecutionRecord'
    DerivedWorkStatus:
      type: object
      required: [mode, depth, queued, running, retry, completed, exhausted, cancelled, dropped, observed_at]
      properties:
        mode:
          type: string
          enum: [postgres_durable, memory_buffer]
        depth:
          type: integer
        queued:
          type: integer
        running:
          type: integer
        retry:
          type: integer
        completed:
          type: integer
        exhausted:
          type: integer
        cancelled:
          type: integer
        dropped:
          type: integer
        oldest_pending_at:
          type: string
          format: date-time
        observed_at:
          type: string
          format: date-time
    DerivedWorkPage:
      type: object
      required: [items]
      properties:
        items:
          type: array
          items:
            type: object
            required: [id, work_key, kind, watermark, state, attempt_count, max_attempts]
            properties:
              id: {type: string}
              work_key: {type: string}
              kind: {type: string}
              watermark: {type: string}
              state: {type: string}
              attempt_count: {type: integer}
              max_attempts: {type: integer}
              failure_category: {type: string}
              loss_disposition: {type: string}
              created_at: {type: string, format: date-time}
              updated_at: {type: string, format: date-time}
              terminal_at: {type: string, format: date-time}
              detail_expires_at: {type: string, format: date-time}
        next_cursor:
          type: string
    SchedulerRunSummary:
      type: object
      required: [run_key, job_class, scope, state, attempt_count, recovery, freshness, slo, cleanup_state, observed_at]
      properties:
        run_key:
          type: string
        job_class:
          type: string
        scope:
          $ref: '#/components/schemas/Scope'
        cadence_window:
          type: string
          format: date-time
        state:
          type: string
        attempt_count:
          type: integer
        terminal_disposition:
          type: string
        recovery:
          type: string
        checkpoint:
          type: string
        source_watermark:
          type: string
        freshness:
          type: string
        slo:
          type: string
        retry_exhausted:
          type: boolean
        cleanup_state:
          type: string
        observed_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
    SchedulerRunAttempt:
      type: object
      required: [run_key, attempt, state, recovery, observed_at]
      properties:
        run_key:
          type: string
        attempt:
          type: integer
        state:
          type: string
        disposition:
          type: string
        lease_until:
          type: string
          format: date-time
        checkpoint:
          type: string
        source_watermark:
          type: string
        retry_at:
          type: string
          format: date-time
        recovery:
          type: string
        error_category:
          type: string
        observed_at:
          type: string
          format: date-time
        finished_at:
          type: string
          format: date-time
    SchedulerRunHistoryPage:
      type: object
      required: [runs]
      properties:
        runs:
          type: array
          items:
            $ref: '#/components/schemas/SchedulerRunSummary'
        next_cursor:
          type: string
    SchedulerRunActionResponse:
      type: object
      required: [run_key, status]
      properties:
        run_key:
          type: string
        status:
          type: string
    RankingRolloutPolicyCreateRequest:
      type: object
      required:
        - id
        - status
        - mode
        - surfaces
        - signal_sources
        - threshold_status
        - evidence_minimum
        - actor
        - reason
      properties:
        id:
          type: string
        status:
          type: string
          enum: [draft, diagnostics_only, dry_run, active_for_scope, disabled, rolled_back]
        mode:
          type: string
          enum: [diagnostics_only, dry_run, active_for_scope]
        surfaces:
          type: array
          minItems: 1
          items:
            type: string
            enum: [search, context]
        signal_sources:
          type: array
          minItems: 1
          items:
            type: string
            enum: [usefulness_feedback, task_evaluations, session_verification]
        threshold_status:
          type: string
          enum: [pending, satisfied, blocked]
        evidence_minimum:
          type: integer
          minimum: 0
        actor:
          type: string
        reason:
          type: string
        fusion_strategy:
          type: string
          enum: [rrf, normalized_weighted]
        fusion_version:
          type: string
          maxLength: 64
        fusion_rank_constant:
          type: integer
          minimum: 1
          maximum: 10000
        fusion_channel_weights:
          type: object
          additionalProperties:
            type: number
            minimum: 0
            maximum: 100
        fusion_per_channel_candidate:
          type: integer
          minimum: 1
          maximum: 1000
        fusion_total_candidates:
          type: integer
          minimum: 1
          maximum: 5000
        retrieval_planner_selector:
          $ref: '#/components/schemas/RetrievalPlannerRolloutSelector'
        retrieval_planner:
          $ref: '#/components/schemas/RetrievalPlannerRolloutPolicy'
    RetrievalPlannerRolloutSelector:
      type: object
      additionalProperties: false
      properties:
        session_id:
          type: string
        user_id:
          type: string
    RetrievalPlannerRolloutPolicy:
      type: object
      additionalProperties: false
      required:
        - schema_version
        - planner_version
        - policy_version
        - analysis_policy_version
        - fusion_version
        - ranking_version
        - renderer_version
        - max_candidates
        - max_candidates_per_channel
        - max_passes
        - max_latency_ns
        - max_context_items
        - max_reranker_headroom
        - expires_at
      properties:
        schema_version:
          type: string
          enum: [retrieval-planner-rollout-v1]
        planner_version:
          type: string
          enum: [retrieval-planner-v1]
        policy_version:
          type: string
          enum: [retrieval-plan-policy-v1]
        analysis_policy_version:
          type: string
          minLength: 1
          maxLength: 64
        fusion_version:
          type: string
          minLength: 1
          maxLength: 64
        ranking_version:
          type: string
          minLength: 1
          maxLength: 64
        renderer_version:
          type: string
          minLength: 1
          maxLength: 64
        max_candidates:
          type: integer
          minimum: 1
          maximum: 5000
        max_candidates_per_channel:
          type: integer
          minimum: 1
          maximum: 5000
        max_passes:
          type: integer
          minimum: 1
          maximum: 2
        max_latency_ns:
          type: integer
          format: int64
          minimum: 1
          maximum: 30000000000
        max_context_items:
          type: integer
          minimum: 1
          maximum: 1000
        max_reranker_headroom:
          type: integer
          minimum: 0
          maximum: 5000
        expires_at:
          type: string
          format: date-time
    RankingRolloutPolicy:
      allOf:
        - $ref: '#/components/schemas/RankingRolloutPolicyCreateRequest'
        - type: object
          required:
            - scope
            - created_at
            - updated_at
          properties:
            scope:
              $ref: '#/components/schemas/Scope'
            latest_dry_run_id:
              type: string
            latest_dry_run_status:
              type: string
              enum: [pending, satisfied, blocked]
            activated_at:
              type: string
              format: date-time
            disabled_at:
              type: string
              format: date-time
            rolled_back_at:
              type: string
              format: date-time
            created_at:
              type: string
              format: date-time
            updated_at:
              type: string
              format: date-time
    RankingRolloutPolicyListResponse:
      type: object
      required:
        - policies
      properties:
        policies:
          type: array
          items:
            $ref: '#/components/schemas/RankingRolloutPolicy'
`
	spec = strings.Replace(spec, "components:\n", disclosurePaths+"components:\n", 1)
	spec = strings.Replace(spec, "  /v1/memory-intents:\n", memoryRepositoryPaths+proceduralVerificationPaths+"  /v1/memory-intents:\n", 1)
	spec = strings.Replace(spec, "  /v1/provider/intents:\n", providerCorrectionPaths+"  /v1/provider/intents:\n", 1)
	spec = strings.Replace(spec, "  /v1/provider/context:\n", providerReferencePaths+providerProjectionPaths()+"  /v1/provider/context:\n", 1)
	return strings.Replace(spec+memoryRepositorySchemas+proceduralVerificationSchemas+providerContextSchemas+providerReferenceSchemas+providerProjectionSchemas+providerCorrectionSchemas+disclosureSchemas, "  /mcp:\n", "  "+mcpPath+":\n", 1)
}
