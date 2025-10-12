package httpapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/kotahorii/english-game/backend/internal/app/auth"
	"github.com/kotahorii/english-game/backend/internal/app/service"
	"github.com/kotahorii/english-game/backend/internal/domain"
)

// ServiceSet exposes the dependencies required by the HTTP transport.
type ServiceSet interface {
	Word() *service.WordService
	Review() *service.ReviewService
	Social() *service.SocialService
	Quota() *service.QuotaService
	Progress() *service.ProgressService
}

// APIHandler wires application services to ogen generated interfaces.
type APIHandler struct {
	services ServiceSet
}

// NewAPIHandler constructs an APIHandler and validates dependencies.
func NewAPIHandler(services ServiceSet) (*APIHandler, error) {
	if services == nil {
		return nil, errors.New("api handler: services must be provided")
	}
	if services.Word() == nil {
		return nil, errors.New("api handler: word service missing")
	}
	if services.Review() == nil {
		return nil, errors.New("api handler: review service missing")
	}
	if services.Social() == nil {
		return nil, errors.New("api handler: social service missing")
	}
	if services.Quota() == nil {
		return nil, errors.New("api handler: quota service missing")
	}
	if services.Progress() == nil {
		return nil, errors.New("api handler: progress service missing")
	}
	return &APIHandler{services: services}, nil
}

func (h *APIHandler) wordService() (*service.WordService, error) {
	if h == nil {
		return nil, errors.New("api handler not initialized")
	}
	svc := h.services.Word()
	if svc == nil {
		return nil, errors.New("word service unavailable")
	}
	return svc, nil
}

func (h *APIHandler) reviewService() (*service.ReviewService, error) {
	if h == nil {
		return nil, errors.New("api handler not initialized")
	}
	svc := h.services.Review()
	if svc == nil {
		return nil, errors.New("review service unavailable")
	}
	return svc, nil
}

func (h *APIHandler) socialService() (*service.SocialService, error) {
	if h == nil {
		return nil, errors.New("api handler not initialized")
	}
	svc := h.services.Social()
	if svc == nil {
		return nil, errors.New("social service unavailable")
	}
	return svc, nil
}

func (h *APIHandler) quotaService() (*service.QuotaService, error) {
	if h == nil {
		return nil, errors.New("api handler not initialized")
	}
	svc := h.services.Quota()
	if svc == nil {
		return nil, errors.New("quota service unavailable")
	}
	return svc, nil
}

func (h *APIHandler) progressService() (*service.ProgressService, error) {
	if h == nil {
		return nil, errors.New("api handler not initialized")
	}
	svc := h.services.Progress()
	if svc == nil {
		return nil, errors.New("progress service unavailable")
	}
	return svc, nil
}

