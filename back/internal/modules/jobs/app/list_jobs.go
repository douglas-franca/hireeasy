package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type ListJobs struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewListJobs(access CompanyAccess, repository domain.Repository) *ListJobs {
	return &ListJobs{
		access:     access,
		repository: repository,
	}
}

func (u *ListJobs) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
) ([]domain.Job, error) {
	if err := u.access.EnsureMember(ctx, userID, companyID); err != nil {
		return nil, err
	}

	return u.repository.ListByCompany(ctx, companyID)
}
