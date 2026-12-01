package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type ListApplications struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewListApplications(access CompanyAccess, repository domain.Repository) *ListApplications {
	return &ListApplications{
		access:     access,
		repository: repository,
	}
}

func (u *ListApplications) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
) ([]domain.Application, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return nil, err
	}

	return u.repository.ListApplications(ctx, job.ID)
}