// CreateWord implements createWord operation.
func (h *APIHandler) CreateWord(ctx context.Context, req *WordCreateRequest) (CreateWordRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := CreateWordUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	wordSvc, err := h.wordService()
	if err != nil {
		return nil, err
	}

	result, err := wordSvc.Create(ctx, userID, service.WordCreateInput{
		Lemma: req.Lemma,
		Tags:  req.Tags,
	})
	if err != nil {
		if errors.Is(err, service.ErrQuotaMissing) {
			res := CreateWordConflict(newErrorResponse("quota_missing", "quota is not configured for user"))
			return &res, nil
		}
		switch {
		case errors.Is(err, domain.ErrEmptyLemma):
			return newValidationError("lemma", "must not be empty"), nil
		case errors.Is(err, domain.ErrQuotaCardLimitReached),
			errors.Is(err, domain.ErrQuotaDailyLimitExceeded),
			errors.Is(err, domain.ErrQuotaWeeklyLimitExceeded):
			res := CreateWordConflict(newErrorResponse("quota_exceeded", err.Error()))
			return &res, nil
		default:
			return nil, err
		}
	}

	payload, err := mapWordEntry(result)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

// GetWord implements getWord operation.
func (h *APIHandler) GetWord(ctx context.Context, params GetWordParams) (GetWordRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := GetWordUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	wordSvc, err := h.wordService()
	if err != nil {
		return nil, err
	}

	wordID := domain.WordEntryID(params.WordId.String())
	result, err := wordSvc.Get(ctx, userID, wordID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			res := GetWordNotFound(newErrorResponse("not_found", "word not found"))
			return &res, nil
		}
		if errors.Is(err, service.ErrForbidden) {
			return nil, errors.New("access denied")
		}
		return nil, err
	}

	payload, err := mapWordEntry(result)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

// RequestRegeneration implements requestRegeneration operation.
func (h *APIHandler) RequestRegeneration(ctx context.Context, req OptRegenerateRequest, params RequestRegenerationParams) (RequestRegenerationRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := RequestRegenerationUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	wordSvc, err := h.wordService()
	if err != nil {
		return nil, err
	}

	force := false
	if req.Set {
		force = req.Value.Force.Or(false)
	}

	job, err := wordSvc.RequestRegeneration(ctx, userID, domain.WordEntryID(params.WordId.String()), force)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			res := RequestRegenerationNotFound(newErrorResponse("not_found", "word not found"))
			return &res, nil
		case errors.Is(err, service.ErrForbidden):
			res := RequestRegenerationForbidden(newErrorResponse("forbidden", "access denied"))
			return &res, nil
		case errors.Is(err, service.ErrQuotaMissing),
			errors.Is(err, domain.ErrQuotaDailyLimitExceeded),
			errors.Is(err, domain.ErrQuotaWeeklyLimitExceeded):
			res := RequestRegenerationForbidden(newErrorResponse("quota_exceeded", err.Error()))
			return &res, nil
		default:
			return nil, err
		}
	}

	var resp NilGenerationSummary
	if job != nil {
		summary, err := mapGenerationSummary(job)
		if err != nil {
			return nil, err
		}
		resp.SetTo(summary)
	} else {
		resp.SetToNull()
	}
	return &resp, nil
}

// GetNextReviewSet implements getNextReviewSet operation.
func (h *APIHandler) GetNextReviewSet(ctx context.Context, params GetNextReviewSetParams) (GetNextReviewSetRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return &ErrorResponse{Code: "unauthorized", Message: "authentication required"}, nil
	}
	reviewSvc, err := h.reviewService()
	if err != nil {
		return nil, err
	}

	limit := params.Limit.Or(10)
	sessionView, err := reviewSvc.StartSession(ctx, userID, limit)
	if err != nil {
		if errors.Is(err, service.ErrNoContent) {
			return &GetNextReviewSetNoContent{}, nil
		}
		return nil, err
	}

	payload, err := mapReviewSession(sessionView)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

// SubmitReviewAnswer implements submitReviewAnswer operation.
func (h *APIHandler) SubmitReviewAnswer(ctx context.Context, req *ReviewAnswerRequest, params SubmitReviewAnswerParams) (SubmitReviewAnswerRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := SubmitReviewAnswerUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	reviewSvc, err := h.reviewService()
	if err != nil {
		return nil, err
	}

	normalized := extractSubmittedAnswer(req.SubmittedAnswer)
	duration := time.Duration(req.DurationMs.Or(0)) * time.Millisecond
	confidence := extractConfidence(req.Confidence)
	if confidence != nil {
		if *confidence < 1 || *confidence > 5 {
			return newValidationError("confidence", "confidence must be between 1 and 5"), nil
		}
	}

	input := service.AnswerInput{
		SessionID:       domain.ReviewSessionID(params.SessionId.String()),
		QuestionID:      domain.ReviewQuestionID(req.QuestionId.String()),
		SubmittedAnswer: normalized,
		Duration:        duration,
		Confidence:      confidence,
	}

	result, err := reviewSvc.SubmitAnswer(ctx, userID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			res := SubmitReviewAnswerNotFound(newErrorResponse("not_found", "question not found"))
			return &res, nil
		case errors.Is(err, service.ErrForbidden):
			res := SubmitReviewAnswerConflict(newErrorResponse("conflict", "session ownership mismatch"))
			return &res, nil
		default:
			return nil, err
		}
	}

	payload, err := mapReviewAnswer(result)
	if err != nil {
		return nil, err
	}
	return payload, nil
}

