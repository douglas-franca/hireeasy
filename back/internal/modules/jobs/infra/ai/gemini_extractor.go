package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

// extractionTemperature is low: extraction copies facts and should not vary.
const extractionTemperature = 0.1

// GeminiExtractor reads a resume PDF with the Gemini API and splits it into entries.
type GeminiExtractor struct {
	client *GeminiClient
}

func NewGeminiExtractor(client *GeminiClient) *GeminiExtractor {
	return &GeminiExtractor{
		client: client,
	}
}

// extractionAnswer is the JSON the model returns, following extractResponseSchema.
type extractionAnswer struct {
	Entries []struct {
		Kind         string   `json:"kind"`
		Title        string   `json:"title"`
		Organization string   `json:"organization"`
		Start        string   `json:"start"`
		End          string   `json:"end"`
		Current      bool     `json:"current"`
		Bullets      []string `json:"bullets"`
		Technologies []string `json:"technologies"`
	} `json:"entries"`
}

func (g *GeminiExtractor) Extract(ctx context.Context, pdf []byte) (*jobsapp.ExtractionResult, error) {
	resume := &geminiInlineData{
		MimeType: "application/pdf",
		Data:     base64.StdEncoding.EncodeToString(pdf),
	}
	parts := []geminiPart{
		{InlineData: resume},
		{Text: extractUserPrompt},
	}

	text, err := g.client.generate(ctx, extractSystemPrompt, parts, extractResponseSchema(), extractionTemperature)
	if err != nil {
		return nil, err
	}

	var answer extractionAnswer
	if err := json.Unmarshal([]byte(text), &answer); err != nil {
		return nil, fmt.Errorf("%w: answer is not valid JSON", jobsapp.ErrAIInvalidResponse)
	}

	result := &jobsapp.ExtractionResult{
		Entries: make([]domain.ProfileEntry, 0, len(answer.Entries)),
		Model:   g.client.model,
	}

	for _, item := range answer.Entries {
		result.Entries = append(result.Entries, domain.ProfileEntry{
			Kind:         domain.EntryKind(item.Kind),
			Title:        item.Title,
			Organization: item.Organization,
			Start:        item.Start,
			End:          item.End,
			Current:      item.Current,
			Bullets:      item.Bullets,
			Technologies: item.Technologies,
		})
	}

	return result, nil
}
