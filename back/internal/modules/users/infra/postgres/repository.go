package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/users/domain"
	usersqlc "github.com/douglas-franca/hireeasy/internal/modules/users/infra/postgres/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Repository struct {
	queries *usersqlc.Queries
}

func NewRepository(db usersqlc.DBTX) *Repository {
	return &Repository{
		queries: usersqlc.New(db),
	}
}

func (r *Repository) Create(
	ctx context.Context,
	user *domain.User,
) (*domain.User, error) {
	params := usersqlc.CreateUserParams{
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
	}

	row, err := r.queries.CreateUser(ctx, params)
	if isEmailAlreadyExists(err) {
		return nil, domain.ErrEmailAlreadyExists
	}
	if err != nil {
		return nil, err
	}

	return &domain.User{
		ID:            row.ID,
		Name:          row.Name,
		Email:         row.Email,
		EmailVerified: row.EmailVerified,
	}, nil
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (*domain.User, error) {
	user, err := r.queries.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	return toDomainUser(&user), nil
}

func (r *Repository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (*domain.User, error) {
	user, err := r.queries.FindUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return toDomainUser(&user), nil
}

func (r *Repository) UpdateName(
	ctx context.Context,
	id uuid.UUID,
	name string,
) error {
	params := usersqlc.UpdateUserNameParams{
		ID:   id,
		Name: name,
	}

	_, err := r.queries.UpdateUserName(ctx, params)

	return err
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.queries.DeleteUser(ctx, id)

	return err
}

func (r *Repository) HasOwnedCompanies(
	ctx context.Context,
	id uuid.UUID,
) (bool, error) {
	return r.queries.HasOwnedCompanies(ctx, id)
}

func (r *Repository) SetVerificationToken(
	ctx context.Context,
	id uuid.UUID,
	hash string,
	expiresAt time.Time,
) error {
	params := usersqlc.SetEmailVerificationTokenParams{
		ID: id,
		EmailVerificationTokenHash: pgtype.Text{
			String: hash,
			Valid:  true,
		},
		EmailVerificationExpiresAt: pgtype.Timestamptz{
			Time:  expiresAt,
			Valid: true,
		},
	}

	_, err := r.queries.SetEmailVerificationToken(ctx, params)

	return err
}

func (r *Repository) VerifyEmail(
	ctx context.Context,
	tokenHash string,
) (*domain.User, error) {
	token := pgtype.Text{
		String: tokenHash,
		Valid:  true,
	}

	user, err := r.queries.VerifyEmail(ctx, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrVerificationTokenInvalid
	}
	if err != nil {
		return nil, err
	}

	return toDomainUser(&user), nil
}
