-- +goose Up
CREATE TYPE criterion_rating AS ENUM ('none', 'weak', 'medium', 'strong');

ALTER TABLE job_applications
  ADD COLUMN resume_profile JSONB,
  ADD COLUMN profile_model VARCHAR(100),
  ADD COLUMN profile_extracted_at TIMESTAMPTZ;

-- Earlier evaluations used another scale (0 to 5), so they are discarded and
-- the applications go back to pending, to be evaluated again with one click.
DELETE FROM application_criterion_scores;

UPDATE job_applications SET
  evaluation_status = 'pending',
  evaluation_error = NULL,
  overall_score = NULL,
  meets_mandatory = NULL,
  evaluation_summary = NULL,
  evaluation_strengths = ARRAY[]::TEXT[],
  evaluation_gaps = ARRAY[]::TEXT[],
  evaluation_model = NULL,
  evaluated_at = NULL;

ALTER TABLE application_criterion_scores
  DROP COLUMN score,
  ADD COLUMN rating criterion_rating NOT NULL,
  ADD COLUMN entry_ids TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
  ADD COLUMN inferred BOOLEAN NOT NULL DEFAULT FALSE,
  ADD COLUMN evidence_months INTEGER;

-- +goose Down
DELETE FROM application_criterion_scores;

ALTER TABLE application_criterion_scores
  DROP COLUMN evidence_months,
  DROP COLUMN inferred,
  DROP COLUMN entry_ids,
  DROP COLUMN rating,
  ADD COLUMN score SMALLINT NOT NULL CHECK (score BETWEEN 0 AND 5);

UPDATE job_applications SET
  evaluation_status = 'pending',
  evaluation_error = NULL,
  overall_score = NULL,
  meets_mandatory = NULL,
  evaluation_summary = NULL,
  evaluation_strengths = ARRAY[]::TEXT[],
  evaluation_gaps = ARRAY[]::TEXT[],
  evaluation_model = NULL,
  evaluated_at = NULL;

ALTER TABLE job_applications
  DROP COLUMN profile_extracted_at,
  DROP COLUMN profile_model,
  DROP COLUMN resume_profile;

DROP TYPE IF EXISTS criterion_rating;
