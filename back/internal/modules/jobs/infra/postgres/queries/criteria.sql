-- name: CreateCriterion :one
INSERT INTO job_criteria (
  job_id,
  name,
  description,
  classification,
  importance,
  position
) VALUES (
  sqlc.arg(job_id),
  sqlc.arg(name),
  sqlc.arg(description),
  sqlc.arg(classification),
  sqlc.arg(importance),
  (SELECT COALESCE(MAX(position) + 1, 0) FROM job_criteria WHERE job_id = sqlc.arg(job_id))
) RETURNING
  id,
  job_id,
  name,
  description,
  classification,
  importance,
  position,
  created_at,
  updated_at;

-- name: ListCriteriaByJob :many
SELECT
  id,
  job_id,
  name,
  description,
  classification,
  importance,
  position,
  created_at,
  updated_at
FROM job_criteria
WHERE job_id = $1
ORDER BY position;

-- name: CountCriteriaByJob :one
SELECT COUNT(*) FROM job_criteria WHERE job_id = $1;
