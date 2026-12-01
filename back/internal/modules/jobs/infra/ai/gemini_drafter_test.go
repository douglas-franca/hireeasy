package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const validDraft = `{
  "job": {
    "name": "Desenvolvedor Backend Pleno",
    "description": "Vaga para construir APIs.",
    "responsibilities": ["Desenvolver APIs"],
    "seniority": "mid"
  },
  "criteria": [{
    "name": "Go",
    "description": "2+ anos com Go em produção.",
    "classification": "mandatory",
    "importance": 5
  }],
  "assumptions": ["Assumi senioridade pleno."],
  "warnings": [{"type": "vague_criterion", "message": "Proativo não é verificável."}]
}`

func newTestDrafter(server *httptest.Server) *GeminiJobDrafter {
	return NewGeminiJobDrafter(newTestClient(server))
}

func TestGeminiJobDrafterSendsBriefingAndParsesDraft(t *testing.T) {
	var sent map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)

		_, _ = io.WriteString(w, geminiAnswer(validDraft))
	}))
	defer server.Close()

	suggestion, err := newTestDrafter(server).SuggestJob(context.Background(), "dev backend pleno, Go, 3 anos")
	if err != nil {
		t.Fatal(err)
	}

	parts := sent["contents"].([]any)[0].(map[string]any)["parts"].([]any)
	if len(parts) != 1 || !strings.Contains(parts[0].(map[string]any)["text"].(string), "dev backend pleno, Go, 3 anos") {
		t.Fatal("expected the briefing to be sent as the only part")
	}

	config := sent["generationConfig"].(map[string]any)
	if config["responseMimeType"] != "application/json" || config["responseSchema"] == nil {
		t.Fatal("expected structured output to be requested")
	}
	if sent["systemInstruction"] == nil {
		t.Fatal("expected the system instruction to be sent")
	}

	if suggestion.Job.Name != "Desenvolvedor Backend Pleno" || suggestion.Job.Seniority != domain.SeniorityMid {
		t.Fatalf("unexpected job: %+v", suggestion.Job)
	}
	if len(suggestion.Criteria) != 1 || suggestion.Criteria[0].Classification != domain.ClassificationMandatory || suggestion.Criteria[0].Importance != 5 {
		t.Fatalf("unexpected criteria: %+v", suggestion.Criteria)
	}
	if len(suggestion.Assumptions) != 1 {
		t.Fatal("expected the assumption to be kept")
	}
	if len(suggestion.Warnings) != 1 || suggestion.Warnings[0].Type != jobsapp.WarningVagueCriterion {
		t.Fatalf("unexpected warnings: %+v", suggestion.Warnings)
	}
}

func TestGeminiJobDrafterRetriesRateLimit(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		_, _ = io.WriteString(w, geminiAnswer(validDraft))
	}))
	defer server.Close()

	if _, err := newTestDrafter(server).SuggestJob(context.Background(), "briefing"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}

func TestGeminiJobDrafterReportsProviderFailures(t *testing.T) {
	tests := map[string]struct {
		status   int
		expected error
	}{
		"rate limit": {status: http.StatusTooManyRequests, expected: jobsapp.ErrAIRateLimited},
		"bad key":    {status: http.StatusUnauthorized, expected: jobsapp.ErrAIUnavailable},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, "secret-briefing-text")
			}))
			defer server.Close()

			_, err := newTestDrafter(server).SuggestJob(context.Background(), "briefing")
			if !errors.Is(err, test.expected) {
				t.Fatalf("expected %v, got %v", test.expected, err)
			}
			if strings.Contains(err.Error(), "secret-briefing-text") {
				t.Fatal("expected the response body to stay out of the error")
			}
		})
	}
}

func TestGeminiJobDrafterRejectsAnswerThatIsNotJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, geminiAnswer("not json"))
	}))
	defer server.Close()

	_, err := newTestDrafter(server).SuggestJob(context.Background(), "briefing")
	if !errors.Is(err, jobsapp.ErrAIInvalidResponse) {
		t.Fatalf("expected ErrAIInvalidResponse, got %v", err)
	}
}
