package http

import (
	"time"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type jobResponse struct {
	ID               uuid.UUID `json:"id"`
	CompanyID        uuid.UUID `json:"company_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	Responsibilities []string  `json:"responsibilities"`
	Seniority        string    `json:"seniority"`
	Status           string    `json:"status"`
	PublishedAt      *string   `json:"published_at"`
	CreatedAt        string    `json:"created_at"`
	UpdatedAt        string    `json:"updated_at"`
}

type criterionResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Classification string    `json:"classification"`
	Importance     int       `json:"importance"`
	Position       int       `json:"position"`
}

type jobDetailResponse struct {
	jobResponse
	Criteria []criterionResponse `json:"criteria"`
}

type applicationResponse struct {
	ID             uuid.UUID          `json:"id"`
	JobID          uuid.UUID          `json:"job_id"`
	Name           string             `json:"name"`
	Email          string             `json:"email"`
	Phone          string             `json:"phone"`
	ResumeFilename string             `json:"resume_filename"`
	CreatedAt      string             `json:"created_at"`
	Evaluation     evaluationResponse `json:"evaluation"`
}

type evaluationResponse struct {
	Status         string   `json:"status"`
	ErrorCode      *string  `json:"error_code"`
	OverallScore   *float64 `json:"overall_score"`
	MeetsMandatory *bool    `json:"meets_mandatory"`
	Summary        string   `json:"summary"`
	Strengths      []string `json:"strengths"`
	Gaps           []string `json:"gaps"`
	Model          string   `json:"model"`
	EvaluatedAt    *string  `json:"evaluated_at"`
}

type criterionScoreResponse struct {
	CriterionID    uuid.UUID `json:"criterion_id"`
	Name           string    `json:"name"`
	Classification string    `json:"classification"`
	Importance     int       `json:"importance"`
	// Score is the rating as a level from 0 (none) to 3 (strong).
	Score  int    `json:"score"`
	Rating string `json:"rating"`
	// Inferred is true when the rating relies on something the resume does not
	// state but that follows from a technology it names.
	Inferred bool   `json:"inferred"`
	Evidence string `json:"evidence"`
	// EntryIDs are the entries of the resume profile the evidence comes from.
	EntryIDs []string `json:"entry_ids"`
	// EvidenceMonths is how long the cited jobs cover together; null when unknown.
	EvidenceMonths *int   `json:"evidence_months"`
	Reasoning      string `json:"reasoning"`
}

// profileEntryResponse is one entry of the resume as it was read. It holds no
// personal data that identifies the candidate.
type profileEntryResponse struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Organization string   `json:"organization"`
	Start        string   `json:"start"`
	End          string   `json:"end"`
	Current      bool     `json:"current"`
	Months       int      `json:"months"`
	Bullets      []string `json:"bullets"`
	Technologies []string `json:"technologies"`
}

type resumeProfileResponse struct {
	Entries []profileEntryResponse `json:"entries"`
}

type applicationDetailResponse struct {
	applicationResponse
	Criteria []criterionScoreResponse `json:"criteria"`
	// Profile is null until the application has been evaluated.
	Profile *resumeProfileResponse `json:"profile"`
}

type evaluateResponse struct {
	Queued int `json:"queued"`
}

// The suggestion uses the field names of createJobRequest and addCriterionRequest.
type jobSuggestionResponse struct {
	Job         suggestedJobResponse         `json:"job"`
	Criteria    []suggestedCriterionResponse `json:"criteria"`
	Assumptions []string                     `json:"assumptions"`
	Warnings    []warningResponse            `json:"warnings"`
}

type suggestedJobResponse struct {
	Name             string   `json:"name"`
	Description      string   `json:"description"`
	Responsibilities []string `json:"responsibilities"`
	Seniority        string   `json:"seniority"`
}

type suggestedCriterionResponse struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Classification string `json:"classification"`
	Importance     int    `json:"importance"`
}

type warningResponse struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func jobSuggestionResponseFrom(suggestion *jobsapp.JobSuggestion) jobSuggestionResponse {
	criteria := make([]suggestedCriterionResponse, 0, len(suggestion.Criteria))
	for _, criterion := range suggestion.Criteria {
		criteria = append(criteria, suggestedCriterionResponse{
			Name:           criterion.Name,
			Description:    criterion.Description,
			Classification: string(criterion.Classification),
			Importance:     criterion.Importance,
		})
	}

	warnings := make([]warningResponse, 0, len(suggestion.Warnings))
	for _, warning := range suggestion.Warnings {
		warnings = append(warnings, warningResponse{
			Type:    string(warning.Type),
			Message: warning.Message,
		})
	}

	return jobSuggestionResponse{
		Job: suggestedJobResponse{
			Name:             suggestion.Job.Name,
			Description:      suggestion.Job.Description,
			Responsibilities: stringsOrEmpty(suggestion.Job.Responsibilities),
			Seniority:        string(suggestion.Job.Seniority),
		},
		Criteria:    criteria,
		Assumptions: stringsOrEmpty(suggestion.Assumptions),
		Warnings:    warnings,
	}
}

func jobResponseFrom(job *domain.Job) jobResponse {
	var publishedAt *string
	if job.PublishedAt != "" {
		publishedAt = &job.PublishedAt
	}

	return jobResponse{
		ID:               job.ID,
		CompanyID:        job.CompanyID,
		Name:             job.Name,
		Description:      job.Description,
		Responsibilities: job.Responsibilities,
		Seniority:        string(job.Seniority),
		Status:           string(job.Status),
		PublishedAt:      publishedAt,
		CreatedAt:        job.CreatedAt,
		UpdatedAt:        job.UpdatedAt,
	}
}

func jobResponsesFrom(jobs []domain.Job) []jobResponse {
	responses := make([]jobResponse, 0, len(jobs))
	for i := range jobs {
		responses = append(responses, jobResponseFrom(&jobs[i]))
	}

	return responses
}

func criterionResponseFrom(criterion domain.Criterion) criterionResponse {
	return criterionResponse{
		ID:             criterion.ID,
		Name:           criterion.Name,
		Description:    criterion.Description,
		Classification: string(criterion.Classification),
		Importance:     criterion.Importance,
		Position:       criterion.Position,
	}
}

func jobDetailResponseFrom(result *jobsapp.JobWithCriteria) jobDetailResponse {
	criteria := make([]criterionResponse, 0, len(result.Criteria))
	for _, criterion := range result.Criteria {
		criteria = append(criteria, criterionResponseFrom(criterion))
	}

	return jobDetailResponse{
		jobResponse: jobResponseFrom(result.Job),
		Criteria:    criteria,
	}
}

func applicationResponseFrom(application domain.Application) applicationResponse {
	return applicationResponse{
		ID:             application.ID,
		JobID:          application.JobID,
		Name:           application.Name,
		Email:          application.Email,
		Phone:          application.Phone,
		ResumeFilename: application.ResumeFilename,
		CreatedAt:      application.CreatedAt,
		Evaluation:     evaluationResponseFrom(application.Evaluation),
	}
}

func evaluationResponseFrom(evaluation domain.Evaluation) evaluationResponse {
	return evaluationResponse{
		Status:         string(evaluation.Status),
		ErrorCode:      textPointer(evaluation.ErrorCode),
		OverallScore:   evaluation.OverallScore,
		MeetsMandatory: evaluation.MeetsMandatory,
		Summary:        evaluation.Summary,
		Strengths:      stringsOrEmpty(evaluation.Strengths),
		Gaps:           stringsOrEmpty(evaluation.Gaps),
		Model:          evaluation.Model,
		EvaluatedAt:    textPointer(evaluation.EvaluatedAt),
	}
}

func applicationDetailResponseFrom(detail *jobsapp.ApplicationDetail) applicationDetailResponse {
	criteria := make([]criterionScoreResponse, 0, len(detail.Scores))
	for _, score := range detail.Scores {
		criteria = append(criteria, criterionScoreResponse{
			CriterionID:    score.CriterionID,
			Name:           score.Name,
			Classification: string(score.Classification),
			Importance:     score.Importance,
			Score:          score.Rating.Level(),
			Rating:         string(score.Rating),
			Inferred:       score.Inferred,
			Evidence:       score.Evidence,
			EntryIDs:       stringsOrEmpty(score.EntryIDs),
			EvidenceMonths: score.EvidenceMonths,
			Reasoning:      score.Reasoning,
		})
	}

	return applicationDetailResponse{
		applicationResponse: applicationResponseFrom(*detail.Application),
		Criteria:            criteria,
		Profile:             resumeProfileResponseFrom(detail.Profile, time.Now()),
	}
}

func resumeProfileResponseFrom(profile *domain.ResumeProfile, today time.Time) *resumeProfileResponse {
	if profile == nil {
		return nil
	}

	entries := make([]profileEntryResponse, 0, len(profile.Entries))
	for _, entry := range profile.Entries {
		entries = append(entries, profileEntryResponse{
			ID:           entry.ID,
			Kind:         string(entry.Kind),
			Title:        entry.Title,
			Organization: entry.Organization,
			Start:        entry.Start,
			End:          entry.End,
			Current:      entry.Current,
			Months:       entry.Months(today),
			Bullets:      stringsOrEmpty(entry.Bullets),
			Technologies: stringsOrEmpty(entry.Technologies),
		})
	}

	return &resumeProfileResponse{
		Entries: entries,
	}
}

func textPointer(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

func stringsOrEmpty(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func applicationResponsesFrom(applications []domain.Application) []applicationResponse {
	responses := make([]applicationResponse, 0, len(applications))
	for _, application := range applications {
		responses = append(responses, applicationResponseFrom(application))
	}

	return responses
}
