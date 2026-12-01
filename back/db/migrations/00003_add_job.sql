-- +goose Up

CREATE TYPE job_seniority AS ENUM ('intern', 'junior', 'mid', 'senior');

CREATE TABLE jobs (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  company_id UUID NOT NULL REFERENCES companies(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,

  responsibilities TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],

  seniority job_seniority DEFAULT NULL,

  -- Timestamps
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_jobs_company_id ON jobs(company_id);

CREATE TYPE job_criterion_classification AS ENUM (
  'mandatory',
  'desirable'
);

CREATE TABLE job_criteria (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,

  classification job_criterion_classification NOT NULL,

  importance SMALLINT NOT NULL
    CHECK (importance BETWEEN 1 AND 5),

  position INTEGER NOT NULL
      CHECK (position >= 0),

  -- Timestamps
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_job_criteria_job_position
  ON job_criteria(job_id, position);

-- +goose Down
DROP TABLE IF EXISTS job_criteria;
DROP TABLE IF EXISTS jobs;

DROP TYPE IF EXISTS job_criterion_classification;
DROP TYPE IF EXISTS job_seniority;
