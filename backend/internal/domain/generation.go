// Package domain holds the vocabulary application's core aggregates.
package domain

import "time"

// GenerationJobID identifies a background generation task.
type GenerationJobID string

// GenerationJobStatus captures async generation lifecycle states.
type GenerationJobStatus string

const (
	// GenerationJobPending indicates the job is waiting for worker pickup.
	GenerationJobPending GenerationJobStatus = "pending"
	// GenerationJobProcessing indicates generation is currently running.
	GenerationJobProcessing GenerationJobStatus = "processing"
	// GenerationJobSucceeded indicates the job completed successfully.
	GenerationJobSucceeded GenerationJobStatus = "succeeded"
	// GenerationJobFailed indicates the job ended with a retryable failure.
	GenerationJobFailed GenerationJobStatus = "failed"
	// GenerationJobBlocked indicates the job is blocked pending manual action.
	GenerationJobBlocked GenerationJobStatus = "blocked"
)

// GenerationErrorCode categorises failure reasons surfaced to users.
type GenerationErrorCode string

const (
	// GenerationErrorNone means no error has occurred.
	GenerationErrorNone GenerationErrorCode = ""
	// GenerationErrorModerationBlock indicates content moderation rejected output.
	GenerationErrorModerationBlock GenerationErrorCode = "moderation_block"
	// GenerationErrorQuotaExceeded indicates the user exceeded generation quota.
	GenerationErrorQuotaExceeded GenerationErrorCode = "quota_exceeded"
	// GenerationErrorProvider indicates the AI provider returned an error.
	GenerationErrorProvider GenerationErrorCode = "provider_error"
	// GenerationErrorUnknown indicates the failure reason could not be classified.
	GenerationErrorUnknown GenerationErrorCode = "unknown"
)

// GenerationJob tracks async content generation work.
type GenerationJob struct {
	ID          GenerationJobID
	WordEntryID WordEntryID
	Attempt     int
	Status      GenerationJobStatus
	ErrorCode   GenerationErrorCode
	ErrorDetail *string
	FinishedAt  *time.Time
	RetryAfter  *time.Time
	CreatedAt   time.Time
}
