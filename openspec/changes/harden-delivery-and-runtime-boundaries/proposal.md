## Why

The service has strong contract-level tests, but the default delivery path does
not enforce a baseline: CI runs only two targeted test commands, the container
build hardcodes `linux/amd64` and `-s -w` with no version identity or health
probe, a malformed `STELE_MCP_PATH` can shadow native routes, admin projection
failures echo raw internals, and there is no opt-in admission control for an
internet-facing deployment. These are operational gaps that can pass review
while producing an unverifiable image, a misleading `/version`, a shadowed
route, or an unprotected public API.

## What Changes

- Add a repository CI workflow that runs `gofmt` verification, `go vet`,
  `go build`, the full test suite with bounded parallelism, strict OpenSpec
  validation, documentation checks, and an informational vulnerability scan.
- Parameterize the container build with `TARGETOS`/`TARGETARCH`, version,
  commit, and build-timestamp build args, inject them into
  `internal/app.BuildVersion`/`BuildID`/`BuildTimestamp` via `-ldflags`, keep
  reproducible defaults, and add OCI labels.
- Install a probe client and add a `HEALTHCHECK` for the API image; disable the
  probe for worker/scheduler compose services, which do not serve HTTP.
- Reject an MCP path that is `/`, empty, a trailing-slash subtree, or any
  method-route collision; register the adapter after native routes, probe the
  mux, and fail closed with a bounded log entry instead of shadowing a route.
- Replace raw admin projection error text with bounded classification
  (`invalid_request`, `not_found`, `dependency_unavailable`, `internal`) and
  stable JSON errors that never include SQL, DSNs, driver text, or credentials.
- Add opt-in, per-replica in-memory request admission (`STELE_HTTP_RATE_LIMIT_RPS`
  and `STELE_HTTP_RATE_LIMIT_BURST`) that returns `429` with `Retry-After`,
  exempts liveness/readiness/metrics, never persists requests, and logs no
  credentials.
- Update OpenAPI reusable error documentation, `.env.local.example`,
  `docker-compose.yml`, README, self-hosting, best-practices, and MCP
  integration docs for build identity, health, and rate-limit behavior.

### Non-goals

- No distributed rate limiter, Redis, or cross-replica quota accounting.
- No default-on throttling; empty or zero settings keep current behavior.
- No new product API, MCP tool, memory lifecycle change, or database migration.
- No change to authentication, scope grants, disclosure modes, or write
  authorization.
- No container registry publishing, signing, SBOM, or multi-architecture image
  build automation beyond build-arg support.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `service-runtime-foundation`: opt-in bounded request admission and stricter
  MCP path configuration validation.
- `self-hosting-bootstrap`: build identity, target platform, health probe, and
  compose probe behavior.
- `admin-inspection-surface`: bounded, classified admin failure responses.
- `mcp-scope-profile-context`: the configured MCP path cannot shadow protected
  service routes.

## Impact

`.github/workflows/`, `Dockerfile`, `docker-compose.yml`, `internal/config`,
`internal/app` (routing, middleware, admin projection handler),
`internal/memory` (typed projection request errors), `openapi/spec.go`,
`.env.local.example`, `README.md`, `docs/self-hosting.md`,
`docs/best-practices.md`, `docs/components.md`,
`docs/integrations/mcp-agent-skill.md`, and related tests. No migration and no
public request/response field change beyond the documented `429` behavior.

Related workflow references: `openspec propose`, `openspec apply`,
`openspec validate --all --strict`, `go test ./...`, and
`pwsh -File scripts/check-documentation.ps1`.