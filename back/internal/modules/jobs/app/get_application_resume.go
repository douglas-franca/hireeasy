package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type GetApplicationResume struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewGetApplicationResume(access CompanyAccess, repository domain.Repository) *GetApplicationResume {
	return &GetApplicationResume{
		access:     access,
		repository: repository,
	}
}

func (u *GetApplicationResume) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) (*domain.Resume, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return nil, err
	}

	return u.repository.FindResume(ctx, job.ID, applicationID)
}
