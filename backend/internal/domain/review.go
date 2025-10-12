package domain

import "time"

// ReviewCardID identifies a spaced-repetition card.
type ReviewCardID string

// ReviewSessionID identifies a user's review session.
type ReviewSessionID string

// ReviewQuestionID identifies a quiz question instance.
type ReviewQuestionID string

// ReviewDifficulty is a coarse difficulty band (1=easy, 5=hard).
type ReviewDifficulty uint8

// ReviewQuestionMode enumerates quiz variations.
type ReviewQuestionMode string

const (
	ReviewQuestionModeDefinition ReviewQuestionMode = "definition"
	ReviewQuestionModeCloze      ReviewQuestionMode = "cloze"
	ReviewQuestionModeMultiple   ReviewQuestionMode = "multiple_choice"
)

// ReviewResult stores the outcome recorded per question.
type ReviewResult string

const (
	ReviewResultCorrect   ReviewResult = "correct"
	ReviewResultIncorrect ReviewResult = "incorrect"
	ReviewResultSkipped   ReviewResult = "skipped"
)

// ReviewCard represents spaced-repetition metadata tied to a word entry.
type ReviewCard struct {
	ID                 ReviewCardID
	WordEntryID        WordEntryID
	Difficulty         ReviewDifficulty
	ConsecutiveCorrect int
	NextReviewAt       time.Time
	LastSessionID      *ReviewSessionID
	UpdatedAt          time.Time
}

// ReviewSession is a quiz playthrough by a user.
type ReviewSession struct {
	ID             ReviewSessionID
	UserID         UserID
	StartedAt      time.Time
	CompletedAt    *time.Time
	Score          int
	TotalQuestions int
	CorrectCount   int
}

// ReviewQuestion stores individual question attempts.
type ReviewQuestion struct {
	ID           ReviewQuestionID
	SessionID    ReviewSessionID
	WordEntryID  WordEntryID
	Mode         ReviewQuestionMode
	Prompt       string
	Answer       string
	Result       ReviewResult
	RespondedAt  *time.Time
	TimeSpentSec *int
}
