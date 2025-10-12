package domain

import "time"

// WordEntryID identifies a vocabulary entry.
type WordEntryID string

// WordContentID identifies generated content variants tied to a word entry.
type WordContentID string

// WordStatus represents the lifecycle stage of a vocabulary entry.
type WordStatus string

const (
	WordStatusDraft     WordStatus = "draft"
	WordStatusGenerated WordStatus = "generated"
	WordStatusActive    WordStatus = "active"
	WordStatusBlocked   WordStatus = "blocked"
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
