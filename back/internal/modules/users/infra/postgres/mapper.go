package postgres

import (
	"github.com/douglas-franca/hireeasy/internal/modules/users/domain"
	usersqlc "github.com/douglas-franca/hireeasy/internal/modules/users/infra/postgres/sqlc"
)

func toDomainUser(user *usersqlc.User) *domain.User {
	return &domain.User{
		ID:            user.ID,
		Name:          user.Name,
		Email:         user.Email,
		PasswordHash:  user.PasswordHash,
		EmailVerified: user.EmailVerified,
	}
}
