-- +goose Up
CREATE TYPE evaluation_status AS ENUM ('pending', 'evaluating', 'evaluated', 'failed');

ALTER TABLE job_applications
  ADD COLUMN evaluation_status evaluation_status NOT NULL DEFAULT 'pending',
  ADD COLUMN evaluation_error VARCHAR(50),
  ADD COLUMN overall_score DOUBLE PRECISION,
  ADD COLUMN meets_mandatory BOOLEAN,
  ADD COLUMN evaluation_summary TEXT,
  ADD COLUMN evaluation_strengths TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
  ADD COLUMN evaluation_gaps TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
  ADD COLUMN evaluation_model VARCHAR(100),
  ADD COLUMN evaluated_at TIMESTAMPTZ;

CREATE TABLE application_criterion_scores (
  application_id UUID NOT NULL REFERENCES job_applications(id) ON DELETE CASCADE,
  criterion_id UUID NOT NULL REFERENCES job_criteria(id) ON DELETE CASCADE,
  score SMALLINT NOT NULL CHECK (score BETWEEN 0 AND 5),
  evidence TEXT NOT NULL DEFAULT '',
  reasoning TEXT NOT NULL,
  PRIMARY KEY (application_id, criterion_id)
);

CREATE INDEX idx_job_applications_ranking
  ON job_applications (job_id, meets_mandatory DESC NULLS LAST, overall_score DESC NULLS LAST);

-- Applications without the resume content, so listings never load the PDF.
CREATE VIEW job_application_overviews AS
SELECT
  id,
  job_id,
  name,
  email,
  phone,
  resume_filename,
  created_at,
  evaluation_status,
  evaluation_error,
  overall_score,
  meets_mandatory,
  evaluation_summary,
  evaluation_strengths,
  evaluation_gaps,
  evaluation_model,
  evaluated_at
FROM job_applications;

-- +goose Down
DROP VIEW IF EXISTS job_application_overviews;
DROP TABLE IF EXISTS application_criterion_scores;
DROP INDEX IF EXISTS idx_job_applications_ranking;
ALTER TABLE job_applications
  DROP COLUMN IF EXISTS evaluated_at,
  DROP COLUMN IF EXISTS evaluation_model,
  DROP COLUMN IF EXISTS evaluation_gaps,
  DROP COLUMN IF EXISTS evaluation_strengths,
  DROP COLUMN IF EXISTS evaluation_summary,
  DROP COLUMN IF EXISTS meets_mandatory,
  DROP COLUMN IF EXISTS overall_score,
  DROP COLUMN IF EXISTS evaluation_error,
  DROP COLUMN IF EXISTS evaluation_status;
DROP TYPE IF EXISTS evaluation_status;
