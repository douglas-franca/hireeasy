package domain

import "github.com/google/uuid"

type Classification string

const (
	ClassificationMandatory Classification = "mandatory"
	ClassificationDesirable Classification = "desirable"
)

type NewCriterion struct {
	JobID          uuid.UUID
	Name           string
	Description    string
	Classification Classification
	Importance     int
}

type Criterion struct {
	ID             uuid.UUID
	JobID          uuid.UUID
	Name           string
	Description    string
	Classification Classification
	Importance     int
	Position       int
	CreatedAt      string
}
