package mcp

import (
	"fmt"
	"strings"
	"time"

	"github.com/FelixSeptem/stele/internal/auth"
	"github.com/FelixSeptem/stele/internal/memory"
	"github.com/FelixSeptem/stele/internal/retrieval"
)

type SafeMemoryHit struct {
	ID             string                 `json:"id"`
	MemoryPath     string                 `json:"memory_path"`
	Class          memory.MemoryClass     `json:"class"`
	State          memory.MemoryState     `json:"state"`
	Version        int64                  `json:"version,omitempty"`
	SourceMetadata *memory.SourceMetadata `json:"source_metadata,omitempty"`
	Content        string                 `json:"content,omitempty"`
	Citations      []retrieval.Citation   `json:"citations,omitempty"`
}

type SearchResponse struct {
	Hits     []SafeMemoryHit              `json:"hits"`
	Temporal *retrieval.TemporalSelection `json:"temporal,omitempty"`
}

type ContextResponse struct {
	Profile           []SafeMemoryHit      `json:"profile"`
	RecentSession     []SafeMemoryHit      `json:"recent_session"`
	RecentEpisodes    []SafeMemoryHit      `json:"recent_episodes"`
	RelevantSummaries []SafeMemoryHit      `json:"relevant_summaries"`
	RelatedEntities   []SafeMemoryHit      `json:"related_entities"`
	Citations         []retrieval.Citation `json:"citations"`
}

type SafeMemoryResource struct {
	ID             string                  `json:"id"`
	MemoryPath     string                  `json:"memory_path"`
	Class          memory.MemoryClass      `json:"class"`
	State          memory.MemoryState      `json:"state"`
	Version        int64                   `json:"version,omitempty"`
	SourceMetadata *memory.SourceMetadata  `json:"source_metadata,omitempty"`
	Content        string                  `json:"content,omitempty"`
	CreatedAt      time.Time               `json:"created_at"`
	ModifiedAt     time.Time               `json:"modified_at"`
	Temporal       memory.TemporalMetadata `json:"temporal"`
}

type BrowseResponse struct {
	Items      []SafeMemoryResource `json:"items"`
	NextOffset int                  `json:"next_offset,omitempty"`
}

type MutationResponse struct {
	IntentID string `json:"intent_id,omitempty"`
	Status   string `json:"status,omitempty"`
	Replayed bool   `json:"replayed,omitempty"`
}

type ForgetPreviewResponse struct {
	PreviewID string   `json:"preview_id"`
	MemoryIDs []string `json:"memory_ids"`
}

type ForgetApplyResponse struct {
	PreviewID  string   `json:"preview_id"`
	AppliedIDs []string `json:"applied_ids"`
}

func shapeSearchResponse(result retrieval.SearchResult) SearchResponse {
	response := SearchResponse{Hits: make([]SafeMemoryHit, 0, len(result.Hits)), Temporal: result.Temporal}
	for _, hit := range result.Hits {
		response.Hits = append(response.Hits, safeHit(hit))
	}
	return response
}

func shapeContextResponse(result retrieval.AssembledContext) ContextResponse {
	return ContextResponse{
		Profile: shapeHits(result.Profile), RecentSession: shapeHits(result.RecentSession), RecentEpisodes: shapeHits(result.RecentEpisodes),
		RelevantSummaries: shapeHits(result.RelevantSummaries), RelatedEntities: shapeHits(result.RelatedEntities), Citations: result.Citations,
	}
}

func shapeHits(hits []retrieval.SearchHit) []SafeMemoryHit {
	out := make([]SafeMemoryHit, 0, len(hits))
	for _, hit := range hits {
		out = append(out, safeHit(hit))
	}
	return out
}

func safeHit(hit retrieval.SearchHit) SafeMemoryHit {
	return SafeMemoryHit{ID: hit.Memory.ID, MemoryPath: hit.Memory.MemoryPath, Class: hit.Memory.Class, State: hit.Memory.State, Content: hit.Memory.Content, Citations: hit.Citations}
}

func shapeBrowseResponse(page memory.MemoryPage, offset, limit int) BrowseResponse {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(page.Items) {
		return BrowseResponse{Items: []SafeMemoryResource{}}
	}
	end := len(page.Items)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	items := make([]SafeMemoryResource, 0, end-offset)
	for _, item := range page.Items[offset:end] {
		items = append(items, SafeMemoryResource{ID: item.ID, MemoryPath: item.MemoryPath, Class: item.Class, State: item.State, Content: item.Content, CreatedAt: item.CreatedAt, ModifiedAt: item.ModifiedAt, Temporal: item.Temporal})
	}
	next := 0
	if end < len(page.Items) {
		next = end
	}
	return BrowseResponse{Items: items, NextOffset: next}
}

// shapeDisclosedSearchResponse projects public search output through the
// current disclosure mode. Temporal selection counts are omitted because they
// describe candidates outside the disclosable projection.
func shapeDisclosedSearchResponse(result retrieval.SearchResult, scope memory.Scope, mode string) SearchResponse {
	return SearchResponse{Hits: shapeDisclosedHits(result.Hits, scope, mode)}
}

