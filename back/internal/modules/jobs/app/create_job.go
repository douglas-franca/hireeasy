package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type CreateJobInput struct {
	UserID           uuid.UUID
	CompanyID        uuid.UUID
	Name             string
	Description      string
	Responsibilities []string
	Seniority        domain.Seniority
}

type CreateJob struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewCreateJob(access CompanyAccess, repository domain.Repository) *CreateJob {
	return &CreateJob{
		access:     access,
		repository: repository,
	}
}

func (u *CreateJob) Execute(
	ctx context.Context,
	input CreateJobInput,
) (*domain.Job, error) {
	if err := u.access.EnsureMember(ctx, input.UserID, input.CompanyID); err != nil {
		return nil, err
	}

	job := &domain.NewJob{
		CompanyID:        input.CompanyID,
		Name:             input.Name,
		Description:      input.Description,
		Responsibilities: input.Responsibilities,
		Seniority:        input.Seniority,
	}

	return u.repository.Create(ctx, job)
}
