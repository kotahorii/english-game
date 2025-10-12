package domain

import "time"

// UserID uniquely identifies a user within the system.
type UserID string

// User represents the learner profile.
type User struct {
	ID          UserID
	Email       *string
	DisplayName *string
	Locale      string
	CreatedAt   time.Time
}
