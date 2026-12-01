-- name: ClaimPendingApplications :many
UPDATE job_applications
SET evaluation_status = 'evaluating', evaluation_error = NULL
WHERE job_id = $1 AND evaluation_status IN ('pending', 'failed')
RETURNING id;

-- name: ClaimApplication :one
UPDATE job_applications
SET evaluation_status = 'evaluating', evaluation_error = NULL
WHERE id = sqlc.arg(id) AND job_id = sqlc.arg(job_id) AND evaluation_status <> 'evaluating'
RETURNING id;

-- name: SaveEvaluation :exec
UPDATE job_applications
SET
  evaluation_status = 'evaluated',
  evaluation_error = NULL,
  overall_score = sqlc.arg(overall_score),
  meets_mandatory = sqlc.arg(meets_mandatory),
  evaluation_summary = sqlc.arg(summary),
  evaluation_strengths = sqlc.arg(strengths),
  evaluation_gaps = sqlc.arg(gaps),
  evaluation_model = sqlc.arg(model),
  evaluated_at = now()
WHERE id = sqlc.arg(application_id);

-- name: SaveResumeProfile :exec
UPDATE job_applications
SET
  resume_profile = sqlc.arg(profile),
  profile_model = sqlc.arg(model),
  profile_extracted_at = now()
WHERE id = sqlc.arg(application_id);

-- name: FindResumeProfile :one
SELECT resume_profile
FROM job_applications
WHERE id = sqlc.arg(id) AND job_id = sqlc.arg(job_id);

-- name: UpsertCriterionScore :exec
INSERT INTO application_criterion_scores (
  application_id,
  criterion_id,
  rating,
  evidence,
  entry_ids,
  inferred,
  evidence_months,
  reasoning
) VALUES (
  sqlc.arg(application_id),
  sqlc.arg(criterion_id),
  sqlc.arg(rating),
  sqlc.arg(evidence),
  sqlc.arg(entry_ids),
  sqlc.arg(inferred),
  sqlc.arg(evidence_months),
  sqlc.arg(reasoning)
)
ON CONFLICT (application_id, criterion_id) DO UPDATE SET
  rating = EXCLUDED.rating,
  evidence = EXCLUDED.evidence,
  entry_ids = EXCLUDED.entry_ids,
  inferred = EXCLUDED.inferred,
  evidence_months = EXCLUDED.evidence_months,
  reasoning = EXCLUDED.reasoning;

-- name: FailEvaluation :exec
UPDATE job_applications
SET evaluation_status = 'failed', evaluation_error = sqlc.arg(error_code)
WHERE id = sqlc.arg(application_id);

-- name: ListCriterionScores :many
SELECT
  scores.criterion_id,
  criteria.name,
  criteria.classification,
  criteria.importance,
  scores.rating,
  scores.evidence,
  scores.entry_ids,
  scores.inferred,
  scores.evidence_months,
  scores.reasoning
FROM application_criterion_scores AS scores
JOIN job_criteria AS criteria ON criteria.id = scores.criterion_id
WHERE scores.application_id = $1
ORDER BY criteria.position;

-- name: ResetStaleEvaluations :exec
UPDATE job_applications
SET evaluation_status = 'pending'
WHERE evaluation_status = 'evaluating';
