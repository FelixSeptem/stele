## 1. Dead code removal

- [x] 1.1 Verify call sites and remove unused helpers (`writeManualMemoryVersion`, `sortDiversityCandidates`, `countAnalysisSubqueries`, `rankingRolloutAdjustment`, unused bootstrapper) and the dead retrieval memory-ID allocation; verify `go build ./...` and focused package tests.
- [x] 1.2 Remove the unused `noopRunner` mode field and empty branch in procedural verification; verify no behavior change in runner/procedural tests.

## 2. Mechanical lint fixes

- [x] 2.1 Fix ineffective assignments in retrieval diversity and governance validation, lowercase error strings in the migration runner, and handle ignored close/rollback errors with bounded logging; verify focused tests and `go vet ./...`.
- [x] 2.2 Run `go mod tidy` and confirm `go.mod`/`go.sum` reflect direct imports without version changes beyond the module graph.

## 3. Formatting and duplicates

- [x] 3.1 Add `.gitattributes` for text normalization and LF on source/script formats; run `gofmt -w` across the repository and verify `gofmt -l .` is empty and `git diff --check` passes.
- [x] 3.2 Confirm no references to `scripts/scripts/` or `docs/docs/`, preserve any unique content, delete the stale nested copies, and verify documentation checks and local links. Removed `scripts/scripts/` and the byte-identical `docs/docs/plans/2026-05-28-stele-v1-memory-service.md`; retained `docs/docs/roadmaps/2026-05-28-stele-v1-roadmap.md` as the required compatibility notice.

## 4. Verification and evidence

- [x] 4.1 Run `go build ./...`, `go vet ./...`, full tests with bounded parallelism, strict OpenSpec validation, documentation checks, and `git diff --check`; record commands and results in the change before archiving.

## Evidence

- `go build ./...` and `go vet ./...`: pass.
- `go test ./... -p 1 -count=1 -parallel 1` (Windows host; `-p 4` exhausted host memory): exit 0, all packages ok.
- `gofmt -l internal openapi cmd`: no output.
- `openspec validate --all --strict`: 99 passed, 0 failed.
- `pwsh -NoProfile -File scripts/check-documentation.ps1`: docscheck and docs tests pass.
- `git diff --check`: clean (only pre-existing line-ending notices).