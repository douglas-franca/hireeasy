-- name: CreateJob :one
INSERT INTO jobs (
  company_id,
  name,
  description,
  responsibilities,
  seniority
) VALUES (
  sqlc.arg(company_id),
  sqlc.arg(name),
  sqlc.arg(description),
  sqlc.arg(responsibilities),
  sqlc.arg(seniority)
) RETURNING
  id,
  company_id,
  name,
  description,
  responsibilities,
  seniority,
  created_at,
  updated_at,
  status,
  published_at;

-- name: ListJobsByCompany :many
SELECT
  id,
  company_id,
  name,
  description,
  responsibilities,
  seniority,
  created_at,
  updated_at,
  status,
  published_at
FROM jobs
WHERE company_id = $1
ORDER BY created_at DESC;

-- name: FindJobByCompany :one
SELECT
  id,
  company_id,
  name,
  description,
  responsibilities,
  seniority,
  created_at,
  updated_at,
  status,
  published_at
FROM jobs
WHERE id = sqlc.arg(id) AND company_id = sqlc.arg(company_id);

-- name: FindPublishedJob :one
SELECT
  id,
  company_id,
  name,
  description,
  responsibilities,
  seniority,
  created_at,
  updated_at,
  status,
  published_at
FROM jobs
WHERE id = $1 AND status = 'published';

-- name: PublishJob :one
UPDATE jobs
SET status = 'published', published_at = now(), updated_at = now()
WHERE id = $1 AND status = 'draft'
RETURNING
  id,
  company_id,
  name,
  description,
  responsibilities,
  seniority,
  created_at,
  updated_at,
  status,
  published_at;
