package policy

import (
	"fmt"
	"strings"
	"time"
)

type RetentionClass string

const (
	RetentionClassEphemeral RetentionClass = "ephemeral"
	RetentionClassSession   RetentionClass = "session"
	RetentionClassDurable   RetentionClass = "durable"
	RetentionClassPermanent RetentionClass = "permanent"
)

func (r RetentionClass) Validate() error {
	switch RetentionClass(strings.TrimSpace(string(r))) {
	case RetentionClassEphemeral, RetentionClassSession, RetentionClassDurable, RetentionClassPermanent:
		return nil
	default:
		return fmt.Errorf("invalid retention class %q", r)
	}
}

type ForgettingAction string

const (
	ForgettingActionSuppress ForgettingAction = "suppress"
	ForgettingActionExpire   ForgettingAction = "expire"
	ForgettingActionDelete   ForgettingAction = "delete"
)

func (a ForgettingAction) Validate() error {
	switch ForgettingAction(strings.TrimSpace(string(a))) {
	case ForgettingActionSuppress, ForgettingActionExpire, ForgettingActionDelete:
		return nil
	default:
		return fmt.Errorf("invalid forgetting action %q", a)
	}
}

// FeedbackReviewPolicy configures feedback-grounded retention review. It is
// disabled by default so retention behavior stays unchanged until an operator
// opts in.
type FeedbackReviewPolicy struct {
	Enabled              bool
	NegativeThreshold    int
	ReviewWindow         time.Duration
	MinAgeFraction       float64
	TaskSuccessExtension time.Duration
	MaxHorizon           time.Duration
}

func DefaultFeedbackReviewPolicy() FeedbackReviewPolicy {
	return FeedbackReviewPolicy{
		Enabled:              false,
		NegativeThreshold:    3,
		ReviewWindow:         7 * 24 * time.Hour,
		MinAgeFraction:       0.5,
		TaskSuccessExtension: 24 * time.Hour,
		MaxHorizon:           30 * 24 * time.Hour,
	}
}

func (p FeedbackReviewPolicy) Validate() error {
	if !p.Enabled {
		return nil
	}
	if p.NegativeThreshold < 1 {
		return fmt.Errorf("feedback review negative threshold must be at least 1")
	}
	if p.ReviewWindow <= 0 {
		return fmt.Errorf("feedback review window must be positive")
	}
	if p.MinAgeFraction <= 0 || p.MinAgeFraction > 1 {
		return fmt.Errorf("feedback review min age fraction must be within (0, 1]")
	}
	if p.TaskSuccessExtension < 0 {
		return fmt.Errorf("feedback review task success extension must not be negative")
	}
	if p.MaxHorizon < p.TaskSuccessExtension {
		return fmt.Errorf("feedback review max horizon must not be smaller than the task success extension")
	}
	return nil
}

type RetentionPolicy struct {
	EphemeralTTL time.Duration
	SessionTTL   time.Duration
	DurableTTL   time.Duration
	Feedback     FeedbackReviewPolicy
}

func DefaultRetentionPolicy() RetentionPolicy {
	return RetentionPolicy{
		EphemeralTTL: time.Hour,
		SessionTTL:   24 * time.Hour,
		DurableTTL:   30 * 24 * time.Hour,
		Feedback:     DefaultFeedbackReviewPolicy(),
	}
}

func (p RetentionPolicy) Validate() error {
	if err := p.Feedback.Validate(); err != nil {
		return err
	}
	return nil
}

// TTL returns the retention boundary duration for a retention class. Permanent
// class returns an error because it has no time-based boundary.
func (p RetentionPolicy) TTL(class RetentionClass) (time.Duration, error) {
	if err := class.Validate(); err != nil {
		return 0, err
	}
	switch class {
	case RetentionClassPermanent:
		return 0, fmt.Errorf("permanent retention class has no ttl")
	case RetentionClassEphemeral:
		return p.EphemeralTTL, nil
	case RetentionClassSession:
		return p.SessionTTL, nil
	case RetentionClassDurable:
		return p.DurableTTL, nil
	default:
		return 0, fmt.Errorf("unsupported retention class %q", class)
	}
}

func (p RetentionPolicy) Expired(class RetentionClass, updatedAt, now time.Time) (bool, error) {
	if err := class.Validate(); err != nil {
		return false, err
	}

	if updatedAt.IsZero() {
		return false, fmt.Errorf("updated at is required")
	}

	if now.IsZero() {
		return false, fmt.Errorf("now is required")
	}

	switch class {
	case RetentionClassPermanent:
		return false, nil
	case RetentionClassEphemeral:
		return !updatedAt.Add(p.EphemeralTTL).After(now), nil
	case RetentionClassSession:
		return !updatedAt.Add(p.SessionTTL).After(now), nil
	case RetentionClassDurable:
		return !updatedAt.Add(p.DurableTTL).After(now), nil
	default:
		return false, fmt.Errorf("unsupported retention class %q", class)
	}
}
