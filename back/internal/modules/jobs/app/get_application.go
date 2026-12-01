package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type ApplicationDetail struct {
	Application *domain.Application
	Scores      []domain.CriterionScore
	// Profile is the resume as it was read, so the entries cited by the scores
	// can be checked. It is nil until the application has been evaluated.
	Profile *domain.ResumeProfile
}

type GetApplication struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewGetApplication(access CompanyAccess, repository domain.Repository) *GetApplication {
	return &GetApplication{
		access:     access,
		repository: repository,
	}
}

func (u *GetApplication) Execute(
	ctx context.Context,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
	applicationID uuid.UUID,
) (*ApplicationDetail, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, userID, companyID, jobID)
	if err != nil {
		return nil, err
	}

	application, err := u.repository.FindApplication(ctx, job.ID, applicationID)
	if err != nil {
		return nil, err
	}

	scores, err := u.repository.ListCriterionScores(ctx, application.ID)
	if err != nil {
		return nil, err
	}

	profile, err := u.repository.FindResumeProfile(ctx, job.ID, application.ID)
	if err != nil {
		return nil, err
	}

	return &ApplicationDetail{
		Application: application,
		Scores:      scores,
		Profile:     profile,
	}, nil
}
