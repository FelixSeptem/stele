## Why

Public MCP browse and every canonical read path that feeds a disclosure
decision currently return no disclosable records in a real deployment. The
repository's `ListCanonicalMemories`, `ReadCanonicalMemory`,
`GetLatestCanonicalByScopeAndClass`, and `ReadMemoryHistory` queries do not
select `source_metadata` or the selected canonical version, so scanned records
carry the Go zero value. `SourceMetadata.Effective()` then fails closed to
`untrusted/restricted`, `SourceVersion` stays `0`, and the public browse filter
rejects every row before shaping. The same omission degrades provider sync
snapshots and history metadata to restricted, so lineage is silently lost even
though persistence is correct.

## What Changes

- Select persisted `source_metadata` and the computed current canonical version
  in `ListCanonicalMemories`, `ReadCanonicalMemory`,
  `GetLatestCanonicalByScopeAndClass`, and per-version history reads.
- Wire the optional source destinations through `scanCanonicalMemory` and the
  QueryRow snapshot wrapper so both `pgx.Rows` and `pgx.Row` scans consume the
  same columns without changing legacy call sites.
- Add a storage-level `ListDisclosableCanonicalMemories` that filters active
  state, disclosable source trust/classification, positive source version,
  normalized path selectors, class filters, updated window, and page limit in
  SQL, ordered deterministically for stable pagination.
- Delegate `memory.ListDisclosableMemories` to that query when the store
  supports it, while keeping the existing conservative in-memory re-filter as a
  safety net; public browse keeps filtering before pagination.
- Add unit tests for scanner column combinations and SQL predicate building,
  plus a DSN-gated PostgreSQL integration test proving public browse returns
  disclosable rows, hides restricted rows without counts, and preserves
  version/history lineage.
- Update disclosure, architecture, and MCP documentation to state that read
  surfaces return persisted snapshots and that provider/MCP sync derives from
  them.

### Non-goals

- No database migration, backfill, trust upgrade, or label rewrite.
- No new public route, MCP tool, request field, or response field.
- No change to disclosure profiles, modes, grant semantics, or admin-only
  write paths.
- No relaxation of the fail-closed handling for missing or malformed legacy
  source metadata.
- No client-side eligibility inference or second listing implementation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `memory-source-trust-lineage`: canonical read surfaces must return persisted
  source snapshots and selected versions instead of zero-value metadata.
- `mcp-scope-profile-context`: public browse eligibility must be evaluated from
  persisted disclosure metadata and paginated after filtering.

## Impact

`internal/storage/postgres/repository.go`,
`internal/storage/postgres/source_metadata_repository.go`,
`internal/storage/postgres/provider_sync.go`, `internal/memory/query.go`,
`internal/mcp/adapter.go`, related unit and DSN-gated integration tests, and
`docs/context-disclosure-and-source-trust.md`, `docs/architecture.md`,
`docs/components.md`, `docs/integrations/mcp-agent-skill.md`. No OpenAPI shape
change and no migration.

Related workflow references: `openspec propose`, `openspec apply`,
`openspec validate --all --strict`, and `go test ./internal/storage/postgres
./internal/memory ./internal/mcp`.