package ai

import (
	"context"
	"encoding/json"
	"fmt"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// evaluationTemperature is low to keep ratings steady between runs.
const evaluationTemperature = 0.2

// GeminiEvaluator rates a resume profile against the criteria of a job with the
// Gemini API. It reads text only: the PDF was already split into a profile.
type GeminiEvaluator struct {
	client *GeminiClient
}

func NewGeminiEvaluator(client *GeminiClient) *GeminiEvaluator {
	return &GeminiEvaluator{
		client: client,
	}
}

// evaluationAnswer is the JSON the model returns, following responseSchema.
type evaluationAnswer struct {
	Criteria []struct {
		CriterionID string   `json:"criterion_id"`
		Evidence    string   `json:"evidence"`
		EntryIDs    []string `json:"entry_ids"`
		Reasoning   string   `json:"reasoning"`
		Inferred    bool     `json:"inferred"`
		Rating      string   `json:"rating"`
	} `json:"criteria"`
	Summary   string   `json:"summary"`
	Strengths []string `json:"strengths"`
	Gaps      []string `json:"gaps"`
}

func (g *GeminiEvaluator) Evaluate(
	ctx context.Context,
	request jobsapp.EvaluationRequest,
) (*jobsapp.EvaluationResult, error) {
	parts := []geminiPart{{Text: buildUserPrompt(request)}}

	text, err := g.client.generate(ctx, systemPrompt, parts, responseSchema(), evaluationTemperature)
	if err != nil {
		return nil, err
	}

	var answer evaluationAnswer
	if err := json.Unmarshal([]byte(text), &answer); err != nil {
		return nil, fmt.Errorf("%w: answer is not valid JSON", jobsapp.ErrAIInvalidResponse)
	}

	result := &jobsapp.EvaluationResult{
		Summary:   answer.Summary,
		Strengths: answer.Strengths,
		Gaps:      answer.Gaps,
		Criteria:  make([]jobsapp.CriterionAssessment, 0, len(answer.Criteria)),
		Model:     g.client.model,
	}

	for _, item := range answer.Criteria {
		criterionID, err := uuid.Parse(item.CriterionID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid criterion id", jobsapp.ErrAIInvalidResponse)
		}

		result.Criteria = append(result.Criteria, jobsapp.CriterionAssessment{
			CriterionID: criterionID,
			Evidence:    item.Evidence,
			EntryIDs:    item.EntryIDs,
			Reasoning:   item.Reasoning,
			Inferred:    item.Inferred,
			Rating:      domain.Rating(item.Rating),
		})
	}

	return result, nil
}
