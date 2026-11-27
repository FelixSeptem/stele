package policy

import (
	"testing"
	"time"
)

func TestRetentionClassValidate(t *testing.T) {
	valid := []RetentionClass{
		RetentionClassEphemeral,
		RetentionClassSession,
		RetentionClassDurable,
		RetentionClassPermanent,
	}

	for _, class := range valid {
		if err := class.Validate(); err != nil {
			t.Fatalf("Validate() error for %q = %v", class, err)
		}
	}

	if err := RetentionClass("mystery").Validate(); err == nil {
		t.Fatal("Validate() error = nil for invalid retention class")
	}
}

func TestRetentionPolicyExpired(t *testing.T) {
	policy := DefaultRetentionPolicy()
	now := mustTime(t, "2026-06-05T10:00:00Z")

	expired, err := policy.Expired(RetentionClassEphemeral, now.Add(-2*time.Hour), now)
	if err != nil {
		t.Fatalf("Expired() error = %v", err)
	}
	if !expired {
		t.Fatal("Expired() = false, want true for expired ephemeral memory")
	}

	expired, err = policy.Expired(RetentionClassPermanent, now.Add(-365*24*time.Hour), now)
	if err != nil {
		t.Fatalf("Expired() error = %v", err)
	}
	if expired {
		t.Fatal("Expired() = true, want false for permanent memory")
	}
}

func TestFeedbackReviewPolicyValidate(t *testing.T) {
	if err := DefaultFeedbackReviewPolicy().Validate(); err != nil {
		t.Fatalf("Validate() error for disabled default = %v", err)
	}

	enabled := FeedbackReviewPolicy{
		Enabled:              true,
		NegativeThreshold:    3,
		ReviewWindow:         7 * 24 * time.Hour,
		MinAgeFraction:       0.5,
		TaskSuccessExtension: 24 * time.Hour,
		MaxHorizon:           30 * 24 * time.Hour,
	}
	if err := enabled.Validate(); err != nil {
		t.Fatalf("Validate() error for valid enabled policy = %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*FeedbackReviewPolicy)
	}{
		{"zero threshold", func(p *FeedbackReviewPolicy) { p.NegativeThreshold = 0 }},
		{"negative threshold", func(p *FeedbackReviewPolicy) { p.NegativeThreshold = -1 }},
		{"zero window", func(p *FeedbackReviewPolicy) { p.ReviewWindow = 0 }},
		{"zero min age fraction", func(p *FeedbackReviewPolicy) { p.MinAgeFraction = 0 }},
		{"min age fraction above one", func(p *FeedbackReviewPolicy) { p.MinAgeFraction = 1.5 }},
		{"negative extension", func(p *FeedbackReviewPolicy) { p.TaskSuccessExtension = -time.Hour }},
		{"horizon below extension", func(p *FeedbackReviewPolicy) { p.MaxHorizon = time.Hour }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			invalid := enabled
			tc.mutate(&invalid)
			if err := invalid.Validate(); err == nil {
				t.Fatalf("Validate() error = nil, want error for %s", tc.name)
			}
		})
	}
}

func TestRetentionPolicyTTL(t *testing.T) {
	policy := DefaultRetentionPolicy()

	ttl, err := policy.TTL(RetentionClassDurable)
	if err != nil {
		t.Fatalf("TTL() error = %v", err)
	}
	if ttl != policy.DurableTTL {
		t.Fatalf("TTL() = %v, want %v", ttl, policy.DurableTTL)
	}

	if _, err := policy.TTL(RetentionClassPermanent); err == nil {
		t.Fatal("TTL() error = nil, want error for permanent class")
	}
	if _, err := policy.TTL(RetentionClass("mystery")); err == nil {
		t.Fatal("TTL() error = nil, want error for unsupported class")
	}
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("time.Parse() error = %v", err)
	}

	return parsed
}

func TestForgettingActionValidate(t *testing.T) {
	valid := []ForgettingAction{
		ForgettingActionSuppress,
		ForgettingActionExpire,
		ForgettingActionDelete,
	}

	for _, action := range valid {
		if err := action.Validate(); err != nil {
			t.Fatalf("Validate() error for %q = %v", action, err)
		}
	}

	if err := ForgettingAction("archive").Validate(); err == nil {
		t.Fatal("Validate() error = nil for invalid forgetting action")
	}
}
