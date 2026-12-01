package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type AddJobCriterionInput struct {
	UserID         uuid.UUID
	CompanyID      uuid.UUID
	JobID          uuid.UUID
	Name           string
	Description    string
	Classification domain.Classification
	Importance     int
}

type AddJobCriterion struct {
	access     CompanyAccess
	repository domain.Repository
}

func NewAddJobCriterion(access CompanyAccess, repository domain.Repository) *AddJobCriterion {
	return &AddJobCriterion{
		access:     access,
		repository: repository,
	}
}

func (u *AddJobCriterion) Execute(
	ctx context.Context,
	input AddJobCriterionInput,
) (*domain.Criterion, error) {
	job, err := findCompanyJob(ctx, u.access, u.repository, input.UserID, input.CompanyID, input.JobID)
	if err != nil {
		return nil, err
	}
	if job.Status != domain.StatusDraft {
		return nil, domain.ErrJobNotDraft
	}

	criterion := &domain.NewCriterion{
		JobID:          job.ID,
		Name:           input.Name,
		Description:    input.Description,
		Classification: input.Classification,
		Importance:     input.Importance,
	}

	return u.repository.CreateCriterion(ctx, criterion)
}
