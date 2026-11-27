package benchmark

import (
	"testing"
	"time"
)

func TestAggregateEvaluationReportsTokenCostWhenTelemetryPresent(t *testing.T) {
	report, err := AggregateEvaluation([]QueryEvaluation{
		{QueryID: "q1", Duration: 10 * time.Millisecond, Tokens: &TokenUsage{PromptTokens: 120, CompletionTokens: 30, TotalTokens: 150}},
		{QueryID: "q2", Duration: 20 * time.Millisecond, Tokens: &TokenUsage{PromptTokens: 80, CompletionTokens: 20, TotalTokens: 100}},
	})
	if err != nil {
		t.Fatalf("AggregateEvaluation() error = %v", err)
	}

	tokens := report.Metrics.Tokens
	if !tokens.Available {
		t.Fatal("Available = false, want true when token telemetry is present")
	}
	if tokens.PromptTokens != 200 || tokens.CompletionTokens != 50 || tokens.TotalTokens != 250 {
		t.Fatalf("token aggregates = %+v, want prompt 200 completion 50 total 250", tokens)
	}
}

func TestAggregateEvaluationMarksTokenCostUnavailableWithoutTelemetry(t *testing.T) {
	report, err := AggregateEvaluation([]QueryEvaluation{
		{QueryID: "q1", Duration: 10 * time.Millisecond},
		{QueryID: "q2", Duration: 20 * time.Millisecond},
	})
	if err != nil {
		t.Fatalf("AggregateEvaluation() error = %v", err)
	}

	tokens := report.Metrics.Tokens
	if tokens.Available {
		t.Fatal("Available = true, want false when token telemetry is absent")
	}
	if tokens.PromptTokens != 0 || tokens.CompletionTokens != 0 || tokens.TotalTokens != 0 {
		t.Fatalf("token aggregates = %+v, want zero counts when unavailable", tokens)
	}
}

func TestAggregateEvaluationRejectsInvalidTokenUsage(t *testing.T) {
	_, err := AggregateEvaluation([]QueryEvaluation{
		{QueryID: "q1", Tokens: &TokenUsage{PromptTokens: 100, CompletionTokens: 50, TotalTokens: 10}},
	})
	if err == nil {
		t.Fatal("AggregateEvaluation() error = nil, want error for invalid token usage")
	}
}

func TestAggregateEvaluationTokenAggregatesAreDeterministic(t *testing.T) {
	items := []QueryEvaluation{
		{QueryID: "q2", Duration: 20 * time.Millisecond, Tokens: &TokenUsage{PromptTokens: 80, CompletionTokens: 20, TotalTokens: 100}},
		{QueryID: "q1", Duration: 10 * time.Millisecond, Tokens: &TokenUsage{PromptTokens: 120, CompletionTokens: 30, TotalTokens: 150}},
	}
	first, err := AggregateEvaluation(items)
	if err != nil {
		t.Fatalf("AggregateEvaluation() error = %v", err)
	}
	second, err := AggregateEvaluation(items)
	if err != nil {
		t.Fatalf("AggregateEvaluation() error = %v", err)
	}
	if first.Metrics.Tokens != second.Metrics.Tokens {
		t.Fatalf("token aggregates differ across identical replays: %+v vs %+v", first.Metrics.Tokens, second.Metrics.Tokens)
	}
}
