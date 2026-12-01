package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

// JobDrafter turns a recruiter's free text into a draft of a job and its
// criteria. Its answer comes from an AI model, so it is validated and
// normalized before being shown.
type JobDrafter interface {
	SuggestJob(ctx context.Context, briefing string) (*JobSuggestion, error)
}

type JobSuggestion struct {
	Job         SuggestedJob
	Criteria    []SuggestedCriterion
	Assumptions []string
	Warnings    []SuggestionWarning
}

type SuggestedJob struct {
	Name             string
	Description      string
	Responsibilities []string
	Seniority        domain.Seniority
}

type SuggestedCriterion struct {
	Name           string
	Description    string
	Classification domain.Classification
	Importance     int
}

type WarningType string

const (
	WarningVagueCriterion    WarningType = "vague_criterion"
	WarningDiscriminatory    WarningType = "discriminatory"
	WarningTooManyMandatory  WarningType = "too_many_mandatory"
	WarningUniformImportance WarningType = "uniform_importance"
	WarningFewCriteria       WarningType = "few_criteria"
	WarningOther             WarningType = "other"
)

type SuggestionWarning struct {
	Type    WarningType
	Message string
}