// GetPopularWords implements getPopularWords operation.
func (h *APIHandler) GetPopularWords(ctx context.Context, params GetPopularWordsParams) (GetPopularWordsRes, error) {
	userID, _ := auth.UserIDFromContext(ctx)
	socialSvc, err := h.socialService()
	if err != nil {
		return nil, err
	}

	limit := params.Limit.Or(20)
	var since *time.Time
	if params.Since.IsSet() {
		val, ok := params.Since.Get()
		if ok {
			since = &val
		}
	}

	items, err := socialSvc.ListPopular(ctx, userID, since, limit)
	if err != nil {
		return nil, err
	}

	payload := &GetPopularWordsOK{}
	mapped := make([]PopularWord, 0, len(items))
	for _, item := range items {
		word, err := mapPopularWord(item)
		if err != nil {
			return nil, err
		}
		mapped = append(mapped, *word)
	}
	payload.Items = mapped

	return payload, nil
}

// LikeWord implements likeWord operation.
func (h *APIHandler) LikeWord(ctx context.Context, params LikeWordParams) (LikeWordRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := LikeWordUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	socialSvc, err := h.socialService()
	if err != nil {
		return nil, err
	}

	result, err := socialSvc.Like(ctx, userID, domain.WordEntryID(params.WordId.String()))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			res := LikeWordNotFound(newErrorResponse("not_found", "word not found"))
			return &res, nil
		}
		return nil, err
	}

	payload := &LikeResponse{}
	payload.Liked.SetTo(result.Liked)
	payload.Likes.SetTo(int(result.Count))
	return payload, nil
}

// UnlikeWord implements unlikeWord operation.
func (h *APIHandler) UnlikeWord(ctx context.Context, params UnlikeWordParams) (UnlikeWordRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := UnlikeWordUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	socialSvc, err := h.socialService()
	if err != nil {
		return nil, err
	}

	result, err := socialSvc.Unlike(ctx, userID, domain.WordEntryID(params.WordId.String()))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			res := UnlikeWordNotFound(newErrorResponse("not_found", "word not found"))
			return &res, nil
		}
		return nil, err
	}

	payload := &LikeResponse{}
	payload.Liked.SetTo(result.Liked)
	payload.Likes.SetTo(int(result.Count))
	return payload, nil
}

// ReportWord implements reportWord operation.
func (h *APIHandler) ReportWord(ctx context.Context, req *ReportWordRequest, params ReportWordParams) (ReportWordRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		res := ReportWordUnauthorized(newErrorResponse("unauthorized", "authentication required"))
		return &res, nil
	}
	socialSvc, err := h.socialService()
	if err != nil {
		return nil, err
	}

	reason := strings.TrimSpace(string(req.Reason))
	if reason == "" {
		return newValidationError("reason", "reason is required"), nil
	}

	var details *string
	if req.Details.IsSet() {
		if v, ok := req.Details.Get(); ok {
			details = &v
		}
	}

	if err := socialSvc.Report(ctx, userID, domain.WordEntryID(params.WordId.String()), service.ReportInput{Reason: reason, Details: details}); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			res := ReportWordNotFound(newErrorResponse("not_found", "word not found"))
			return &res, nil
		}
		return nil, err
	}

	return &ReportWordAccepted{}, nil
}

// GetQuotaSummary implements getQuotaSummary operation.
func (h *APIHandler) GetQuotaSummary(ctx context.Context) (GetQuotaSummaryRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return &ErrorResponse{Code: "unauthorized", Message: "authentication required"}, nil
	}
	quotaSvc, err := h.quotaService()
	if err != nil {
		return nil, err
	}

	summary, err := quotaSvc.Summary(ctx, userID)
	if err != nil {
		if errors.Is(err, service.ErrQuotaMissing) {
			return nil, errors.New("quota not configured")
		}
		return nil, err
	}

	payload := mapQuotaSummary(summary)
	return payload, nil
}

// GetProgressSummary implements getProgressSummary operation.
func (h *APIHandler) GetProgressSummary(ctx context.Context) (GetProgressSummaryRes, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return &ErrorResponse{Code: "unauthorized", Message: "authentication required"}, nil
	}
	progressSvc, err := h.progressService()
	if err != nil {
		return nil, err
	}

	summary, err := progressSvc.Summary(ctx, userID)
	if err != nil {
		return nil, err
	}

	payload := mapProgressSummary(summary)
	return payload, nil
}

