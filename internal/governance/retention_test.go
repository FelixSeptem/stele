package governance

import (
	"context"
	"testing"
	"time"

	"github.com/FelixSeptem/stele/internal/memory"
	"github.com/FelixSeptem/stele/internal/policy"
)

func TestRetentionProcessorAppliesExpiryWhenBoundaryReached(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	repo := &stubLifecycleRepository{}
	processor := RetentionProcessor{
		Policy: policy.DefaultRetentionPolicy(),
		Forgetting: ForgettingProcessor{
			Repository: repo,
			Now:        func() time.Time { return now },
		},
		Now: func() time.Time { return now },
	}

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_123",
		Scope:          memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"},
		RetentionClass: policy.RetentionClassEphemeral,
		UpdatedAt:      now.Add(-2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if len(repo.applied) != 1 {
		t.Fatalf("len(repo.applied) = %d, want %d", len(repo.applied), 1)
	}

	if repo.applied[0].Action != policy.ForgettingActionExpire {
		t.Fatalf("Action = %q, want %q", repo.applied[0].Action, policy.ForgettingActionExpire)
	}
}

type stubFeedbackReviewSource struct {
	evidence FeedbackReviewEvidence
	err      error
	calls    int
}

func (s *stubFeedbackReviewSource) ReviewEvidence(ctx context.Context, scope memory.Scope, memoryID string, window time.Duration, now time.Time) (FeedbackReviewEvidence, error) {
	s.calls++
	return s.evidence, s.err
}

func feedbackReviewProcessor(repo *stubLifecycleRepository, source FeedbackReviewSource) RetentionProcessor {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	return RetentionProcessor{
		Policy: policy.RetentionPolicy{
			EphemeralTTL: time.Hour,
			SessionTTL:   24 * time.Hour,
			DurableTTL:   30 * 24 * time.Hour,
			Feedback: policy.FeedbackReviewPolicy{
				Enabled:              true,
				NegativeThreshold:    3,
				ReviewWindow:         7 * 24 * time.Hour,
				MinAgeFraction:       0.5,
				TaskSuccessExtension: 24 * time.Hour,
				MaxHorizon:           30 * 24 * time.Hour,
			},
		},
		Forgetting: ForgettingProcessor{
			Repository: repo,
			Now:        func() time.Time { return now },
		},
		Feedback: source,
		Now:      func() time.Time { return now },
	}
}

func TestRetentionProcessorFeedbackReviewExpiresAfterClassMinimum(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}
	repo := &stubLifecycleRepository{}
	// Durable TTL is 30d, min age fraction 0.5 -> review may fire after 15d.
	source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
		MemoryID:      "mem_fb",
		Scope:         scope,
		NegativeCount: 3,
	}}
	processor := feedbackReviewProcessor(repo, source)

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-20 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if len(repo.applied) != 1 {
		t.Fatalf("len(repo.applied) = %d, want %d", len(repo.applied), 1)
	}
	if repo.applied[0].Action != policy.ForgettingActionExpire {
		t.Fatalf("Action = %q, want %q", repo.applied[0].Action, policy.ForgettingActionExpire)
	}
	if repo.applied[0].Reason != RetentionReasonFeedbackReview {
		t.Fatalf("Reason = %q, want %q", repo.applied[0].Reason, RetentionReasonFeedbackReview)
	}
}

func TestRetentionProcessorFeedbackReviewBlockedByClassMinimum(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}
	repo := &stubLifecycleRepository{}
	source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
		MemoryID:      "mem_fb",
		Scope:         scope,
		NegativeCount: 3,
	}}
	processor := feedbackReviewProcessor(repo, source)

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-5 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(repo.applied) != 0 {
		t.Fatalf("len(repo.applied) = %d, want 0 (class minimum not elapsed)", len(repo.applied))
	}
	if source.calls != 1 {
		t.Fatalf("review source calls = %d, want 1", source.calls)
	}
}

func TestRetentionProcessorFeedbackReviewTaskSuccessDelaysExpiry(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}
	repo := &stubLifecycleRepository{}
	// Last task success 12h ago: extension boundary is 12h in the future.
	source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
		MemoryID:          "mem_fb",
		Scope:             scope,
		NegativeCount:     3,
		LastTaskSuccessAt: now.Add(-12 * time.Hour),
	}}
	processor := feedbackReviewProcessor(repo, source)

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-20 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(repo.applied) != 0 {
		t.Fatalf("len(repo.applied) = %d, want 0 (task-success extension active)", len(repo.applied))
	}

	// Task success older than the extension lets the review fire again.
	source.evidence.LastTaskSuccessAt = now.Add(-48 * time.Hour)
	if err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-20 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(repo.applied) != 1 {
		t.Fatalf("len(repo.applied) = %d, want 1 after extension elapsed", len(repo.applied))
	}
}

