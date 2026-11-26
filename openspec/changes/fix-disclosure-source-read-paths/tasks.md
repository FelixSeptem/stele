## 1. Canonical read SQL

- [x] 1.1 Add persisted `source_metadata` and current-version selection to `ListCanonicalMemories`, `ReadCanonicalMemory`, and `GetLatestCanonicalByScopeAndClass`; verify scanned records report the stored snapshot and a positive version.
- [x] 1.2 Add `source_metadata` and the stored version to `ReadMemoryHistory` version rows; verify each version keeps its own snapshot and prior versions are unchanged.
- [x] 1.3 Extend the QueryRow snapshot wrapper and canonical scanner to consume optional metadata/version destinations; verify rows-with and rows-without column unit tests.

## 2. Disclosable listing

- [x] 2.1 Implement `ListDisclosableCanonicalMemories` with scope, active-state, version, source trust/classification, class, path exact/prefix, updated-window, deterministic order, and limit predicates; verify predicate tests for each filter.
- [x] 2.2 Delegate `memory.ListDisclosableMemories` to the optional store interface and retain the conservative re-filter; verify browse paginates after filtering and never returns restricted/hidden records.
- [x] 2.3 Add a DSN-gated PostgreSQL integration test with unique scope, disclosable and restricted fixtures; verify browse visibility, absence of counts, and history lineage.

## 3. Provider and MCP read behavior

- [x] 3.1 Verify provider sync snapshots and MCP browse/search/citation shaping use the persisted metadata; add regression tests for low/medium and restricted sources.
- [x] 3.2 Update disclosure, architecture, components, and MCP integration docs to describe persisted-snapshot reads and browse filtering; verify `go test ./internal/docscheck/...`.

## 4. Verification and evidence

- [x] 4.1 Run focused and full Go tests, `go vet ./...`, `gofmt -l`, strict OpenSpec validation, and `git diff --check`; record the commands and results in the change before archiving.

## Evidence

- `go build ./...` and `go vet ./...`: pass.
- `go test ./... -p 1 -count=1 -parallel 1` (Windows host; `-p 4` exhausted host memory): exit 0, all packages ok.
- `gofmt -l internal openapi cmd`: no output.
- `openspec validate --all --strict`: 99 passed, 0 failed.
- `pwsh -NoProfile -File scripts/check-documentation.ps1`: docscheck and docs tests pass.
- `git diff --check`: clean.