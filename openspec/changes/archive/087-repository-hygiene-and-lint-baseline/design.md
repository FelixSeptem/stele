## Context

The audit used `go vet`, `gofmt`, targeted static analysis, and symbol searches.
Every removal below was checked against call sites before this change. The
nested `scripts/scripts/` directory holds stale copies that differ from the
maintained scripts and have no references; the nested plan under
`docs/docs/plans/` is byte-identical to the canonical plan. The nested roadmap
notice under `docs/docs/roadmaps/` is deliberately retained because the
retrieval-quality calibration design requires existing links to keep resolving.
Because this change only removes unused code, fixes no-op statements, and
normalizes formatting, it does not need delta specs.

## Decisions

### Delete only provably unused code

Search each symbol across all packages (including tests and scripts). Remove a
helper only when no production or test call site exists. Keep exported API
surface unchanged unless the symbol is unreferenced. For cleanup errors, log a
bounded warning instead of returning a new failure path where the original code
already ignored the error.

### Preserve error text semantics

Lowercasing `ST1005` violations changes only message casing, not error identity.
Where callers or tests match on text, update both sides or introduce no new
sentinel.

### Formatting baseline

Add `.gitattributes` so Go, SQL, YAML, shell, and PowerShell files normalize to
LF while binary assets remain untouched. Run `gofmt -w` once; future CI
(format check from the delivery change) prevents drift.

### Duplicate removal

Verify with `git grep` and `rg` that no workflow, script, Makefile, or document
references the paths being removed. Compare file hashes first; if a nested file
has unique history value, move it to the canonical directory rather than
deleting it. Verified outcome: delete `scripts/scripts/` (stale, no references)
and `docs/docs/plans/2026-05-28-stele-v1-memory-service.md` (byte-identical
duplicate); keep `docs/docs/roadmaps/2026-05-28-stele-v1-roadmap.md` as the
required compatibility notice. After deletion, `git grep` for the removed paths
matches only archived OpenSpec proposals that reference the canonical
`docs/plans/...` location.

## Risks

- A symbol may be used only through reflection or build tags: run the full test
  suite and `go vet` with all packages after removal.
- Windows line endings could churn large diffs: apply `.gitattributes` and
  `gofmt` in this change only, then keep the diff mechanical.
- Deleting nested docs could break an external link: keep content that is not a
  duplicate by moving it, and confirm no tracked reference remains.

## Verification

- `go build ./...`, `go vet ./...`, `go test ./... -p 4 -count=1`.
- `gofmt -l .` returns no files.
- `git grep` shows no references to removed symbols or deleted directories.
- Strict OpenSpec validation and documentation checks still pass.