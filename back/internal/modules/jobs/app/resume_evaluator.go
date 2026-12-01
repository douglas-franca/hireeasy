package app

import (
	"context"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// ResumeEvaluator rates a resume profile against the criteria of a job.
type ResumeEvaluator interface {
	Evaluate(context.Context, EvaluationRequest) (*EvaluationResult, error)
}

// EvaluationRequest carries the profile and not the PDF, and never the name of
// the candidate, so the evaluation cannot depend on who the person is.
type EvaluationRequest struct {
	Job      domain.Job
	Criteria []domain.Criterion
	Profile  domain.ResumeProfile
	// Today is the date the durations are measured against.
	Today time.Time
}

// EvaluationResult is the raw answer of an evaluator. It is validated and
// normalized before being stored, because it comes from an AI model.
type EvaluationResult struct {
	Summary   string
	Strengths []string
	Gaps      []string
	Criteria  []CriterionAssessment
	Model     string
}

type CriterionAssessment struct {
	CriterionID uuid.UUID
	Evidence    string
	// EntryIDs are the profile entries the evidence comes from.
	EntryIDs  []string
	Reasoning string
	// Inferred is true when the rating relies on something the resume does not
	// state but that follows from a technology it names.
	Inferred bool
	Rating   domain.Rating
}
