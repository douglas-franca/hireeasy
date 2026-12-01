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
	"time"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

var testToday = time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

func testRequest() jobsapp.EvaluationRequest {
	return jobsapp.EvaluationRequest{
		Job: domain.Job{
			Name:        "Backend Developer",
			Description: "Build APIs.",
			Seniority:   domain.SeniorityMid,
		},
		Criteria: []domain.Criterion{{
			ID:             uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			Name:           "Go experience",
			Description:    "2+ years with Go.",
			Classification: domain.ClassificationMandatory,
			Importance:     5,
		}},
		Profile: domain.ResumeProfile{Entries: []domain.ProfileEntry{{
			ID:           "E1",
			Kind:         domain.EntryExperience,
			Title:        "Software Engineer",
			Organization: "Acme",
			Start:        "2024-01",
			Current:      true,
			Bullets:      []string{"Built APIs in Go"},
			Technologies: []string{"Go", "PostgreSQL"},
		}}},
		Today: testToday,
	}
}

// geminiAnswer wraps the model's JSON answer the way the API returns it.
func geminiAnswer(answer string) string {
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"finishReason": "STOP",
			"content": map[string]any{
				"parts": []map[string]any{{"text": answer}},
			},
		}},
	})

	return string(body)
}

const validAnswer = `{
  "criteria": [{
    "criterion_id": "11111111-1111-1111-1111-111111111111",
    "evidence": "3 anos com Go",
    "entry_ids": ["E1"],
    "reasoning": "Tem experiência comprovada.",
    "inferred": false,
    "rating": "strong"
  }],
  "summary": "Boa aderência.",
  "strengths": ["Go"],
  "gaps": ["Sem Kubernetes"]
}`

func newTestClient(server *httptest.Server) *GeminiClient {
	client := NewGeminiClient("test-key", "test-model")
	client.baseURL = server.URL
	client.backoff = 0

	return client
}

func newTestEvaluator(server *httptest.Server) *GeminiEvaluator {
	return NewGeminiEvaluator(newTestClient(server))
}

func TestGeminiEvaluatorSendsTheProfileAndSchemaAndParsesAnswer(t *testing.T) {
	var path, apiKey string
	var sent map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		apiKey = r.Header.Get("x-goog-api-key")

		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)

		_, _ = io.WriteString(w, geminiAnswer(validAnswer))
	}))
	defer server.Close()

	result, err := newTestEvaluator(server).Evaluate(context.Background(), testRequest())
	if err != nil {
		t.Fatal(err)
	}

	if path != "/models/test-model:generateContent" || apiKey != "test-key" {
		t.Fatalf("unexpected path or key: %s / %s", path, apiKey)
	}

	parts := sent["contents"].([]any)[0].(map[string]any)["parts"].([]any)
	if len(parts) != 1 {
		t.Fatalf("expected a single text part, got %d parts", len(parts))
	}
	part := parts[0].(map[string]any)
	if part["inline_data"] != nil {
		t.Fatal("expected no PDF to be sent: the evaluator reads the profile")
	}

	prompt := part["text"].(string)
	for _, fragment := range []string{"TODAY: 2026-12-01", "[E1] experience | Software Engineer @ Acme", "Built APIs in Go", "Go, PostgreSQL"} {
		if !strings.Contains(prompt, fragment) {
			t.Errorf("expected the prompt to contain %q", fragment)
		}
	}

	config := sent["generationConfig"].(map[string]any)
	if config["responseMimeType"] != "application/json" || config["responseSchema"] == nil {
		t.Fatal("expected structured output to be requested")
	}
	if config["temperature"].(float64) > 0.3 {
		t.Fatal("expected a low temperature")
	}
	if sent["systemInstruction"] == nil {
		t.Fatal("expected the system instruction to be sent")
	}

	if result.Model != "test-model" || result.Summary != "Boa aderência." {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(result.Criteria) != 1 {
		t.Fatalf("unexpected assessments: %+v", result.Criteria)
	}
	assessment := result.Criteria[0]
	if assessment.Rating != domain.RatingStrong || assessment.Evidence != "3 anos com Go" || assessment.Inferred {
		t.Fatalf("unexpected assessment: %+v", assessment)
	}
	if len(assessment.EntryIDs) != 1 || assessment.EntryIDs[0] != "E1" {
		t.Fatalf("expected the cited entry, got %v", assessment.EntryIDs)
	}
	if len(result.Strengths) != 1 || len(result.Gaps) != 1 {
		t.Fatal("expected strengths and gaps")
	}
}

