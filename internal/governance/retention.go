package governance

import (
	"context"
	"fmt"
	"time"

	"github.com/FelixSeptem/stele/internal/memory"
	"github.com/FelixSeptem/stele/internal/policy"
)

type RetentionTarget struct {
	MemoryID       string
	Scope          memory.Scope
	RetentionClass policy.RetentionClass
	UpdatedAt      time.Time
}

func (t RetentionTarget) Validate() error {
	switch {
	case t.MemoryID == "":
		return fmt.Errorf("memory id is required")
	case t.Scope.Validate() != nil:
		return t.Scope.Validate()
	case t.RetentionClass.Validate() != nil:
		return t.RetentionClass.Validate()
	case t.UpdatedAt.IsZero():
		return fmt.Errorf("updated at is required")
	default:
		return nil
	}
}

// FeedbackReviewEvidence is the bounded aggregate a feedback review source
// returns for one canonical memory. Counts include only active (non-superseded)
// in-scope records within the review window.
type FeedbackReviewEvidence struct {
	MemoryID          string
	Scope             memory.Scope
	NegativeCount     int
	LastTaskSuccessAt time.Time
}

func (e FeedbackReviewEvidence) Validate() error {
	switch {
	case e.MemoryID == "":
		return fmt.Errorf("memory id is required")
	case e.Scope.Validate() != nil:
		return e.Scope.Validate()
	case e.NegativeCount < 0:
		return fmt.Errorf("negative count must not be negative")
	default:
		return nil
	}
}

// FeedbackReviewSource supplies bounded usefulness-feedback aggregates for
// retention review. Implementations MUST exclude superseded records and
// out-of-scope evidence.
type FeedbackReviewSource interface {
	ReviewEvidence(ctx context.Context, scope memory.Scope, memoryID string, window time.Duration, now time.Time) (FeedbackReviewEvidence, error)
}

// Bounded reason codes recorded on lifecycle transitions triggered by
// feedback-grounded retention review.
const RetentionReasonFeedbackReview = "feedback_retention_review"

type RetentionProcessor struct {
	Policy     policy.RetentionPolicy
	Forgetting ForgettingProcessor
	Feedback   FeedbackReviewSource
	Now        func() time.Time
}

func (p RetentionProcessor) Evaluate(ctx context.Context, target RetentionTarget) error {
	if err := target.Validate(); err != nil {
		return err
	}
	if err := p.Policy.Validate(); err != nil {
		return err
	}

	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	current := now().UTC()

	expired, err := p.Policy.Expired(target.RetentionClass, target.UpdatedAt, current)
	if err != nil {
		return err
	}
	if !expired {
		return p.evaluateFeedbackReview(ctx, target, current)
	}

	return p.Forgetting.Apply(ctx, LifecycleAction{
		MemoryID:  target.MemoryID,
		Scope:     target.Scope,
		Action:    policy.ForgettingActionExpire,
		AppliedAt: current,
	})
}

func (p RetentionProcessor) evaluateFeedbackReview(ctx context.Context, target RetentionTarget, current time.Time) error {
	if !p.Policy.Feedback.Enabled || p.Feedback == nil {
		return nil
	}
	// Permanent memories have no time boundary; feedback review never advances
	// them to expiry.
	if target.RetentionClass == policy.RetentionClassPermanent {
		return nil
	}

	evidence, err := p.Feedback.ReviewEvidence(ctx, target.Scope, target.MemoryID, p.Policy.Feedback.ReviewWindow, current)
	if err != nil {
		return err
	}
	if err := evidence.Validate(); err != nil {
		return err
	}
	// Fail closed on foreign evidence: the aggregate must come from the exact
	// same scope as the retention target.
	if evidence.Scope != target.Scope {
		return nil
	}
	if evidence.NegativeCount < p.Policy.Feedback.NegativeThreshold {
		return nil
	}

	// Retention-class minimum: feedback review may only advance expiry after a
	// fraction of the class TTL has elapsed.
	classTTL, err := p.Policy.TTL(target.RetentionClass)
	if err != nil {
		return err
	}
	minAge := time.Duration(float64(classTTL) * p.Policy.Feedback.MinAgeFraction)
	if current.Before(target.UpdatedAt.Add(minAge)) {
		return nil
	}

	// Durable task-success evidence extends the review boundary by at most the
	// configured extension, never beyond the policy maximum horizon.
	if !evidence.LastTaskSuccessAt.IsZero() {
		extensionBoundary := evidence.LastTaskSuccessAt.Add(p.Policy.Feedback.TaskSuccessExtension)
		horizonBoundary := target.UpdatedAt.Add(p.Policy.Feedback.MaxHorizon)
		if extensionBoundary.After(horizonBoundary) {
			extensionBoundary = horizonBoundary
		}
		if current.Before(extensionBoundary) {
			return nil
		}
	}

	return p.Forgetting.Apply(ctx, LifecycleAction{
		MemoryID:  target.MemoryID,
		Scope:     target.Scope,
		Action:    policy.ForgettingActionExpire,
		Reason:    RetentionReasonFeedbackReview,
		AppliedAt: current,
	})
}
