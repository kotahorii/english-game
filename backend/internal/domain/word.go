// Package domain holds the vocabulary application's core aggregates.
package domain

import "time"

// WordEntryID identifies a vocabulary entry.
type WordEntryID string

// WordContentID identifies generated content variants tied to a word entry.
type WordContentID string

// WordStatus represents the lifecycle stage of a vocabulary entry.
type WordStatus string

const (
	// WordStatusDraft indicates the entry was created but not yet generated.
	WordStatusDraft WordStatus = "draft"
	// WordStatusGenerated indicates AI content has been generated for review.
	WordStatusGenerated WordStatus = "generated"
	// WordStatusActive indicates the entry is ready to review regularly.
	WordStatusActive WordStatus = "active"
	// WordStatusBlocked indicates the entry is blocked due to policy or abuse.
	WordStatusBlocked WordStatus = "blocked"
)

// WordEntry is the root aggregate for a user-submitted vocabulary item.
type WordEntry struct {
	ID        WordEntryID
	OwnerID   UserID
	Lemma     string
	Tags      []string
	Status    WordStatus
	IsPublic  bool
	CreatedAt time.Time
}

// WordContent captures AI-generated enrichments for an entry.
type WordContent struct {
	ID                  WordContentID
	WordEntryID         WordEntryID
	Version             int
	EnglishDefinition   string
	JapaneseTranslation string
	ExampleSentence     string
	ExampleTranslation  string
	QualityScore        float32
	Source              string
	GeneratedAt         time.Time
}
