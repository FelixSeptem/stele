## Context

The persistence layer is authoritative: `canonical_memories` and
`memory_versions` both store `source_metadata`, and versions carry monotonic
version numbers. Retrieval already selects source columns in the disclosure
search path. The canonical list/read/history paths were never updated when
source metadata became a disclosure input, so they return the Go zero value.
Because `Effective()` fails closed, this is not a disclosure leak; it is an
availability and lineage defect that makes public browse empty and provider sync
over-restrictive.

## Goals

- Every read surface used by a disclosure decision returns the stored source
  snapshot and the selected version.
- Legacy rows without a readable snapshot still resolve conservatively.
- Public browse filters and paginates against the persisted state in one
  deterministic query.

## Decisions

### Select, do not recompute

Source snapshots are append-only version data. Read paths select
`source_metadata` and `(SELECT MAX(version) ...)` (or the already-materialized
`version` on version rows) instead of recomputing labels in Go. This preserves
history semantics and avoids a second source of truth.

### One scanner helper, two scan modes

`scanWithOptionalMemoryPath` already accepts optional source destinations.
Parsing by `FieldDescriptions` works for `pgx.Rows`. `pgx.Row` (QueryRow) exposes
no column metadata before `Scan`, so the snapshot wrapper must append the source
destinations explicitly. Both wrappers share the same destination builder so a
statement cannot accidentally supply only the metadata pointer or only the
version pointer.

### SQL pushdown with a conservative re-filter

A dedicated `ListDisclosableCanonicalMemories` applies scope, lifecycle,
source-version, source-classification, path, class, time-window, and limit
predicates in SQL. `memory.ListDisclosableMemories` delegates when the store
implements the optional interface and still re-applies the cheap in-memory
checks before shaping. SQL decides eligibility; Go prevents a future regression
from leaking a non-disclosable row.

### Stable pagination

The listing applies a deterministic `ORDER BY updated_at DESC, id ASC` (plus the
same tiebreaker for offset/limit) so browse pages cannot duplicate or skip a
record when timestamps collide.

## Risks

- Query text drift between list and disclosable listing: share column and
  predicate builders and cover both with tests.
- Optional-column scans on old databases: use the existing optional-column
  helper rather than a hard column list.
- Provider sync expectations: sync snapshots will now carry real metadata, so
  update fixtures that asserted restricted defaults for seeded low sources.

## Verification

- Unit tests for rows-with/without source columns and for QueryRow snapshot
  scans.
- DSN-gated integration test with one low/medium and one restricted record in a
  unique scope; assert browse returns only the disclosable record and history
  returns persisted metadata.
- Focused package tests plus full `go test ./...`, `go vet ./...`, and strict
  OpenSpec validation.