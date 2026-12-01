package domain

import "github.com/google/uuid"

type Seniority string

const (
	SeniorityIntern Seniority = "intern"
	SeniorityJunior Seniority = "junior"
	SeniorityMid    Seniority = "mid"
	SenioritySenior Seniority = "senior"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusPublished Status = "published"
)

type NewJob struct {
	ID               uuid.UUID `json:"id"`
	CompanyID        uuid.UUID `json:"company_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Responsibilities []string  `json:"responsibilities"`
	Seniority        Seniority `json:"seniority"`
}

type Job struct {
	ID               uuid.UUID `json:"id"`
	CompanyID        uuid.UUID `json:"company_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Responsibilities []string  `json:"responsibilities"`
	Seniority        Seniority `json:"seniority"`
	Status           Status    `json:"status"`
	PublishedAt      string    `json:"published_at"`
	CreatedAt        string    `json:"created_at"`
	UpdatedAt        string    `json:"updated_at"`
}
