package domain

import "time"

// EventID identifies an analytics event row.
type EventID string

// Event stores analytics events for lightweight BI.
type Event struct {
	ID        EventID
	UserID    *UserID
	Type      string
	Payload   map[string]any
	CreatedAt time.Time
}
