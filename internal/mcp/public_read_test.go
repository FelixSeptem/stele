package mcp

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/memory"
	"github.com/FelixSeptem/stele/internal/retrieval"
	protocolmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func publicReadAdapter(t *testing.T, profiles []string, searcher retrieval.MemorySearcher, assembler retrieval.ContextAssembler, query interface {
	ListMemories(context.Context, memory.ListMemoriesInput) (memory.MemoryPage, error)
}) (*Adapter, requestState, memory.Scope) {
	t.Helper()
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	principal := auth.Principal{ID: "public-reader", Role: auth.PrincipalRolePublic, Status: auth.PrincipalStatusActive}
	key := principal.ID + "/tenant/project/namespace"
	adapter := NewAdapter(AdapterOptions{
		Enabled: true,
		Authorizer: scopeAuthorizerStub{
			grants:   map[string]bool{key: true},
			readOnly: map[string]bool{key: true},
			disclosure: map[string]auth.DisclosureEntitlements{key: {
				AllowedProfiles: profiles, DefaultProfile: profiles[0],
			}},
		},
		Searcher:    searcher,
		Assembler:   assembler,
		MemoryQuery: query,
		Limits:      Limits{MaxQueryBytes: 128, MaxPayloadBytes: 4096, MaxResults: 10, MaxIDs: 10},
	})
	return adapter, requestState{principal: principal}, scope
}

func publicSearchHit(scope memory.Scope) retrieval.SearchHit {
	return retrieval.SearchHit{
		Memory: memory.CanonicalMemory{
			ID: "memory-1", Scope: scope, MemoryPath: "agents/research", Class: memory.MemoryClassEpisodic,
			State: memory.MemoryStateActive, Content: "secret content", SourceVersion: 3,
			SourceMetadata: memory.SourceMetadata{Version: memory.SourceMetadataVersion, Trust: memory.SourceTrustUntrusted, Classification: memory.SourceClassificationLow},
		},
		Score:     retrieval.ScoreBreakdown{Overall: 0.99, Lexical: 0.7},
		Citations: []retrieval.Citation{{MemoryID: "memory-1", RawEventID: "event-secret", Operation: "remember"}},
	}
}

func TestPublicMCPReferenceSearchOmitsContentAndProvenance(t *testing.T) {
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	searcher := &contractSearcher{result: retrieval.SearchResult{
		Hits:     []retrieval.SearchHit{publicSearchHit(scope)},
		Temporal: &retrieval.TemporalSelection{Mode: "as_of", Omitted: 4},
	}}
	adapter, state, scope := publicReadAdapter(t, []string{auth.DisclosureProfileReference}, searcher, nil, nil)
	session := connectMCPContractSession(t, adapter, state.principal, "")
	result, err := session.CallTool(context.Background(), &protocolmcp.CallToolParams{Name: ToolSearch, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "question",
	}})
	if err != nil || result.IsError {
		t.Fatalf("memory_search result=%+v error=%v", result, err)
	}
	if !searcher.got.DisclosureRequired {
		t.Fatal("public search did not request disclosure filtering")
	}
	response := marshalToolResult(t, result)
	for _, required := range []string{`"id":"memory-1"`, `"version":3`, `"source_metadata"`} {
		if !strings.Contains(response, required) {
			t.Errorf("reference response omitted %q: %s", required, response)
		}
	}
	for _, forbidden := range []string{"secret content", "event-secret", "raw_event_id", `"score"`, "0.99", "as_of", "omitted"} {
		if strings.Contains(response, forbidden) {
			t.Errorf("reference response leaked %q: %s", forbidden, response)
		}
	}
}

func TestPublicMCPBoundedContentRequiresContentProfile(t *testing.T) {
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	searcher := &contractSearcher{result: retrieval.SearchResult{Hits: []retrieval.SearchHit{publicSearchHit(scope)}}}
	adapter, state, scope := publicReadAdapter(t, []string{auth.DisclosureProfileReference, auth.DisclosureProfileContent}, searcher, nil, nil)
	session := connectMCPContractSession(t, adapter, state.principal, "")
	result, err := session.CallTool(context.Background(), &protocolmcp.CallToolParams{Name: ToolSearch, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "question",
		"disclosure_profile": auth.DisclosureProfileContent, "response_mode": auth.ResponseModeBoundedContent,
	}})
	if err != nil || result.IsError {
		t.Fatalf("bounded memory_search result=%+v error=%v", result, err)
	}
	response := marshalToolResult(t, result)
	if !strings.Contains(response, "secret content") {
		t.Fatalf("bounded content response omitted authorized content: %s", response)
	}
	if strings.Contains(response, "event-secret") || strings.Contains(response, "0.99") {
		t.Fatalf("bounded content response leaked provenance or score: %s", response)
	}

	referenceOnly, _, _ := publicReadAdapter(t, []string{auth.DisclosureProfileReference}, searcher, nil, nil)
	denied := connectMCPContractSession(t, referenceOnly, state.principal, "")
	deniedResult, err := denied.CallTool(context.Background(), &protocolmcp.CallToolParams{Name: ToolSearch, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "question",
		"disclosure_profile": auth.DisclosureProfileContent, "response_mode": auth.ResponseModeBoundedContent,
	}})
	if err != nil || !deniedResult.IsError || !strings.Contains(marshalToolResult(t, deniedResult), "disclosure_denied") {
		t.Fatalf("ungranted bounded content result=%+v error=%v, want disclosure_denied", deniedResult, err)
	}
}

