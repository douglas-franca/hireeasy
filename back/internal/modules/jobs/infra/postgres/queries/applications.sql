-- name: CreateApplication :one
INSERT INTO job_applications (
  job_id,
  name,
  email,
  phone,
  resume_filename,
  resume_pdf
) VALUES (
  sqlc.arg(job_id),
  sqlc.arg(name),
  sqlc.arg(email),
  sqlc.arg(phone),
  sqlc.arg(resume_filename),
  sqlc.arg(resume_pdf)
) RETURNING
  id,
  created_at;

-- name: ListApplicationsByJob :many
SELECT * FROM job_application_overviews
WHERE job_id = $1
ORDER BY
  meets_mandatory DESC NULLS LAST,
  overall_score DESC NULLS LAST,
  created_at ASC;

-- name: FindApplicationByJob :one
SELECT * FROM job_application_overviews
WHERE id = sqlc.arg(id) AND job_id = sqlc.arg(job_id);

-- name: FindApplicationResume :one
SELECT resume_filename, resume_pdf
FROM job_applications
WHERE id = sqlc.arg(id) AND job_id = sqlc.arg(job_id);
