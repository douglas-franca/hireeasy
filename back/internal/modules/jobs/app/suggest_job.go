package app

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

const (
	// suggestionTimeout bounds the whole suggestion, including the provider's retries.
	suggestionTimeout = 60 * time.Second

	// minBriefingLength is the shortest briefing, in characters, that carries
	// enough to draft a job. Spaces around the text do not count.
	minBriefingLength = 20
)

// SuggestJob drafts a job and its criteria from a recruiter's free text.
// It saves nothing: the recruiter reviews the suggestion and saves it with the
// create job and add criterion operations.
type SuggestJob struct {
	access  CompanyAccess
	drafter JobDrafter
}

func NewSuggestJob(access CompanyAccess, drafter JobDrafter) *SuggestJob {
	return &SuggestJob{
		access:  access,
		drafter: drafter,
	}
}

func (u *SuggestJob) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	briefing string,
) (*JobSuggestion, error) {
	if err := u.access.EnsureMember(ctx, userID, companyID); err != nil {
		return nil, err
	}

	briefing = strings.TrimSpace(briefing)
	if utf8.RuneCountInString(briefing) < minBriefingLength {
		return nil, domain.ErrInvalidBriefing
	}

	ctx, cancel := context.WithTimeout(ctx, suggestionTimeout)
	defer cancel()

	var suggestion *JobSuggestion
	var err error
	for attempt := 1; attempt <= invalidResponseAttempts; attempt++ {
		suggestion, err = u.suggestOnce(ctx, briefing)
		if !errors.Is(err, ErrAIInvalidResponse) {
			break
		}
	}
	if err != nil {
		// The client only gets a generic error, so the cause is kept in the log.
		// It holds statuses and reasons, never the briefing or the AI's answer.
		log.Printf("job suggestion failed: company=%s cause=%v", companyID, err)

		return nil, suggestionError(err)
	}

	return suggestion, nil
}

func (u *SuggestJob) suggestOnce(ctx context.Context, briefing string) (*JobSuggestion, error) {
	raw, err := u.drafter.SuggestJob(ctx, briefing)
	if err != nil {
		return nil, err
	}

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		return nil, err
	}

	lintSuggestion(suggestion)

	return suggestion, nil
}

// suggestionError turns provider failures into errors that are safe to show.
func suggestionError(err error) error {
	switch {
	case errors.Is(err, ErrAIRateLimited):
		return domain.ErrAIRateLimited
	case errors.Is(err, ErrAIUnavailable), errors.Is(err, ErrAIInvalidResponse):
		return domain.ErrAIUnavailable
	default:
		return err
	}
}