func shapeDisclosedContextResponse(result retrieval.AssembledContext, scope memory.Scope, mode string) ContextResponse {
	return ContextResponse{
		Profile: shapeDisclosedHits(result.Profile, scope, mode), RecentSession: shapeDisclosedHits(result.RecentSession, scope, mode),
		RecentEpisodes: shapeDisclosedHits(result.RecentEpisodes, scope, mode), RelevantSummaries: shapeDisclosedHits(result.RelevantSummaries, scope, mode),
		RelatedEntities: shapeDisclosedHits(result.RelatedEntities, scope, mode),
	}
}

func shapeDisclosedHits(hits []retrieval.SearchHit, scope memory.Scope, mode string) []SafeMemoryHit {
	out := make([]SafeMemoryHit, 0, len(hits))
	seen := make(map[string]bool, len(hits))
	for _, hit := range hits {
		m := hit.Memory
		if m.State != memory.MemoryStateActive || m.Scope.Normalized() != scope.Normalized() || m.SourceVersion <= 0 || !m.SourceMetadata.Effective().Disclosable() || !disclosedMemoryClass(m.Class) || strings.TrimSpace(m.ID) == "" {
			continue
		}
		path, err := memory.NormalizeMemoryPath(m.MemoryPath)
		if err != nil || path != m.MemoryPath || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		source := m.SourceMetadata.Effective()
		safe := SafeMemoryHit{ID: m.ID, MemoryPath: m.MemoryPath, Class: m.Class, State: m.State, Version: m.SourceVersion, SourceMetadata: &source}
		if mode == auth.ResponseModeBoundedContent {
			safe.Content = m.Content
		}
		out = append(out, safe)
	}
	return out
}

func shapeDisclosedBrowseResponse(items []memory.CanonicalMemory, scope memory.Scope, offset, limit int, mode string) BrowseResponse {
	eligible := make([]memory.CanonicalMemory, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if item.State != memory.MemoryStateActive || item.Scope.Normalized() != scope.Normalized() || item.SourceVersion <= 0 || !item.SourceMetadata.Effective().Disclosable() || !disclosedMemoryClass(item.Class) || strings.TrimSpace(item.ID) == "" {
			continue
		}
		path, err := memory.NormalizeMemoryPath(item.MemoryPath)
		if err != nil || path != item.MemoryPath || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		eligible = append(eligible, item)
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(eligible) {
		return BrowseResponse{Items: []SafeMemoryResource{}}
	}
	end := len(eligible)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	out := make([]SafeMemoryResource, 0, end-offset)
	for _, item := range eligible[offset:end] {
		source := item.SourceMetadata.Effective()
		resource := SafeMemoryResource{
			ID: item.ID, MemoryPath: item.MemoryPath, Class: item.Class, State: item.State,
			Version: item.SourceVersion, SourceMetadata: &source, CreatedAt: item.CreatedAt,
			ModifiedAt: item.ModifiedAt, Temporal: memory.NewTemporalMetadata(item.TemporalValidity),
		}
		if mode == auth.ResponseModeBoundedContent {
			resource.Content = item.Content
		}
		out = append(out, resource)
	}
	next := 0
	if end < len(eligible) {
		next = end
	}
	return BrowseResponse{Items: out, NextOffset: next}
}

func disclosedMemoryClass(class memory.MemoryClass) bool {
	switch class {
	case memory.MemoryClassProfile, memory.MemoryClassEpisodic, memory.MemoryClassProcedural, memory.MemoryClassSummary, memory.MemoryClassRelation:
		return true
	default:
		return false
	}
}

func parseTemporal(asOf, validFrom, validTo string) (memory.TemporalConstraint, error) {
	asOf, validFrom, validTo = strings.TrimSpace(asOf), strings.TrimSpace(validFrom), strings.TrimSpace(validTo)
	if asOf != "" && (validFrom != "" || validTo != "") {
		return memory.TemporalConstraint{}, fmt.Errorf("invalid temporal selector")
	}
	if asOf != "" {
		parsed, err := time.Parse(time.RFC3339, asOf)
		if err != nil {
			return memory.TemporalConstraint{}, fmt.Errorf("invalid temporal selector")
		}
		return memory.TemporalConstraint{Mode: memory.TemporalSelectionAsOf, AsOf: &parsed}, nil
	}
	if (validFrom == "") != (validTo == "") {
		return memory.TemporalConstraint{}, fmt.Errorf("invalid temporal selector")
	}
	if validFrom == "" {
		return memory.TemporalConstraint{}, nil
	}
	from, err := time.Parse(time.RFC3339, validFrom)
	if err != nil {
		return memory.TemporalConstraint{}, fmt.Errorf("invalid temporal selector")
	}
	to, err := time.Parse(time.RFC3339, validTo)
	if err != nil || !to.After(from) {
		return memory.TemporalConstraint{}, fmt.Errorf("invalid temporal selector")
	}
	return memory.TemporalConstraint{Mode: memory.TemporalSelectionDuring, ValidFrom: &from, ValidTo: &to}, nil
}

func safeValidationError(error) error { return mcpError(ErrorValidation, "invalid_request") }
