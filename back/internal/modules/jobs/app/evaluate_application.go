package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// EvaluateApplication starts the AI evaluation of one application. It can also
// be used to evaluate an application again.
type EvaluateApplication struct {
	access     CompanyAccess
	repository domain.Repository
	runner     *EvaluationRunner
}

func NewEvaluateApplication(
	access CompanyAccess,
	repository domain.Repository,
	runner *EvaluationRunner,
) *EvaluateApplication {
	return &EvaluateApplication{
		access:     access,
		repository: repository,
		runner:     runner,
	}
}

func (u *EvaluateApplication) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) error {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return err
	}
	if job.Status != domain.StatusPublished {
		return domain.ErrJobNotPublished
	}

	if _, err := u.repository.FindApplication(ctx, job.ID, applicationID); err != nil {
		return err
	}
	if err := u.repository.ClaimApplication(ctx, job.ID, applicationID); err != nil {
		return err
	}

	// Evaluating one application on purpose reads its resume again, which also
	// fixes a profile that was extracted badly.
	u.runner.Start(job, []uuid.UUID{applicationID}, true)

	return nil
}
