package app

import (
	"context"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// CompanyAccess confirms that a user belongs to a company.
type CompanyAccess interface {
	EnsureMember(ctx context.Context, userID, companyID uuid.UUID) error
}

// findCompanyJob checks company membership and loads one of its jobs.
func findCompanyJob(
	ctx context.Context,
	access CompanyAccess,
	repository domain.Repository,
	userID uuid.UUID,
	companyID uuid.UUID,
	jobID uuid.UUID,
) (*domain.Job, error) {
	if err := access.EnsureMember(ctx, userID, companyID); err != nil {
		return nil, err
	}

	return repository.FindByCompany(ctx, companyID, jobID)
}
