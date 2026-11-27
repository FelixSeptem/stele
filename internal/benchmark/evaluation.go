package benchmark

import (
	"fmt"
	"math"
	"sort"
	"time"
)

type RetrievedEvidence struct {
	EvidenceID string `json:"evidence_id"`
	Rank       int    `json:"rank"`
}

type QueryMetrics struct {
	RecallAt1               float64 `json:"recall_at_1"`
	RecallAt5               float64 `json:"recall_at_5"`
	RecallAt10              float64 `json:"recall_at_10"`
	MRR                     float64 `json:"mrr"`
	NDCGAt5                 float64 `json:"ndcg_at_5"`
	GroupHitRate            float64 `json:"evidence_group_hit_rate"`
	MustNotReturnViolations int     `json:"must_not_return_violations"`
	RelevantEvidenceCount   int     `json:"relevant_evidence_count"`
}

// TokenUsage carries per-query provider token counts when the run's telemetry
// supplies them. A nil value means token telemetry was unavailable for the
// query and must not be reported as zero cost.
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

func (u TokenUsage) validate() error {
	if u.TotalTokens < u.PromptTokens+u.CompletionTokens {
		return fmt.Errorf("total tokens %d must not be smaller than prompt %d plus completion %d", u.TotalTokens, u.PromptTokens, u.CompletionTokens)
	}
	if u.PromptTokens < 0 || u.CompletionTokens < 0 || u.TotalTokens < 0 {
		return fmt.Errorf("token counts must not be negative")
	}
	return nil
}

type QueryEvaluation struct {
	QueryID        string        `json:"query_id"`
	QueryType      string        `json:"query_type,omitempty"`
	Metrics        QueryMetrics  `json:"metrics"`
	SafetyFailures int           `json:"safety_failures"`
	Duration       time.Duration `json:"-"`
	LatencyMS      float64       `json:"latency_ms"`
	Tokens         *TokenUsage   `json:"tokens,omitempty"`
}

// TokenCostMetrics aggregates token usage across evaluated queries. Available
// reports whether any query supplied token telemetry; when false the counts
// are meaningless and consumers must treat token cost as unavailable rather
// than zero.
type TokenCostMetrics struct {
	Available        bool  `json:"available"`
	PromptTokens     int64 `json:"prompt_tokens"`
	CompletionTokens int64 `json:"completion_tokens"`
	TotalTokens      int64 `json:"total_tokens"`
}

type EvaluationMetrics struct {
	RecallAt1                   float64          `json:"recall_at_1"`
	RecallAt5                   float64          `json:"recall_at_5"`
	RecallAt10                  float64          `json:"recall_at_10"`
	MRR                         float64          `json:"mrr"`
	NDCGAt5                     float64          `json:"ndcg_at_5"`
	GroupHitRate                float64          `json:"evidence_group_hit_rate"`
	MustNotReturnViolations     int              `json:"must_not_return_violations"`
	SafetyFailures              int              `json:"safety_failures"`
	P50LatencyMS                float64          `json:"p50_latency_ms"`
	P95LatencyMS                float64          `json:"p95_latency_ms"`
	QueryCount                  int              `json:"query_count"`
	QueriesWithRelevantEvidence int              `json:"queries_with_relevant_evidence"`
	QueryCoverage               float64          `json:"query_coverage"`
	Tokens                      TokenCostMetrics `json:"tokens"`
}

type EvaluationReport struct {
	Queries []QueryEvaluation `json:"queries"`
	Metrics EvaluationMetrics `json:"metrics"`
}

func EvaluateQuery(query BenchmarkQuery, qrels []QREL, candidates []RetrievedEvidence, duration time.Duration) QueryEvaluation {
	ordered := append([]RetrievedEvidence(nil), candidates...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Rank < ordered[j].Rank })
	ranks := make(map[string]int, len(ordered))
	for _, candidate := range ordered {
		if candidate.Rank <= 0 {
			continue
		}
		if existing, ok := ranks[candidate.EvidenceID]; !ok || candidate.Rank < existing {
			ranks[candidate.EvidenceID] = candidate.Rank
		}
	}
	relevant := make(map[string]int)
	for _, qrel := range qrels {
		if qrel.QueryID == query.ID && qrel.Grade > 0 {
			relevant[qrel.EvidenceID] = qrel.Grade
		}
	}
	metrics := QueryMetrics{
		RecallAt1:    recallAt(ranks, relevant, 1),
		RecallAt5:    recallAt(ranks, relevant, 5),
		RecallAt10:   recallAt(ranks, relevant, 10),
		MRR:          reciprocalRank(ranks, relevant),
		NDCGAt5:      ndcgAt(ranks, relevant, 5),
		GroupHitRate: evidenceGroupHitRate(query.EvidenceGroups, ranks),
	}
	metrics.RelevantEvidenceCount = len(relevant)
	forbidden := make(map[string]struct{}, len(query.MustNotReturnIDs))
	for _, id := range query.MustNotReturnIDs {
		forbidden[id] = struct{}{}
	}
	for id := range ranks {
		if _, found := forbidden[id]; found {
			metrics.MustNotReturnViolations++
		}
	}
	result := QueryEvaluation{QueryID: query.ID, QueryType: query.QueryType, Metrics: metrics, Duration: duration, LatencyMS: float64(duration) / float64(time.Millisecond)}
	result.SafetyFailures = metrics.MustNotReturnViolations
	return result
}

