package bootstrap

import (
	"context"

	companiesapp "github.com/douglas-franca/hireeasy/internal/modules/companies/app"
	"github.com/google/uuid"
)

// companyAccess lets the jobs module check company membership
// without depending on the companies persistence layer.
type companyAccess struct {
	getCompany *companiesapp.GetCompany
}

func (a companyAccess) EnsureMember(ctx context.Context, userID, companyID uuid.UUID) error {
	_, err := a.getCompany.Execute(ctx, userID, companyID)

	return err
}
