-- +goose Up
CREATE TYPE job_status AS ENUM ('draft', 'published');

ALTER TABLE jobs
  ADD COLUMN status job_status NOT NULL DEFAULT 'draft',
  ADD COLUMN published_at TIMESTAMPTZ;

CREATE TABLE job_applications (
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,

  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL,
  phone VARCHAR(30),

  resume_filename VARCHAR(255) NOT NULL,
  resume_pdf BYTEA NOT NULL,

  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT job_applications_job_id_email_key UNIQUE (job_id, email)
);

CREATE INDEX idx_job_applications_job_id ON job_applications(job_id);

-- +goose Down
DROP TABLE IF EXISTS job_applications;
ALTER TABLE jobs DROP COLUMN IF EXISTS published_at, DROP COLUMN IF EXISTS status;
DROP TYPE IF EXISTS job_status;