// Helper mapping functions -------------------------------------------------

func mapWordEntry(result *service.WordResult) (*WordEntry, error) {
	if result == nil || result.Entry == nil {
		return nil, fmt.Errorf("word result empty")
	}
	wordID, err := uuid.Parse(string(result.Entry.ID))
	if err != nil {
		return nil, fmt.Errorf("invalid word id: %w", err)
	}

	payload := &WordEntry{}
	payload.ID = wordID
	payload.Lemma = result.Entry.Lemma
	payload.Tags = append([]string(nil), result.Entry.Tags...)
	payload.CreatedAt = result.Entry.CreatedAt
	payload.Status = mapWordStatus(result.Entry, result.GenerationJob)

	if result.GenerationJob != nil {
		summary, err := mapGenerationSummary(result.GenerationJob)
		if err != nil {
			return nil, err
		}
		payload.Generation.SetTo(summary)
	} else {
		payload.Generation.SetToNull()
	}

	if result.LatestContent != nil {
		content, err := mapWordContent(result.LatestContent)
		if err != nil {
			return nil, err
		}
		payload.LatestContent.SetTo(*content)
	} else {
		payload.LatestContent.SetToNull()
	}

	if result.ReviewCard != nil {
		card := mapReviewCardSummary(result.ReviewCard)
		payload.ReviewCard.SetTo(card)
	} else {
		payload.ReviewCard.SetToNull()
	}

	return payload, nil
}

func mapWordStatus(entry *domain.WordEntry, job *domain.GenerationJob) WordStatus {
	if entry == nil {
		return WordStatusDraft
	}
	switch entry.Status {
	case domain.WordStatusActive:
		return WordStatusActive
	case domain.WordStatusBlocked:
		return WordStatusBlocked
	case domain.WordStatusGenerated:
		return WordStatusGenerated
	case domain.WordStatusDraft:
		if job != nil {
			switch job.Status {
			case domain.GenerationJobPending, domain.GenerationJobProcessing:
				return WordStatusGenerating
			}
		}
		return WordStatusDraft
	default:
		return WordStatusDraft
	}
}

func mapWordContent(content *domain.WordContent) (*WordContent, error) {
	payload := &WordContent{}
	if content == nil {
		return payload, nil
	}

	if content.ID != "" {
		id, err := uuid.Parse(string(content.ID))
		if err != nil {
			return nil, err
		}
		payload.ID.SetTo(id)
	}
	payload.Version.SetTo(content.Version)
	if content.EnglishDefinition != "" {
		payload.EnglishDefinition.SetTo(content.EnglishDefinition)
	}
	if content.JapaneseTranslation != "" {
		payload.JapaneseTranslation.SetTo(content.JapaneseTranslation)
	}
	if content.ExampleSentence != "" {
		payload.ExampleSentence.SetTo(content.ExampleSentence)
	}
	if content.ExampleTranslation != "" {
		payload.ExampleSentenceJa.SetTo(content.ExampleTranslation)
	}
	if content.QualityScore != 0 {
		payload.QualityScore.SetTo(content.QualityScore)
	}
	if !content.GeneratedAt.IsZero() {
		payload.GeneratedAt.SetTo(content.GeneratedAt)
	}
	return payload, nil
}

func mapGenerationSummary(job *domain.GenerationJob) (GenerationSummary, error) {
	var summary GenerationSummary
	if job == nil {
		return summary, nil
	}
	if job.ID != "" {
		id, err := uuid.Parse(string(job.ID))
		if err != nil {
			return summary, err
		}
		summary.JobId.SetTo(id)
	}
	summary.Status.SetTo(mapGenerationStatus(job.Status))
	summary.Attempt.SetTo(job.Attempt)
	if job.ErrorCode != domain.GenerationErrorNone {
		summary.ErrorCode.SetTo(string(job.ErrorCode))
	} else {
		summary.ErrorCode.SetToNull()
	}
	if job.RetryAfter != nil {
		summary.RetryAfter.SetTo(*job.RetryAfter)
	} else {
		summary.RetryAfter.SetToNull()
	}
	if job.FinishedAt != nil {
		summary.FinishedAt.SetTo(*job.FinishedAt)
	} else {
		summary.FinishedAt.SetToNull()
	}
	return summary, nil
}

