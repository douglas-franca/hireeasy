package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type PublishJob struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewPublishJob(access CompanyAccess, repository domain.Repository) *PublishJob {
	return &PublishJob{
		access:     access,
		repository: repository,
	}
}

func (u *PublishJob) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
) (*domain.Job, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return nil, err
	}
	if job.Status != domain.StatusDraft {
		return nil, domain.ErrJobNotDraft
	}

	total, err := u.repository.CountCriteria(ctx, job.ID)
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return nil, domain.ErrJobCriteriaRequired
	}

	return u.repository.Publish(ctx, job.ID)
}
