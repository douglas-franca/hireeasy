package ai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const validExtraction = `{
  "entries": [
    {
      "kind": "experience",
      "title": "Full Stack Engineer",
      "organization": "Acme",
      "start": "2024-01",
      "end": "",
      "current": true,
      "bullets": ["Built screens with Vue.js, Quasar and Capacitor"],
      "technologies": ["Vue.js", "Quasar", "Capacitor"]
    },
    {
      "kind": "skills",
      "title": "Skills",
      "organization": "",
      "start": "",
      "end": "",
      "current": false,
      "bullets": [],
      "technologies": ["JavaScript", "Git"]
    }
  ]
}`

func newTestExtractor(server *httptest.Server) *GeminiExtractor {
	return NewGeminiExtractor(newTestClient(server))
}

func TestGeminiExtractorSendsThePDFAndParsesTheEntries(t *testing.T) {
	var sent map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)

		_, _ = io.WriteString(w, geminiAnswer(validExtraction))
	}))
	defer server.Close()

	pdf := []byte("%PDF-1.7 resume")

	result, err := newTestExtractor(server).Extract(context.Background(), pdf)
	if err != nil {
		t.Fatal(err)
	}

	parts := sent["contents"].([]any)[0].(map[string]any)["parts"].([]any)
	inline := parts[0].(map[string]any)["inline_data"].(map[string]any)
	if inline["mime_type"] != "application/pdf" {
		t.Fatal("expected the resume to be sent as a PDF")
	}
	decoded, _ := base64.StdEncoding.DecodeString(inline["data"].(string))
	if string(decoded) != string(pdf) {
		t.Fatal("expected the PDF content to be sent unchanged")
	}

	config := sent["generationConfig"].(map[string]any)
	if config["responseMimeType"] != "application/json" || config["responseSchema"] == nil {
		t.Fatal("expected structured output to be requested")
	}
	if config["temperature"].(float64) > 0.2 {
		t.Fatal("expected a low temperature for extraction")
	}
	if !strings.Contains(sent["systemInstruction"].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"].(string), "Leave out all personal data") {
		t.Fatal("expected the extraction instructions to be sent")
	}

	if result.Model != "test-model" || len(result.Entries) != 2 {
		t.Fatalf("unexpected result: %+v", result)
	}

	job := result.Entries[0]
	if job.Kind != domain.EntryExperience || job.Title != "Full Stack Engineer" || job.Start != "2024-01" || !job.Current {
		t.Fatalf("unexpected job entry: %+v", job)
	}
	if len(job.Technologies) != 3 || job.Technologies[1] != "Quasar" {
		t.Fatalf("unexpected technologies: %v", job.Technologies)
	}
	if result.Entries[1].Kind != domain.EntrySkills {
		t.Fatal("expected the skills entry to be kept")
	}
}

func TestGeminiExtractorReportsProviderFailures(t *testing.T) {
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
				_, _ = io.WriteString(w, "secret-resume-text")
			}))
			defer server.Close()

			_, err := newTestExtractor(server).Extract(context.Background(), []byte("%PDF-1.7"))
			if !errors.Is(err, test.expected) {
				t.Fatalf("expected %v, got %v", test.expected, err)
			}
			if strings.Contains(err.Error(), "secret-resume-text") {
				t.Fatal("expected the response body to stay out of the error")
			}
		})
	}
}

func TestGeminiExtractorRejectsAnswerThatIsNotJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, geminiAnswer("not json"))
	}))
	defer server.Close()

	_, err := newTestExtractor(server).Extract(context.Background(), []byte("%PDF-1.7"))
	if !errors.Is(err, jobsapp.ErrAIInvalidResponse) {
		t.Fatalf("expected ErrAIInvalidResponse, got %v", err)
	}
}

func TestGeminiExtractorReturnsNoEntriesForAnEmptyAnswer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, geminiAnswer(`{"entries": []}`))
	}))
	defer server.Close()

	result, err := newTestExtractor(server).Extract(context.Background(), []byte("%PDF-1.7"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Entries) != 0 {
		t.Fatal("expected no entries: the use case decides that the resume is unreadable")
	}
}
