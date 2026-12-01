package domain

import "github.com/google/uuid"

type EvaluationStatus string

const (
	EvaluationPending    EvaluationStatus = "pending"
	EvaluationEvaluating EvaluationStatus = "evaluating"
	EvaluationEvaluated  EvaluationStatus = "evaluated"
	EvaluationFailed     EvaluationStatus = "failed"
)

// Stable codes stored when an evaluation fails. They are safe to show to clients.
const (
	EvaluationErrorInvalidResponse  = "EVALUATION_INVALID_RESPONSE"
	EvaluationErrorRateLimited      = "EVALUATION_RATE_LIMITED"
	EvaluationErrorProvider         = "EVALUATION_PROVIDER_ERROR"
	EvaluationErrorResumeUnreadable = "EVALUATION_RESUME_UNREADABLE"
	EvaluationErrorInternal         = "EVALUATION_INTERNAL_ERROR"
)

// Evaluation is the current evaluation state of an application.
// OverallScore and MeetsMandatory are nil until the application is evaluated.
type Evaluation struct {
	Status         EvaluationStatus
	ErrorCode      string
	OverallScore   *float64
	MeetsMandatory *bool
	Summary        string
	Strengths      []string
	Gaps           []string
	Model          string
	EvaluatedAt    string
}

// CriterionScore is the assessment of one job criterion for one application.
type CriterionScore struct {
	CriterionID    uuid.UUID
	Name           string
	Classification Classification
	Importance     int
	Rating         Rating
	Evidence       string
	// EntryIDs are the entries of the resume profile that support the rating.
	EntryIDs []string
	// Inferred is true when the rating relies on something the resume does not
	// state but that follows from a technology it names.
	Inferred bool
	// EvidenceMonths is how long the cited jobs cover together; nil when unknown.
	EvidenceMonths *int
	Reasoning      string
}

type NewCriterionScore struct {
	CriterionID    uuid.UUID
	Rating         Rating
	Evidence       string
	EntryIDs       []string
	Inferred       bool
	EvidenceMonths *int
	Reasoning      string
}

// CompletedEvaluation is a finished evaluation that is ready to be saved.
type CompletedEvaluation struct {
	ApplicationID  uuid.UUID
	OverallScore   float64
	MeetsMandatory bool
	Summary        string
	Strengths      []string
	Gaps           []string
	Model          string
	Scores         []NewCriterionScore
}