func TestRetentionProcessorFeedbackReviewExtensionCappedByHorizon(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}
	repo := &stubLifecycleRepository{}
	// Task success 29d ago + 24h extension = 28d ago -> already past; horizon
	// (30d) does not delay expiry since UpdatedAt is 31d old.
	source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
		MemoryID:          "mem_fb",
		Scope:             scope,
		NegativeCount:     3,
		LastTaskSuccessAt: now.Add(-29 * 24 * time.Hour),
	}}
	processor := feedbackReviewProcessor(repo, source)

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-31 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(repo.applied) != 1 {
		t.Fatalf("len(repo.applied) = %d, want 1 (horizon caps extension)", len(repo.applied))
	}
}

func TestRetentionProcessorFeedbackReviewIgnoresForeignScopeEvidence(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}
	repo := &stubLifecycleRepository{}
	source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
		MemoryID:      "mem_fb",
		Scope:         memory.Scope{Tenant: "tenant-b", Project: "project-a", Namespace: "namespace-a"},
		NegativeCount: 3,
	}}
	processor := feedbackReviewProcessor(repo, source)

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_fb",
		Scope:          scope,
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-20 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(repo.applied) != 0 {
		t.Fatalf("len(repo.applied) = %d, want 0 (foreign scope evidence)", len(repo.applied))
	}
}

func TestRetentionProcessorFeedbackReviewDisabledAndThresholdPaths(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	scope := memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"}

	t.Run("disabled policy never consults source", func(t *testing.T) {
		repo := &stubLifecycleRepository{}
		source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
			MemoryID:      "mem_fb",
			Scope:         scope,
			NegativeCount: 10,
		}}
		processor := feedbackReviewProcessor(repo, source)
		processor.Policy.Feedback.Enabled = false

		err := processor.Evaluate(context.Background(), RetentionTarget{
			MemoryID:       "mem_fb",
			Scope:          scope,
			RetentionClass: policy.RetentionClassDurable,
			UpdatedAt:      now.Add(-20 * 24 * time.Hour),
		})
		if err != nil {
			t.Fatalf("Evaluate() error = %v", err)
		}
		if source.calls != 0 {
			t.Fatalf("review source calls = %d, want 0", source.calls)
		}
		if len(repo.applied) != 0 {
			t.Fatalf("len(repo.applied) = %d, want 0", len(repo.applied))
		}
	})

	t.Run("below threshold", func(t *testing.T) {
		repo := &stubLifecycleRepository{}
		source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
			MemoryID:      "mem_fb",
			Scope:         scope,
			NegativeCount: 2,
		}}
		processor := feedbackReviewProcessor(repo, source)

		err := processor.Evaluate(context.Background(), RetentionTarget{
			MemoryID:       "mem_fb",
			Scope:          scope,
			RetentionClass: policy.RetentionClassDurable,
			UpdatedAt:      now.Add(-20 * 24 * time.Hour),
		})
		if err != nil {
			t.Fatalf("Evaluate() error = %v", err)
		}
		if len(repo.applied) != 0 {
			t.Fatalf("len(repo.applied) = %d, want 0", len(repo.applied))
		}
	})

	t.Run("permanent class skipped", func(t *testing.T) {
		repo := &stubLifecycleRepository{}
		source := &stubFeedbackReviewSource{evidence: FeedbackReviewEvidence{
			MemoryID:      "mem_fb",
			Scope:         scope,
			NegativeCount: 10,
		}}
		processor := feedbackReviewProcessor(repo, source)

		err := processor.Evaluate(context.Background(), RetentionTarget{
			MemoryID:       "mem_fb",
			Scope:          scope,
			RetentionClass: policy.RetentionClassPermanent,
			UpdatedAt:      now.Add(-365 * 24 * time.Hour),
		})
		if err != nil {
			t.Fatalf("Evaluate() error = %v", err)
		}
		if len(repo.applied) != 0 {
			t.Fatalf("len(repo.applied) = %d, want 0 (permanent class)", len(repo.applied))
		}
	})
}

func TestFeedbackReviewEvidenceValidate(t *testing.T) {
	valid := FeedbackReviewEvidence{
		MemoryID: "mem_fb",
		Scope:    memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}

	noID := valid
	noID.MemoryID = ""
	if err := noID.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error for missing memory id")
	}

	badScope := valid
	badScope.Scope = memory.Scope{Tenant: "tenant-a"}
	if err := badScope.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error for invalid scope")
	}

	negative := valid
	negative.NegativeCount = -1
	if err := negative.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want error for negative count")
	}
}

func TestRetentionProcessorSkipsUnexpiredMemory(t *testing.T) {
	now := time.Date(2026, 6, 5, 10, 0, 0, 0, time.UTC)
	repo := &stubLifecycleRepository{}
	processor := RetentionProcessor{
		Policy: policy.DefaultRetentionPolicy(),
		Forgetting: ForgettingProcessor{
			Repository: repo,
			Now:        func() time.Time { return now },
		},
		Now: func() time.Time { return now },
	}

	err := processor.Evaluate(context.Background(), RetentionTarget{
		MemoryID:       "mem_123",
		Scope:          memory.Scope{Tenant: "tenant-a", Project: "project-a", Namespace: "namespace-a"},
		RetentionClass: policy.RetentionClassDurable,
		UpdatedAt:      now.Add(-24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	if len(repo.applied) != 0 {
		t.Fatalf("len(repo.applied) = %d, want %d", len(repo.applied), 0)
	}
}
