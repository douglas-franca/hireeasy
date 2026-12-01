package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type GetPublicJob struct {
	repository domain.Repository
}

func NewGetPublicJob(repository domain.Repository) *GetPublicJob {
	return &GetPublicJob{
		repository: repository,
	}
}

func (u *GetPublicJob) Execute(
	ctx context.Context,
	jobID uuid.UUID,
) (*JobWithCriteria, error) {
	job, err := u.repository.FindPublished(ctx, jobID)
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
