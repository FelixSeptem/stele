package postgres

import (
	"strings"
	"testing"
	"time"

	"github.com/FelixSeptem/stele/internal/memory"
)

func TestBuildDisclosableCanonicalQueryAppliesBoundedPredicates(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	query, args, err := buildDisclosableCanonicalQuery(memory.ListMemoriesInput{
		Scope:    memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"},
		Path:     "agents/research",
		Classes:  []memory.MemoryClass{memory.MemoryClassEpisodic, memory.MemoryClassSummary},
		TimeFrom: from,
		TimeTo:   to,
		Limit:    25,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 8 {
		t.Fatalf("len(args) = %d, want 8", len(args))
	}
	for _, fragment := range []string{
		"state = 'active'",
		"source_metadata->>'version' = 'source-metadata-v1'",
		"source_metadata->>'trust' IN ('untrusted', 'attested_data')",
		"source_metadata->>'classification' IN ('low', 'medium')",
		"EXISTS (SELECT 1 FROM memory_versions sv WHERE sv.memory_id = canonical_memories.id)",
		"COALESCE(NULLIF(memory_path, ''), '/') = $4",
		"class = ANY($5)",
		"updated_at >= $6",
		"updated_at <= $7",
		"ORDER BY updated_at DESC, id ASC",
		"LIMIT $8",
	} {
		if !strings.Contains(query, fragment) {
			t.Fatalf("query missing %q:\n%s", fragment, query)
		}
	}
	if strings.Contains(query, "memory_path =") {
		t.Fatalf("query compares a raw memory_path instead of the normalized path:\n%s", query)
	}
}

func TestBuildDisclosableCanonicalQueryPrefixAndRoot(t *testing.T) {
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}

	query, args, err := buildDisclosableCanonicalQuery(memory.ListMemoriesInput{Scope: scope, PathPrefix: "agents/research"})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 4 || !strings.Contains(query, "starts_with(COALESCE(NULLIF(memory_path, ''), '/'), $4 || '/')") {
		t.Fatalf("prefix query args=%v query=\n%s", args, query)
	}
	if strings.Contains(query, "LIMIT $") {
		t.Fatalf("zero limit must not emit LIMIT:\n%s", query)
	}

	rootQuery, rootArgs, err := buildDisclosableCanonicalQuery(memory.ListMemoriesInput{Scope: scope, PathPrefix: memory.MemoryPathRoot})
	if err != nil {
		t.Fatal(err)
	}
	if len(rootArgs) != 3 || strings.Contains(rootQuery, "starts_with") {
		t.Fatalf("root prefix must not add a path predicate, args=%v query=\n%s", rootArgs, rootQuery)
	}
}

func TestBuildDisclosableCanonicalQueryRejectsInvalidSelectors(t *testing.T) {
	_, _, err := buildDisclosableCanonicalQuery(memory.ListMemoriesInput{
		Scope:      memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"},
		Path:       "agents/research",
		PathPrefix: "agents",
	})
	if err == nil {
		t.Fatal("expected mutually exclusive path error")
	}
}
