## ADDED Requirements

### Requirement: Canonical read surfaces preserve persisted source snapshots

Every canonical read that feeds a disclosure, provider-sync, or history
decision SHALL return the persisted `source_metadata` snapshot and the selected
canonical version. This includes listing, single-record reads, latest-by-class
lookups, and version history. Read SQL MUST select the stored snapshot and a
version derived from persisted state rather than leaving zero values that
`Effective()` later rewrites. Per-version reads MUST return each version's own
snapshot so append-only lineage is observable. Rows whose snapshot cannot be
selected or parsed MUST continue to resolve conservatively to
`untrusted`/`restricted`; reads MUST NOT infer, upgrade, backfill, or mutate
labels.

#### Scenario: Listing returns stored snapshots

- **WHEN** a canonical listing reads records whose persisted source labels are
  `attested_data`/`low` or `attested_data`/`medium`
- **THEN** each returned record carries that snapshot and its persisted version
  instead of the fail-closed default and version zero

#### Scenario: Single read preserves lineage

- **WHEN** a caller reads one canonical record or its version history
- **THEN** the response reports the stored source snapshot and version for the
  selected record, and historical rows keep their original snapshots

#### Scenario: Legacy row has no readable snapshot

- **WHEN** a stored record predates source metadata or its snapshot cannot be
  parsed
- **THEN** the read succeeds conservatively as untrusted/restricted and does not
  substitute another record's labels