package domain

import "time"

// StreakID identifies a user's streak record.
type StreakID string

// LikeID identifies a popularity reaction between users and word entries.
type LikeID string

// ReportID identifies a moderation report entry.
type ReportID string

// Streak keeps daily activity metrics.
type Streak struct {
	ID             StreakID
	UserID         UserID
	CurrentStreak  int
	LongestStreak  int
	LastActiveDate time.Time
	UpdatedAt      time.Time
}

// Like records popularity signals across users.
type Like struct {
	ID                LikeID
	UserID            UserID
	TargetWordEntryID WordEntryID
	CreatedAt         time.Time
}

// Report captures user moderation reports.
type Report struct {
	ID          ReportID
	ReporterID  UserID
	WordEntryID WordEntryID
	Reason      string
	CreatedAt   time.Time
	Handled     bool
	HandledAt   *time.Time
}
