package domain

import "github.com/google/uuid"

type NewApplication struct {
	JobID          uuid.UUID
	Name           string
	Email          string
	Phone          string
	ResumeFilename string
	ResumePDF      []byte
}

// Application does not carry the resume content; use Resume for that.
type Application struct {
	ID             uuid.UUID
	JobID          uuid.UUID
	Name           string
	Email          string
	Phone          string
	ResumeFilename string
	CreatedAt      string
	Evaluation     Evaluation
}

type Resume struct {
	Filename string
	Content  []byte
}
