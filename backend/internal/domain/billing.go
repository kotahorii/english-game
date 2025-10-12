// Package domain holds the vocabulary application's core aggregates.
package domain

import "time"

// PlanType enumerates subscription tiers.
type PlanType string

const (
	// PlanTypeFree represents the base plan with limited quotas.
	PlanTypeFree PlanType = "free"
	// PlanTypePremium represents the paid plan with expanded quotas.
	PlanTypePremium PlanType = "premium"
)

// Subscription keeps the active plan for a user.
type Subscription struct {
	UserID      UserID
	Plan        PlanType
	RenewAt     *time.Time
	CancelledAt *time.Time
	UpdatedAt   time.Time
}

// Quota keeps track of plan-based usage limits.
type Quota struct {
	UserID      UserID
	PeriodStart time.Time
	RegenCount  int
	RegenLimit  int
	CardLimit   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
