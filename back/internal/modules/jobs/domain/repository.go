package domain

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(context.Context, *NewJob) (*Job, error)
	ListByCompany(context.Context, uuid.UUID) ([]Job, error)
	FindByCompany(ctx context.Context, companyID, jobID uuid.UUID) (*Job, error)
	FindPublished(context.Context, uuid.UUID) (*Job, error)
	Publish(context.Context, uuid.UUID) (*Job, error)

	CreateCriterion(context.Context, *NewCriterion) (*Criterion, error)
	ListCriteria(context.Context, uuid.UUID) ([]Criterion, error)
	CountCriteria(context.Context, uuid.UUID) (int64, error)

	CreateApplication(context.Context, *NewApplication) (*Application, error)
	// ListApplications returns applications in ranking order.
	ListApplications(context.Context, uuid.UUID) ([]Application, error)
	FindApplication(ctx context.Context, jobID, applicationID uuid.UUID) (*Application, error)
	FindResume(ctx context.Context, jobID, applicationID uuid.UUID) (*Resume, error)

	// ClaimPendingApplications marks pending and failed applications as
	// evaluating and returns their IDs. Applications already being evaluated
	// or already evaluated are left untouched.
	ClaimPendingApplications(ctx context.Context, jobID uuid.UUID) ([]uuid.UUID, error)
	// ClaimApplication marks one application as evaluating. It returns
	// ErrEvaluationInProgress when it is already being evaluated and
	// ErrApplicationNotFound when it does not exist.
	ClaimApplication(ctx context.Context, jobID, applicationID uuid.UUID) error
	// SaveResumeProfile stores the profile extracted from an application's resume.
	SaveResumeProfile(ctx context.Context, applicationID uuid.UUID, profile *ResumeProfile, model string) error
	// FindResumeProfile returns the stored profile, or nil when the resume has not
	// been extracted yet. It returns ErrApplicationNotFound for an unknown application.
	FindResumeProfile(ctx context.Context, jobID, applicationID uuid.UUID) (*ResumeProfile, error)
	// SaveEvaluation stores the evaluation and its criterion scores atomically.
	SaveEvaluation(context.Context, *CompletedEvaluation) error
	FailEvaluation(ctx context.Context, applicationID uuid.UUID, errorCode string) error
	ListCriterionScores(context.Context, uuid.UUID) ([]CriterionScore, error)
	// ResetStaleEvaluations puts applications left evaluating by a previous
	// process back to pending.
	ResetStaleEvaluations(context.Context) error
}