func mapGenerationStatus(status domain.GenerationJobStatus) GenerationStatus {
	switch status {
	case domain.GenerationJobPending:
		return GenerationStatusPending
	case domain.GenerationJobProcessing:
		return GenerationStatusRunning
	case domain.GenerationJobSucceeded:
		return GenerationStatusCompleted
	case domain.GenerationJobFailed:
		return GenerationStatusFailed
	case domain.GenerationJobBlocked:
		return GenerationStatusBlocked
	default:
		return GenerationStatusPending
	}
}

func mapReviewCardSummary(card *domain.ReviewCard) ReviewCardSummary {
	var summary ReviewCardSummary
	if card == nil {
		return summary
	}
	summary.NextReviewAt.SetTo(card.NextReviewAt)
	summary.Difficulty.SetTo(float32(card.Difficulty))
	summary.ConsecutiveCorrect.SetTo(card.ConsecutiveCorrect)
	return summary
}

func mapReviewSession(view *service.ReviewSessionView) (*ReviewSession, error) {
	if view == nil || view.Session == nil {
		return nil, fmt.Errorf("review session view empty")
	}
	sessionID, err := uuid.Parse(string(view.Session.ID))
	if err != nil {
		return nil, err
	}

	payload := &ReviewSession{}
	payload.SessionId = sessionID
	payload.TotalQuestions = view.Session.TotalQuestions
	expires := view.Session.StartedAt.Add(30 * time.Minute)
	payload.ExpiresAt = expires
	payload.RemainingQuestions.SetTo(view.Session.TotalQuestions)

	questions := make([]ReviewQuestion, 0, len(view.Questions))
	for _, q := range view.Questions {
		mapped, err := mapReviewQuestion(q.Question, q.Prompt)
		if err != nil {
			return nil, err
		}
		questions = append(questions, *mapped)
	}
	payload.Questions = questions

	return payload, nil
}

func mapReviewQuestion(question *domain.ReviewQuestion, prompt string) (*ReviewQuestion, error) {
	if question == nil {
		return nil, fmt.Errorf("question not provided")
	}
	questionID, err := uuid.Parse(string(question.ID))
	if err != nil {
		return nil, err
	}
	wordID, err := uuid.Parse(string(question.WordEntryID))
	if err != nil {
		return nil, err
	}

	payload := &ReviewQuestion{}
	payload.QuestionId = questionID
	payload.WordEntryId = wordID
	payload.Prompt = prompt
	payload.Mode = mapReviewMode(question.Mode)
	return payload, nil
}

func mapReviewMode(mode domain.ReviewQuestionMode) ReviewMode {
	switch mode {
	case domain.ReviewQuestionModeCloze:
		return ReviewModeCloze
	case domain.ReviewQuestionModeMultiple:
		return ReviewModeMultipleChoice
	default:
		return ReviewModeDefinition
	}
}

func mapReviewAnswer(result *service.AnswerResult) (*ReviewAnswerResponse, error) {
	questionID, err := uuid.Parse(string(result.QuestionID))
	if err != nil {
		return nil, err
	}

	payload := &ReviewAnswerResponse{}
	payload.QuestionId = questionID
	payload.Correct = result.Correct
	if result.CorrectAnswer != "" {
		payload.CorrectAnswer.SetTo(result.CorrectAnswer)
	}
	payload.ScoreDelta.SetTo(result.ScoreDelta)
	if result.NextDueAt != nil {
		payload.NextDueAt.SetTo(*result.NextDueAt)
	} else {
		payload.NextDueAt.SetToNull()
	}

	sessionInfo := ReviewAnswerResponseSession{}
	sessionID, err := uuid.Parse(string(result.SessionID))
	if err != nil {
		return nil, err
	}
	sessionInfo.SessionId.SetTo(sessionID)
	sessionInfo.RemainingQuestions.SetTo(result.Remaining)
	sessionInfo.Completed.SetTo(result.Completed)
	sessionInfo.TotalCorrect.SetTo(result.TotalCorrect)
	payload.Session.SetTo(sessionInfo)
	return payload, nil
}