func TestPublicMCPContextProjectsOnlyDisclosableSections(t *testing.T) {
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	restricted := publicSearchHit(scope)
	restricted.Memory.ID = "restricted-memory"
	restricted.Memory.SourceMetadata.Classification = memory.SourceClassificationRestricted
	restricted.Memory.Content = "restricted content"
	assembler := &contractAssembler{result: retrieval.AssembledContext{Profile: []retrieval.SearchHit{publicSearchHit(scope), restricted}}}
	adapter, state, scope := publicReadAdapter(t, []string{auth.DisclosureProfileReference}, nil, assembler, nil)
	session := connectMCPContractSession(t, adapter, state.principal, "")
	result, err := session.CallTool(context.Background(), &protocolmcp.CallToolParams{Name: ToolContext, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace, "query": "question",
	}})
	if err != nil || result.IsError {
		t.Fatalf("memory_context result=%+v error=%v", result, err)
	}
	if !assembler.got.DisclosureRequired {
		t.Fatal("public context did not request disclosure filtering")
	}
	response := marshalToolResult(t, result)
	if !strings.Contains(response, "memory-1") || strings.Contains(response, "restricted-memory") || strings.Contains(response, "secret content") {
		t.Fatalf("context projection = %s, want disclosable reference only", response)
	}
}

func TestPublicMCPBrowseUsesDisclosableListing(t *testing.T) {
	scope := memory.Scope{Tenant: "tenant", Project: "project", Namespace: "namespace"}
	low := memory.CanonicalMemory{
		ID: "memory-1", Scope: scope, MemoryPath: "agents/research", Class: memory.MemoryClassEpisodic,
		State: memory.MemoryStateActive, Content: "browse content", SourceVersion: 2,
		SourceMetadata: memory.SourceMetadata{Version: memory.SourceMetadataVersion, Trust: memory.SourceTrustUntrusted, Classification: memory.SourceClassificationLow},
		CreatedAt:      time.Unix(100, 0).UTC(), ModifiedAt: time.Unix(200, 0).UTC(),
	}
	restricted := low
	restricted.ID = "restricted-memory"
	restricted.MemoryPath = "agents/private"
	restricted.SourceMetadata.Classification = memory.SourceClassificationHigh
	query := &disclosableQueryStub{items: []memory.CanonicalMemory{low, restricted}}
	adapter, state, scope := publicReadAdapter(t, []string{auth.DisclosureProfileReference}, nil, nil, query)
	session := connectMCPContractSession(t, adapter, state.principal, "")
	result, err := session.CallTool(context.Background(), &protocolmcp.CallToolParams{Name: ToolBrowse, Arguments: map[string]any{
		"tenant": scope.Tenant, "project": scope.Project, "namespace": scope.Namespace,
	}})
	if err != nil || result.IsError {
		t.Fatalf("memory_browse result=%+v error=%v", result, err)
	}
	if query.got.Scope != scope {
		t.Fatalf("browse scope = %+v, want exact scope", query.got)
	}
	response := marshalToolResult(t, result)
	if !strings.Contains(response, "memory-1") || !strings.Contains(response, `"version":2`) || strings.Contains(response, "restricted-memory") || strings.Contains(response, "browse content") {
		t.Fatalf("browse projection = %s, want disclosable reference only", response)
	}
}

func marshalToolResult(t *testing.T, result *protocolmcp.CallToolResult) string {
	t.Helper()
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

type disclosableQueryStub struct {
	got   memory.ListMemoriesInput
	items []memory.CanonicalMemory
}

func (q *disclosableQueryStub) ListMemories(_ context.Context, input memory.ListMemoriesInput) (memory.MemoryPage, error) {
	q.got = input
	return memory.MemoryPage{}, nil
}

func (q *disclosableQueryStub) ListDisclosableMemories(_ context.Context, input memory.ListMemoriesInput) ([]memory.CanonicalMemory, error) {
	q.got = input
	return q.items, nil
}
