package domain

import "time"

// GenerationJobID identifies a background generation task.
type GenerationJobID string

// GenerationJobStatus captures async generation lifecycle states.
type GenerationJobStatus string

const (
	GenerationJobPending    GenerationJobStatus = "pending"
	GenerationJobProcessing GenerationJobStatus = "processing"
	GenerationJobSucceeded  GenerationJobStatus = "succeeded"
	GenerationJobFailed     GenerationJobStatus = "failed"
	GenerationJobBlocked    GenerationJobStatus = "blocked"
)

// GenerationErrorCode categorises failure reasons surfaced to users.
type GenerationErrorCode string

const (
	GenerationErrorNone            GenerationErrorCode = ""
	GenerationErrorModerationBlock GenerationErrorCode = "moderation_block"
	GenerationErrorQuotaExceeded   GenerationErrorCode = "quota_exceeded"
	GenerationErrorProvider        GenerationErrorCode = "provider_error"
	GenerationErrorUnknown         GenerationErrorCode = "unknown"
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