func mapPopularWord(view service.PopularWordView) (*PopularWord, error) {
	if view.Word == nil {
		return nil, fmt.Errorf("popular word missing entry")
	}
	wordID, err := uuid.Parse(string(view.Word.ID))
	if err != nil {
		return nil, err
	}

	payload := &PopularWord{}
	payload.WordEntryId = wordID
	payload.Lemma = view.Word.Lemma
	payload.Likes = int(view.Likes)
	payload.LikedByUser.SetTo(view.LikedByMe)
	if view.Content != nil {
		if view.Content.EnglishDefinition != "" {
			payload.EnglishDefinition.SetTo(view.Content.EnglishDefinition)
		}
		if view.Content.JapaneseTranslation != "" {
			payload.JapaneseTranslation.SetTo(view.Content.JapaneseTranslation)
		}
	}
	payload.UpdatedAt.SetTo(view.UpdatedAt)
	return payload, nil
}

func mapQuotaSummary(summary *service.QuotaSummary) *QuotaSummary {
	payload := &QuotaSummary{}
	if summary == nil {
		return payload
	}

	payload.Regen.SetTo(mapQuotaUsage(summary.Regen))
	payload.WordLimit.SetTo(mapQuotaUsage(summary.WordLimit))
	return payload
}

func mapQuotaUsage(usage service.QuotaUsage) QuotaUsage {
	var payload QuotaUsage
	payload.Used.SetTo(usage.Used)
	payload.Remaining.SetTo(usage.Remaining)
	payload.Limit.SetTo(usage.Limit)
	if usage.PeriodEnds != nil {
		payload.PeriodEndsAt.SetTo(*usage.PeriodEnds)
	} else {
		payload.PeriodEndsAt.SetToNull()
	}
	return payload
}

func mapProgressSummary(summary *service.ProgressSummaryView) *ProgressSummary {
	payload := &ProgressSummary{}
	if summary == nil {
		return payload
	}
	payload.CurrentScore.SetTo(summary.CurrentScore)
	payload.TotalWords.SetTo(summary.TotalWords)
	payload.ActiveWords.SetTo(summary.ActiveWords)
	payload.DailyStreak.SetTo(summary.DailyStreak)
	payload.LongestStreak.SetTo(summary.LongestStreak)
	payload.WeeklySessions.SetTo(summary.WeeklySessions)
	payload.AccuracyRate.SetTo(summary.Accuracy)
	if summary.LastSessionAt != nil {
		payload.LastSessionAt.SetTo(*summary.LastSessionAt)
	} else {
		payload.LastSessionAt.SetToNull()
	}
	if summary.RegenUsage != nil {
		payload.RegenUsage.SetTo(mapQuotaUsage(*summary.RegenUsage))
	}
	return payload
}

func extractSubmittedAnswer(answer OptReviewAnswerRequestSubmittedAnswer) string {
	if !answer.IsSet() {
		return ""
	}
	value, ok := answer.Get()
	if !ok {
		return ""
	}
	if value.IsString() {
		if s, ok := value.GetString(); ok {
			return s
		}
	}
	if value.IsStringArray() {
		if arr, ok := value.GetStringArray(); ok {
			return strings.Join(arr, ",")
		}
	}
	return ""
}

func newErrorResponse(code, message string) ErrorResponse {
	return ErrorResponse{Code: code, Message: message}
}

func newValidationError(field, message string) *ValidationError {
	item := ValidationErrorDetailsItem{}
	item.Field.SetTo(field)
	item.Message.SetTo(message)
	return &ValidationError{
		Code:    "validation_error",
		Message: "validation failed",
		Details: []ValidationErrorDetailsItem{item},
	}
}

func extractConfidence(val OptInt) *int {
	if !val.IsSet() {
		return nil
	}
	v, ok := val.Get()
	if !ok {
		return nil
	}
	return &v
}
