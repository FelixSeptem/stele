## Context

Delivery quality currently depends on contributor discipline: `gofmt`, `vet`,
full tests, and OpenSpec validation are not gated in CI. The container image is
built for one platform with no identity, and its health cannot be inspected by
orchestrators. Routing registers MCP before native handlers and accepts `/` or a
path that collides with a method route, so a native handler can be shadowed.
Admin projection failures return `err.Error()` at 400 even for dependency
failures. There is no admission control, so an internet-facing replica has no
built-in protection against a single noisy client.

## Decisions

### CI gate set

Gate `gofmt -l` (fail on output), `go vet ./...`, `go build ./...`,
`go test ./... -p 4 -count=1`, `openspec validate --all --strict`, and the
existing documentation checker on push and pull request. Run `govulncheck` as
an informational, non-blocking step so a transient vulnerability database or a
dependency advisory does not block unrelated merges. Keep the existing benchmark
and product-verification workflows unchanged.

### Build identity and platform

Accept `STELE_VERSION`, `STELE_COMMIT`, `STELE_BUILD_TIMESTAMP`,
`TARGETOS`, and `TARGETARCH`. Inject identity with
`-X github.com/FelixSeptem/stele/internal/app.BuildVersion=...` and the matching
symbols; default to `dev`/`unknown`/`unknown` when not supplied. Add
`ORG_OPENCONTAINER_IMAGE_*` labels sourced from the same args. Keep
`CGO_ENABLED=0` and `-trimpath`.

### Health probe

Install `curl` in the runtime stage (the image already installs
`ca-certificates`) and add `HEALTHCHECK CMD curl -fsS
"${STELE_HEALTHCHECK_URL:-http://127.0.0.1:8080/health}"`. Compose disables the
probe for `worker` and `scheduler`, which never bind the API port. The probe
target remains `/health`, which does not require authentication or database
readiness; `/ready` stays an operator-level readiness signal.

### MCP path collision

Validate in config that the path is non-root, has no trailing slash, and
contains no query/fragment/control characters. After all native routes are
registered, probe the mux with `GET` and `POST` and a sentinel method for the
configured exact path. If any pattern matches, log a bounded configuration
error and do not register the adapter (fail closed). Register MCP last so the
native mux remains deterministic.

### Admission control

`STELE_HTTP_RATE_LIMIT_RPS` (float) and `STELE_HTTP_RATE_LIMIT_BURST` (int)
enable a token bucket per client key. The key is a SHA-256 prefix of the API key
header when present, otherwise the remote host; raw credentials are never
stored or logged. Exempt `/health`, `/livez`, `/ready`, `/readyz`, and
`/metrics`. Reject with `429`, `Retry-After: 1`, and a bounded JSON error before
the body is decoded. The limiter is per replica and documented as such; a map
eviction pass bounds memory.

### Admin failure classification

Add a typed invalid-request sentinel for projection rebuild validation, map
validation errors to `400`, missing records to `404` when the service reports
it, context cancellation/deadline to `503`, and everything else to a generic
`500`. Never echo wrapped storage errors.

## Risks

- Full test suite runtime in CI: use `-p 4` and cache modules; keep the
  benchmark workflows separate.
- `curl` adds image size: acceptable for a working health probe; document it.
- Per-replica limiting can be bypassed across replicas: document and keep the
  feature opt-in.
- Stricter MCP path validation could reject an existing deployment: fail with an
  actionable startup error and document migration in self-hosting notes.

## Verification

- Unit tests for config validation, rate-limit middleware (allow, reject,
  retry header, exemption, credential non-disclosure), MCP collision detection,
  and admin error mapping.
- `docker build` smoke for both default and custom build args; `docker
  compose config` validation.
- Full Go tests, `go vet`, `gofmt -l`, strict OpenSpec validation, and
  documentation checks.