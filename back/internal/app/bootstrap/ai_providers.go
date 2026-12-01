package bootstrap

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	jobsai "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/ai"
)

const (
	providerGemini = "gemini"
	providerFake   = "fake"
)

// newAIProviders picks the AI provider from the environment and returns the
// resume evaluator and the job drafter built on it.
//
// AI_PROVIDER selects "gemini" or "fake". When it is empty, Gemini is used if
// GEMINI_API_KEY is set, and the fake providers otherwise, so the app runs
// without any account while developing.
func newAIProviders() (jobsapp.ResumeExtractor, jobsapp.ResumeEvaluator, jobsapp.JobDrafter, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")

	provider := strings.ToLower(strings.TrimSpace(os.Getenv("AI_PROVIDER")))
	if provider == "" && apiKey != "" {
		provider = providerGemini
	}
	if provider == "" {
		provider = providerFake
	}

	switch provider {
	case providerFake:
		log.Print("AI features use the fake providers: no AI model is consulted")

		return jobsai.NewFakeExtractor(), jobsai.NewFakeEvaluator(), jobsai.NewFakeJobDrafter(), nil
	case providerGemini:
		model := os.Getenv("GEMINI_MODEL")
		if apiKey == "" || model == "" {
			return nil, nil, nil, fmt.Errorf("AI_PROVIDER=gemini requires GEMINI_API_KEY and GEMINI_MODEL")
		}

		client := jobsai.NewGeminiClient(apiKey, model)

		return jobsai.NewGeminiExtractor(client), jobsai.NewGeminiEvaluator(client), jobsai.NewGeminiJobDrafter(client), nil
	default:
		return nil, nil, nil, fmt.Errorf("unknown AI_PROVIDER %q: use %q or %q", provider, providerGemini, providerFake)
	}
}

func evaluationConcurrency() int {
	value, err := strconv.Atoi(os.Getenv("EVALUATION_CONCURRENCY"))
	if err != nil || value < 1 {
		return jobsapp.DefaultEvaluationConcurrency
	}

	return value
}
