package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/FelixSeptem/stele/internal/memory"
)

// Disclosable eligibility is evaluated in SQL so public browse pages are built
// from persisted labels, not from rows that a read path may have degraded to
// the fail-closed default.
const disclosableCanonicalSelect = `
SELECT
	id,
	tenant,
	project,
	namespace,
	memory_path,
	class,
	state,
	content,
	created_at,
	updated_at,
	temporal_fact_id,
	ingested_at,
	valid_from,
	valid_to,
	validity_source,
	source_metadata,
	(SELECT COALESCE(MAX(sv.version), 0) FROM memory_versions sv WHERE sv.memory_id = canonical_memories.id) AS source_version
FROM canonical_memories
WHERE tenant = $1
	AND project = $2
	AND namespace = $3
	AND state = 'active'
	AND source_metadata->>'version' = 'source-metadata-v1'
	AND source_metadata->>'trust' IN ('untrusted', 'attested_data')
	AND source_metadata->>'classification' IN ('low', 'medium')
	AND EXISTS (SELECT 1 FROM memory_versions sv WHERE sv.memory_id = canonical_memories.id)
`

func (r *Repository) ListDisclosableCanonicalMemories(ctx context.Context, input memory.ListMemoriesInput) ([]memory.CanonicalMemory, error) {
	query, args, err := buildDisclosableCanonicalQuery(input)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list disclosable canonical memories: %w", err)
	}
	defer rows.Close()

	memories := make([]memory.CanonicalMemory, 0)
	for rows.Next() {
		var canonical memory.CanonicalMemory
		if err := scanCanonicalMemory(rows, &canonical); err != nil {
			return nil, fmt.Errorf("scan disclosable canonical memory: %w", err)
		}
		memories = append(memories, canonical)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate disclosable canonical memories: %w", err)
	}

	return memories, nil
}

func buildDisclosableCanonicalQuery(input memory.ListMemoriesInput) (string, []any, error) {
	if err := input.Validate(); err != nil {
		return "", nil, err
	}
	selector, err := memory.NewMemoryPathSelector(input.Path, input.PathPrefix)
	if err != nil {
		return "", nil, err
	}

	var query strings.Builder
	query.WriteString(disclosableCanonicalSelect)
	args := []any{input.Scope.Tenant, input.Scope.Project, input.Scope.Namespace}

	const normalizedPath = "COALESCE(NULLIF(memory_path, ''), '/')"
	switch selector.Kind {
	case memory.MemoryPathSelectorExact:
		args = append(args, selector.Value)
		fmt.Fprintf(&query, "\tAND %s = $%d\n", normalizedPath, len(args))
	case memory.MemoryPathSelectorPrefix:
		if selector.Value != memory.MemoryPathRoot {
			args = append(args, selector.Value)
			fmt.Fprintf(&query, "\tAND (%s = $%d OR starts_with(%s, $%d || '/'))\n", normalizedPath, len(args), normalizedPath, len(args))
		}
	}

	if len(input.Classes) > 0 {
		classes := make([]string, 0, len(input.Classes))
		for _, class := range input.Classes {
			classes = append(classes, string(class))
		}
		args = append(args, classes)
		fmt.Fprintf(&query, "\tAND class = ANY($%d)\n", len(args))
	}
	if !input.TimeFrom.IsZero() {
		args = append(args, input.TimeFrom)
		fmt.Fprintf(&query, "\tAND updated_at >= $%d\n", len(args))
	}
	if !input.TimeTo.IsZero() {
		args = append(args, input.TimeTo)
		fmt.Fprintf(&query, "\tAND updated_at <= $%d\n", len(args))
	}

	query.WriteString("ORDER BY updated_at DESC, id ASC\n")
	if input.Limit > 0 {
		args = append(args, input.Limit)
		fmt.Fprintf(&query, "LIMIT $%d\n", len(args))
	}
	return query.String(), args, nil
}
