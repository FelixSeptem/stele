package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/FelixSeptem/stele/internal/governance"
	"github.com/FelixSeptem/stele/internal/memory"
	"github.com/FelixSeptem/stele/internal/policy"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// This integration test uses a dedicated disposable PostgreSQL database and
// verifies that public disclosure eligibility is read from persisted source
// snapshots rather than degraded to the fail-closed default.
func TestDisclosableCanonicalListingReadsPersistedSourceSnapshots(t *testing.T) {
	dsn := os.Getenv("STELE_TEST_POSTGRES_DISCLOSURE_DSN")
	if dsn == "" {
		t.Skip("STELE_TEST_POSTGRES_DISCLOSURE_DSN is not configured; skipping disclosure read-path integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := OpenPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := NewMigrationRunner().Apply(ctx, dsn); err != nil {
		t.Fatal(err)
	}

	scope := memory.Scope{Tenant: "disclosure-it-" + uuid.NewString(), Project: "project", Namespace: "namespace"}
	repository := NewRepository(pool)
	defer cleanupDisclosureFixtures(t, pool, scope)

	disclosable, err := seedDisclosureFixture(ctx, repository, scope, "disclosable fixture", "agents/research", memory.MemoryStateActive, disclosableSource())
	if err != nil {
		t.Fatalf("seed disclosable fixture: %v", err)
	}
	if _, err := seedDisclosureFixture(ctx, repository, scope, "restricted fixture", "agents/research/private", memory.MemoryStateActive, restrictedSource()); err != nil {
		t.Fatalf("seed restricted fixture: %v", err)
	}
	if _, err := seedDisclosureFixture(ctx, repository, scope, "suppressed fixture", "agents/research", memory.MemoryStateSuppressed, disclosableSource()); err != nil {
		t.Fatalf("seed suppressed fixture: %v", err)
	}

	read, err := repository.ReadCanonicalMemory(ctx, scope, disclosable.MemoryID, false)
	if err != nil {
		t.Fatalf("ReadCanonicalMemory() error = %v", err)
	}
	if read.SourceVersion <= 0 || !read.SourceMetadata.Effective().Disclosable() {
		t.Fatalf("read source version=%d metadata=%+v, want persisted disclosable snapshot", read.SourceVersion, read.SourceMetadata)
	}

	history, err := repository.ReadMemoryHistory(ctx, scope, disclosable.MemoryID, false)
	if err != nil {
		t.Fatalf("ReadMemoryHistory() error = %v", err)
	}
	if len(history.Versions) != 1 || !history.Versions[0].SourceMetadata.Effective().Disclosable() {
		t.Fatalf("history versions = %+v, want one disclosable version snapshot", history.Versions)
	}

	service := memory.NewQueryService(repository)
	items, err := service.ListDisclosableMemories(ctx, memory.ListMemoriesInput{Scope: scope, PathPrefix: "agents/research", Limit: 10})
	if err != nil {
		t.Fatalf("ListDisclosableMemories() error = %v", err)
	}
	if len(items) != 1 || items[0].ID != disclosable.MemoryID {
		t.Fatalf("ListDisclosableMemories() = %+v, want only the disclosable active record", items)
	}
	if items[0].SourceVersion <= 0 || !items[0].SourceMetadata.Effective().Disclosable() {
		t.Fatalf("listing source version=%d metadata=%+v, want persisted snapshot", items[0].SourceVersion, items[0].SourceMetadata)
	}
}

func disclosableSource() memory.SourceMetadata {
	return memory.SourceMetadata{Version: memory.SourceMetadataVersion, Trust: memory.SourceTrustAttestedData, Classification: memory.SourceClassificationLow}
}

func restrictedSource() memory.SourceMetadata {
	return memory.SourceMetadata{Version: memory.SourceMetadataVersion, Trust: memory.SourceTrustUntrusted, Classification: memory.SourceClassificationRestricted}
}

func seedDisclosureFixture(ctx context.Context, repository *Repository, scope memory.Scope, content, memoryPath string, state memory.MemoryState, source memory.SourceMetadata) (mcpPostgresFixtureRecord, error) {
	createdAt := time.Now().UTC().Truncate(time.Microsecond)
	record := mcpPostgresFixtureRecord{MemoryID: uuid.NewString(), CandidateID: uuid.NewString()}
	event, err := repository.IngestEvent(ctx, memory.IngestEventInput{
		SourceMetadata:  source,
		Scope:           scope,
		EventType:       "disclosure_fixture",
		Content:         content,
		MemoryPath:      memoryPath,
		Metadata:        map[string]any{"fixture": "disclosure-read-path"},
		SourceTimestamp: createdAt,
	}, memory.ProvenanceRecord{ID: uuid.NewString(), Scope: scope, Operation: "disclosure_fixture_ingest", Actor: "disclosure-integration", CreatedAt: createdAt})
	if err != nil {
		return record, err
	}
	record.RawEventID = event.ID
	candidate := governance.CandidateMemory{
		SourceMetadata:   source,
		ID:               record.CandidateID,
		SourceRawEventID: event.ID,
		Scope:            scope,
		MemoryPath:       memoryPath,
		Class:            memory.MemoryClassEpisodic,
		Content:          content,
		Confidence:       1,
		Importance:       1,
		Freshness:        1,
		Sensitivity:      governance.SensitivityLow,
		Mutability:       governance.MutabilityImmutable,
		RetentionClass:   policy.RetentionClassPermanent,
		Status:           governance.CandidateStatusPending,
		CreatedAt:        createdAt,
		UpdatedAt:        createdAt,
	}
	if _, err := repository.CreateCandidate(ctx, candidate, memory.ProvenanceRecord{ID: uuid.NewString(), Scope: scope, RawEventID: event.ID, Operation: "disclosure_fixture_candidate", Actor: "disclosure-integration", CreatedAt: createdAt}); err != nil {
		return record, err
	}
	if _, _, err := repository.PromoteCandidate(ctx, governance.CanonicalPromotion{
		Candidate: candidate,
		MemoryID:  record.MemoryID,
		VersionID: uuid.NewString(),
		Version:   1,
		CreatedAt: createdAt,
	}); err != nil {
		return record, err
	}
	if state != memory.MemoryStateActive {
		if _, err := repository.ApplyLifecycleAction(ctx, governance.LifecycleAction{
			MemoryID: record.MemoryID, MemoryPath: memoryPath, Scope: scope,
			Action: policy.ForgettingActionSuppress, Reason: "disclosure fixture", Actor: "disclosure-integration",
			RequestID: uuid.NewString(), AppliedAt: createdAt,
		}); err != nil {
			return record, err
		}
	}
	return record, nil
}

func cleanupDisclosureFixtures(t *testing.T, pool *pgxpool.Pool, scope memory.Scope) {
	t.Helper()
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, statement := range []string{
		`DELETE FROM provenance_links WHERE tenant=$1 AND project=$2 AND namespace=$3`,
		`DELETE FROM memory_versions WHERE memory_id IN (SELECT id FROM canonical_memories WHERE tenant=$1 AND project=$2 AND namespace=$3)`,
		`DELETE FROM canonical_memories WHERE tenant=$1 AND project=$2 AND namespace=$3`,
		`DELETE FROM candidate_memories WHERE tenant=$1 AND project=$2 AND namespace=$3`,
		`DELETE FROM raw_events WHERE tenant=$1 AND project=$2 AND namespace=$3`,
	} {
		if _, err := pool.Exec(cleanupCtx, statement, scope.Tenant, scope.Project, scope.Namespace); err != nil {
			t.Errorf("clean disclosure fixture: %v", err)
		}
	}
}