func TestGeminiEvaluatorRetriesRateLimit(t *testing.T) {
	var calls atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		_, _ = io.WriteString(w, geminiAnswer(validAnswer))
	}))
	defer server.Close()

	if _, err := newTestEvaluator(server).Evaluate(context.Background(), testRequest()); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 calls, got %d", calls.Load())
	}
}

func TestGeminiEvaluatorGivesUpAfterRepeatedFailures(t *testing.T) {
	tests := map[string]struct {
		status   int
		expected error
		calls    int32
	}{
		"rate limit":   {status: http.StatusTooManyRequests, expected: jobsapp.ErrAIRateLimited, calls: geminiMaxAttempts},
		"server error": {status: http.StatusServiceUnavailable, expected: jobsapp.ErrAIUnavailable, calls: geminiMaxAttempts},
		"bad key":      {status: http.StatusUnauthorized, expected: jobsapp.ErrAIUnavailable, calls: 1},
		"bad request":  {status: http.StatusBadRequest, expected: jobsapp.ErrAIUnavailable, calls: 1},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, "secret-resume-text")
			}))
			defer server.Close()

			_, err := newTestEvaluator(server).Evaluate(context.Background(), testRequest())
			if !errors.Is(err, test.expected) {
				t.Fatalf("expected %v, got %v", test.expected, err)
			}
			if calls.Load() != test.calls {
				t.Fatalf("expected %d calls, got %d", test.calls, calls.Load())
			}
			if strings.Contains(err.Error(), "secret-resume-text") {
				t.Fatal("expected the response body to stay out of the error")
			}
		})
	}
}

func TestGeminiEvaluatorStopsRetryingWhenContextEnds(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newTestEvaluator(server).Evaluate(ctx, testRequest())
	if err == nil {
		t.Fatal("expected an error for a cancelled context")
	}
}

func TestGeminiEvaluatorRejectsInvalidAnswers(t *testing.T) {
	tests := map[string]string{
		"not json":         geminiAnswer("this is not json"),
		"empty answer":     geminiAnswer(""),
		"no candidates":    `{"candidates": []}`,
		"malformed body":   `not json at all`,
		"blocked":          `{"candidates":[{"finishReason":"SAFETY","content":{"parts":[]}}]}`,
		"cut off":          `{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"text":"{\"criteria\":["}]}}]}`,
		"bad criterion id": geminiAnswer(strings.Replace(validAnswer, "11111111-1111-1111-1111-111111111111", "not-a-uuid", 1)),
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()

			_, err := newTestEvaluator(server).Evaluate(context.Background(), testRequest())
			if !errors.Is(err, jobsapp.ErrAIInvalidResponse) {
				t.Fatalf("expected ErrAIInvalidResponse, got %v", err)
			}
		})
	}
}

func TestGeminiEvaluatorIgnoresThoughtParts(t *testing.T) {
	body, _ := json.Marshal(map[string]any{
		"candidates": []map[string]any{{
			"finishReason": "STOP",
			"content": map[string]any{
				"parts": []map[string]any{
					{"text": "internal reasoning, not JSON", "thought": true},
					{"text": validAnswer},
				},
			},
		}},
	})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(body)
	}))
	defer server.Close()

	if _, err := newTestEvaluator(server).Evaluate(context.Background(), testRequest()); err != nil {
		t.Fatal(err)
	}
}
