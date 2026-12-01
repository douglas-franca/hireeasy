package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type JobWithCriteria struct {
	Job      *domain.Job
	Criteria []domain.Criterion
}

type GetJob struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewGetJob(access CompanyAccess, repository domain.Repository) *GetJob {
	return &GetJob{
		access:     access,
		repository: repository,
	}
}

func (u *GetJob) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
) (*JobWithCriteria, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return nil, err
	}

	criteria, err := u.repository.ListCriteria(ctx, job.ID)
	if err != nil {
		return nil, err
	}

	return &JobWithCriteria{
		Job:      job,
		Criteria: criteria,
	}, nil
}
