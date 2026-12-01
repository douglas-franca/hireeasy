package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// EvaluateApplications starts the AI evaluation of every application of a job
// that has not been evaluated yet (pending or failed).
type EvaluateApplications struct {
	access     CompanyAccess
	repository domain.Repository
	runner     *EvaluationRunner
}

func NewEvaluateApplications(
	access CompanyAccess,
	repository domain.Repository,
	runner *EvaluationRunner,
) *EvaluateApplications {
	return &EvaluateApplications{
		access:     access,
		repository: repository,
		runner:     runner,
	}
}

// Execute returns how many applications were queued for evaluation.
func (u *EvaluateApplications) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
) (int, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return 0, err
	}
	if job.Status != domain.StatusPublished {
		return 0, domain.ErrJobNotPublished
	}

	applicationIDs, err := u.repository.ClaimPendingApplications(ctx, job.ID)
	if err != nil {
		return 0, err
	}
	if len(applicationIDs) == 0 {
		return 0, nil
	}

	// Resumes that were already read keep their profile; only new ones are extracted.
	u.runner.Start(job, applicationIDs, false)

	return len(applicationIDs), nil
}
