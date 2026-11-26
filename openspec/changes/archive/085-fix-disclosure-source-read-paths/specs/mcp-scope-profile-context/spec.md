## ADDED Requirements

### Requirement: Public browse eligibility uses persisted disclosure metadata

`memory_browse` for a public principal SHALL evaluate eligibility from the
persisted source snapshot, lifecycle state, version, class, and normalized path
inside the storage query that produces the page. It MUST NOT return an empty or
truncated page when disclosable records exist because a read path omitted source
columns. Eligibility MUST be filtered before offset/limit pagination with a
deterministic order, and the adapter MUST re-validate each projected item before
shaping. Non-disclosable records, including restricted, inactive, unversioned,
or unnormalized-path rows, MUST be absent without identities, counts, or
ordering gaps that reveal them.

#### Scenario: Disclosable records exist

- **WHEN** a public principal browses an authorized scope containing active,
  versioned, disclosable records with normalized paths
- **THEN** the page is populated from persisted metadata and returns only those
  records with stable paging

#### Scenario: Page would otherwise be empty

- **WHEN** the underlying listing previously returned rows without source
  columns and shaping discarded them
- **THEN** the persistence-backed listing still returns the disclosable page and
  does not report an empty result

#### Scenario: Restricted record shares the page window

- **WHEN** restricted or inactive records fall inside the requested offset or
  limit range
- **THEN** they are filtered before pagination and do not reduce, shift, or leak
  the visible result set