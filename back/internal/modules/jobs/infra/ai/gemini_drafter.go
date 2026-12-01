package ai

import (
	"context"
	"encoding/json"
	"fmt"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

// draftTemperature is moderate: the draft is wording and structure, which can
// vary a little, but it should not wander away from the briefing.
const draftTemperature = 0.4

// GeminiJobDrafter drafts jobs and criteria with the Gemini API.
type GeminiJobDrafter struct {
	client *GeminiClient
}

func NewGeminiJobDrafter(client *GeminiClient) *GeminiJobDrafter {
	return &GeminiJobDrafter{
		client: client,
	}
}

// draftAnswer is the JSON the model returns, following draftResponseSchema.
type draftAnswer struct {
	Job struct {
		Name             string   `json:"name"`
		Description      string   `json:"description"`
		Responsibilities []string `json:"responsibilities"`
		Seniority        string   `json:"seniority"`
	} `json:"job"`
	Criteria []struct {
		Name           string `json:"name"`
		Description    string `json:"description"`
		Classification string `json:"classification"`
		Importance     int    `json:"importance"`
	} `json:"criteria"`
	Assumptions []string `json:"assumptions"`
	Warnings    []struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"warnings"`
}

func (g *GeminiJobDrafter) SuggestJob(ctx context.Context, briefing string) (*jobsapp.JobSuggestion, error) {
	parts := []geminiPart{{Text: buildDraftPrompt(briefing)}}

	text, err := g.client.generate(ctx, draftSystemPrompt, parts, draftResponseSchema(), draftTemperature)
	if err != nil {
		return nil, err
	}

	var answer draftAnswer
	if err := json.Unmarshal([]byte(text), &answer); err != nil {
		return nil, fmt.Errorf("%w: answer is not valid JSON", jobsapp.ErrAIInvalidResponse)
	}

	suggestion := &jobsapp.JobSuggestion{
		Job: jobsapp.SuggestedJob{
			Name:             answer.Job.Name,
			Description:      answer.Job.Description,
			Responsibilities: answer.Job.Responsibilities,
			Seniority:        domain.Seniority(answer.Job.Seniority),
		},
		Criteria:    make([]jobsapp.SuggestedCriterion, 0, len(answer.Criteria)),
		Assumptions: answer.Assumptions,
		Warnings:    make([]jobsapp.SuggestionWarning, 0, len(answer.Warnings)),
	}

	for _, criterion := range answer.Criteria {
		suggestion.Criteria = append(suggestion.Criteria, jobsapp.SuggestedCriterion{
			Name:           criterion.Name,
			Description:    criterion.Description,
			Classification: domain.Classification(criterion.Classification),
			Importance:     criterion.Importance,
		})
	}

	for _, warning := range answer.Warnings {
		suggestion.Warnings = append(suggestion.Warnings, jobsapp.SuggestionWarning{
			Type:    jobsapp.WarningType(warning.Type),
			Message: warning.Message,
		})
	}

	return suggestion, nil
}
