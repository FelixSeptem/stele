## 1. Scope and disclosure resolution

- [x] 1.1 Allow public principals to resolve explicit or bound exact scope in `internal/mcp/adapter.go` without permitting widening; cover denied, missing, and dependency cases in `internal/mcp/disclosure_contract_test.go`.
- [x] 1.2 Resolve current disclosure entitlements before dependency checks for search/context/browse; verify downgrade, revocation, unconfigured, and dependency behavior.
- [x] 1.3 Extend `who_am_i` with `writable` and a bounded disclosure summary; verify admin and public responses omit credentials and raw scope values.

## 2. Disclosure-filtered reads

- [x] 2.1 Implement reference-only and bounded-content shaping in `internal/mcp/responses.go`; verify restricted sources, raw citations, scores, and empty-content behavior.
- [x] 2.2 Add `ListDisclosableMemories` in `internal/memory/query.go` and use it for public browse; verify lifecycle, source, version, path, and pagination filtering.
- [x] 2.3 Add `internal/mcp/public_read_test.go` coverage for reference versus bounded projections, restricted filtering, browse listing, and shaping helpers.

## 3. Writes, routing, and regression

- [x] 3.1 Reject public `memory_remember` and forgetting tools with `lifecycle_forbidden` before source lookup; verify no dependency call occurs.
- [x] 3.2 Fix `memory_forget_apply` body binding resolution; verify with a regression test that supplies the binding only in the request body.
- [x] 3.3 Bypass duplicate scope middleware for the configured MCP path; verify a public credential reaches the adapter at `/v1/mcp` and that the disclosure gate still denies other native routes.

## 4. Documentation and delivery

- [x] 4.1 Update the MCP integration guide, agent skill, README, documentation portal, disclosure, architecture, components, getting-started, and self-hosting docs for the public read contract.
- [x] 4.2 Add `STELE_MCP_*` settings to `.env.local.example` and `docker-compose.yml`; verify `go test ./internal/docscheck/...`.
- [x] 4.3 Run focused and full Go tests, `go vet`, strict OpenSpec validation, and `git diff --check`; record evidence before archiving.