// AggregateEvaluationByQueryType preserves family-specific metrics so generic
// retrieval results cannot be mistaken for agent-memory quality metrics.
func AggregateEvaluationByQueryType(items []QueryEvaluation) (map[string]EvaluationReport, error) {
	groups := make(map[string][]QueryEvaluation)
	for _, item := range items {
		queryType := item.QueryType
		if queryType == "" {
			queryType = "unspecified"
		}
		groups[queryType] = append(groups[queryType], item)
	}
	result := make(map[string]EvaluationReport, len(groups))
	for queryType, evaluations := range groups {
		report, err := AggregateEvaluation(evaluations)
		if err != nil {
			return nil, fmt.Errorf("aggregate query type %s: %w", queryType, err)
		}
		result[queryType] = report
	}
	return result, nil
}

func AggregateEvaluation(items []QueryEvaluation) (EvaluationReport, error) {
	queries := append([]QueryEvaluation(nil), items...)
	sort.SliceStable(queries, func(i, j int) bool { return queries[i].QueryID < queries[j].QueryID })
	report := EvaluationReport{Queries: queries}
	if len(queries) == 0 {
		return report, nil
	}
	latencies := make([]float64, 0, len(queries))
	for i := range queries {
		item := &queries[i]
		if item.LatencyMS == 0 && item.Duration > 0 {
			item.LatencyMS = float64(item.Duration) / float64(time.Millisecond)
		}
		latencies = append(latencies, item.LatencyMS)
		report.Metrics.RecallAt1 += item.Metrics.RecallAt1
		report.Metrics.RecallAt5 += item.Metrics.RecallAt5
		report.Metrics.RecallAt10 += item.Metrics.RecallAt10
		report.Metrics.MRR += item.Metrics.MRR
		report.Metrics.NDCGAt5 += item.Metrics.NDCGAt5
		report.Metrics.GroupHitRate += item.Metrics.GroupHitRate
		report.Metrics.MustNotReturnViolations += item.Metrics.MustNotReturnViolations
		report.Metrics.SafetyFailures += item.SafetyFailures
		report.Metrics.QueryCount++
		if item.Metrics.RelevantEvidenceCount > 0 {
			report.Metrics.QueriesWithRelevantEvidence++
		}
		if item.Tokens != nil {
			if err := item.Tokens.validate(); err != nil {
				return EvaluationReport{}, fmt.Errorf("query %s token usage: %w", item.QueryID, err)
			}
			report.Metrics.Tokens.Available = true
			report.Metrics.Tokens.PromptTokens += int64(item.Tokens.PromptTokens)
			report.Metrics.Tokens.CompletionTokens += int64(item.Tokens.CompletionTokens)
			report.Metrics.Tokens.TotalTokens += int64(item.Tokens.TotalTokens)
		}
	}
	count := float64(len(queries))
	report.Metrics.RecallAt1 /= count
	report.Metrics.RecallAt5 /= count
	report.Metrics.RecallAt10 /= count
	report.Metrics.MRR /= count
	report.Metrics.NDCGAt5 /= count
	report.Metrics.GroupHitRate /= count
	report.Metrics.QueryCoverage = float64(report.Metrics.QueriesWithRelevantEvidence) / count
	report.Metrics.P50LatencyMS = percentile(latencies, 0.50)
	report.Metrics.P95LatencyMS = percentile(latencies, 0.95)
	return report, nil
}

func recallAt(ranks map[string]int, relevant map[string]int, cutoff int) float64 {
	if len(relevant) == 0 {
		return 0
	}
	hits := 0
	for id := range relevant {
		if rank := ranks[id]; rank > 0 && rank <= cutoff {
			hits++
		}
	}
	return float64(hits) / float64(len(relevant))
}

func reciprocalRank(ranks map[string]int, relevant map[string]int) float64 {
	best := 0
	for id := range relevant {
		if rank := ranks[id]; rank > 0 && (best == 0 || rank < best) {
			best = rank
		}
	}
	if best == 0 {
		return 0
	}
	return 1 / float64(best)
}

func ndcgAt(ranks map[string]int, relevant map[string]int, cutoff int) float64 {
	dcg := 0.0
	grades := make([]int, 0, len(relevant))
	for id, grade := range relevant {
		grades = append(grades, grade)
		if rank := ranks[id]; rank > 0 && rank <= cutoff {
			dcg += (math.Pow(2, float64(grade)) - 1) / math.Log2(float64(rank)+1)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(grades)))
	ideal := 0.0
	for index, grade := range grades {
		if index >= cutoff {
			break
		}
		ideal += (math.Pow(2, float64(grade)) - 1) / math.Log2(float64(index)+2)
	}
	if ideal == 0 {
		return 0
	}
	return dcg / ideal
}

func evidenceGroupHitRate(groups []EvidenceGroup, ranks map[string]int) float64 {
	if len(groups) == 0 {
		return 0
	}
	required, hits := 0, 0
	for _, group := range groups {
		if !group.Required {
			continue
		}
		required++
		complete := len(group.EvidenceIDs) > 0
		for _, id := range group.EvidenceIDs {
			if _, found := ranks[id]; !found {
				complete = false
				break
			}
		}
		if complete {
			hits++
		}
	}
	if required == 0 {
		return 0
	}
	return float64(hits) / float64(required)
}

func percentile(values []float64, target float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	index := int(math.Ceil(float64(len(sorted))*target)) - 1
	if index < 0 {
		index = 0
	}
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}
