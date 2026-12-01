package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

func isApplicationAlreadyExists(err error) bool {
	var postgresError *pgconn.PgError

	return errors.As(err, &postgresError) &&
		postgresError.Code == "23505" &&
		postgresError.ConstraintName == "job_applications_job_id_email_key"
}
