## 1. CI baseline

- [x] 1.1 Add `.github/workflows/ci.yml` running `gofmt -l`, `go vet ./...`, `go build ./...`, and `go test ./... -p 4 -count=1` on push and pull request; verify it fails on a deliberately unformatted file in a scratch branch.
- [x] 1.2 Add strict OpenSpec validation, the documentation checker, and an informational `govulncheck` step; verify the workflow file parses and the blocking jobs are deterministic.

## 2. Container build and health

- [x] 2.1 Add `TARGETOS`/`TARGETARCH`, version/commit/timestamp args, `-ldflags -X` identity injection, and OCI labels to `Dockerfile`; verify `/version` reports injected values and `docker build` works with defaults.
- [x] 2.2 Install a probe client, add the API `HEALTHCHECK`, disable it for worker/scheduler in `docker-compose.yml`, and pass build args through compose; verify `docker compose config` and the API health status transition.
- [x] 2.3 Document build args, probe behavior, and custom port configuration in self-hosting/README docs; verify `go test ./internal/docscheck/...`.

## 3. Routing and admin boundaries

- [x] 3.1 Reject root, trailing-slash, control-character, and colliding MCP paths in config/runtime; register MCP last and probe the mux; verify collision, root, and valid `/v1/mcp` cases.
- [x] 3.2 Add typed projection validation errors and a bounded admin error writer; verify validation returns 400, dependency/cancellation returns 503, unknown returns 500, and no raw storage text is echoed.

## 4. Opt-in admission control

- [x] 4.1 Add `STELE_HTTP_RATE_LIMIT_RPS`/`_BURST` config with startup validation and disabled-by-default semantics; verify invalid, zero, and enabled combinations.
- [x] 4.2 Add the per-client token-bucket middleware with health/metrics exemptions, bounded map eviction, `429` + `Retry-After`, and no credential logging; verify allow/deny/exempt/eviction tests.
- [x] 4.3 Document rate limiting, its per-replica scope, OpenAPI `429`, and environment settings; verify docs examples contain no credential-looking literals.

## 5. Verification and evidence

- [x] 5.1 Run full Go tests, `go vet ./...`, `gofmt -l`, strict OpenSpec validation, documentation checks, `docker compose config`, and `git diff --check`; record commands and results in the change before archiving.

## Evidence

- `go build ./...` and `go vet ./...`: pass.
- `go test ./... -p 1 -count=1 -parallel 1` (Windows host; `-p 4` exhausted host memory): exit 0, all packages ok.
- `gofmt -l internal openapi cmd`: no output.
- `openspec validate --all --strict`: 99 passed, 0 failed.
- `pwsh -NoProfile -File scripts/check-documentation.ps1`: docscheck and docs tests pass.
- `docker compose config --quiet`: exit 0.
- `docker build` with `STELE_VERSION=1.0.0-test`, `STELE_COMMIT=deadbeef`, `STELE_BUILD_TIMESTAMP=2026-11-26T00:00:00Z`: success; `docker image inspect` shows the matching OCI version/revision/created labels and the API `HEALTHCHECK` command.
- `git diff --check`: clean (only pre-existing line-ending notices).