## Why

The repository passes `go test` and `go vet`, but the audit still found dead
helpers, no-op assignments, lint findings, stale duplicate directories, and no
line-ending policy. Individually these are small; together they make review
noisier and let dead behavior look maintained. This change removes only
provably unused code, fixes mechanical lint findings without changing behavior,
and establishes a formatting baseline so later changes do not re-litigate it.

## What Changes

- Remove unused functions, fields, and allocations: manual version writer,
  unused diversity sorter, unused retrieval analysis helpers, no-op runner mode
  field, unused bootstrapper, and a dead memory-ID slice.
- Fix ineffective assignments and empty branches (`ineffassign`, `SA4005`,
  `SA9003`), lowercase error strings (`ST1005`), and ignored close/rollback
  errors where a bounded cleanup log is appropriate.
- Run `gofmt` across the repository and add `.gitattributes` with `text=auto`
  and explicit LF for Go, SQL, YAML, and scripts so Windows checkouts do not
  reintroduce formatting noise.
- Remove the stale nested `scripts/scripts/` copies and the byte-identical
  nested plan under `docs/docs/plans/` after verifying no build, script,
  workflow, or documentation link depends on them; retain the
  `docs/docs/roadmaps/` compatibility notice because its design requires
  existing links to keep resolving.
- Run `go mod tidy` so the module graph reflects actual direct imports.
- Verify behavior is unchanged with the full test suite, `go vet`, `gofmt -l`,
  strict OpenSpec validation, and documentation checks.

### Non-goals

- No refactor of live retrieval, governance, storage, or MCP behavior.
- No dependency upgrade, framework swap, or architecture change.
- No new lint tool installation in CI beyond the P1 gate set.
- No deletion of archived plans, roadmaps, evidence, or OpenSpec history.
- No public API, schema, documentation contract, or deployment change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a repository hygiene change with no externally observable
behavior; it opts out of delta specs through `skip_specs: true`.

## Impact

`internal/retrieval`, `internal/governance`, `internal/storage/postgres`,
`internal/app`, `internal/memory`, `internal/retrieval/diversity.go`,
`go.mod`, `go.sum`, `.gitattributes`, and removal of unreferenced nested
duplicate directories. Runtime behavior, APIs, and database state are
unchanged.

Related workflow references: `openspec propose`, `openspec apply`,
`openspec validate --all --strict`, `go vet ./...`, and `gofmt -l .`.