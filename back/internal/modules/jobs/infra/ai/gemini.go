package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
)

const (
	geminiBaseURL        = "https://generativelanguage.googleapis.com/v1beta"
	geminiRequestTimeout = 90 * time.Second
	geminiMaxAttempts    = 3
	geminiBaseBackoff    = 2 * time.Second
	geminiMaxBackoff     = 30 * time.Second
	// geminiMaxResponseSize bounds how much of the answer is read.
	geminiMaxResponseSize = 1 << 20
	// geminiMaxLoggedMessage bounds the error message written to the log.
	geminiMaxLoggedMessage = 400
)

// GeminiClient talks to the Gemini API. The evaluator and the job drafter share
// it, so retries, rate limits and error handling live in one place.
type GeminiClient struct {
	apiKey  string
	model   string
	baseURL string
	backoff time.Duration
	client  *http.Client
}

func NewGeminiClient(apiKey, model string) *GeminiClient {
	return &GeminiClient{
		apiKey:  apiKey,
		model:   model,
		baseURL: geminiBaseURL,
		backoff: geminiBaseBackoff,
		client: &http.Client{
			Timeout: geminiRequestTimeout,
		},
	}
}

type geminiRequest struct {
	SystemInstruction geminiContent          `json:"systemInstruction"`
	Contents          []geminiContent        `json:"contents"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *geminiInlineData `json:"inline_data,omitempty"`
}

type geminiInlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

type geminiGenerationConfig struct {
	Temperature      float64        `json:"temperature"`
	ResponseMimeType string         `json:"responseMimeType"`
	ResponseSchema   map[string]any `json:"responseSchema"`
}

type geminiResponse struct {
	Candidates []struct {
		FinishReason string `json:"finishReason"`
		Content      struct {
			Parts []struct {
				Text    string `json:"text"`
				Thought bool   `json:"thought"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// generate asks the model for a JSON answer that follows schema and returns
// the answer text. Failures are reported with the jobsapp.ErrAI* errors.
func (g *GeminiClient) generate(
	ctx context.Context,
	system string,
	parts []geminiPart,
	schema map[string]any,
	temperature float64,
) (string, error) {
	request := geminiRequest{
		SystemInstruction: geminiContent{
			Parts: []geminiPart{{Text: system}},
		},
		Contents: []geminiContent{{
			Role:  "user",
			Parts: parts,
		}},
		GenerationConfig: geminiGenerationConfig{
			Temperature:      temperature,
			ResponseMimeType: "application/json",
			ResponseSchema:   schema,
		},
	}

	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}

	payload, err := g.send(ctx, body)
	if err != nil {
		return "", err
	}

	return answerText(payload)
}

// send posts the request, retrying rate limits and temporary server errors with
// a growing delay. Error messages carry only the status, never the response body.
func (g *GeminiClient) send(ctx context.Context, body []byte) ([]byte, error) {
	url := fmt.Sprintf("%s/models/%s:generateContent", g.baseURL, g.model)

	var lastErr error
	for attempt := 1; attempt <= geminiMaxAttempts; attempt++ {
		payload, err := g.post(ctx, url, body)
		if err == nil {
			return payload, nil
		}

		lastErr = err

		var failure *statusError
		if !errors.As(err, &failure) || !failure.retryable() || attempt == geminiMaxAttempts {
			break
		}

		if err := sleep(ctx, g.retryDelay(attempt, failure.retryAfter)); err != nil {
			return nil, fmt.Errorf("%w: %v", jobsapp.ErrAIUnavailable, err)
		}
	}

	return nil, lastErr
}

func (g *GeminiClient) post(ctx context.Context, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", jobsapp.ErrAIUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: request failed", jobsapp.ErrAIUnavailable)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, geminiMaxResponseSize))
	if err != nil {
		return nil, fmt.Errorf("%w: could not read the response", jobsapp.ErrAIUnavailable)
	}

	if resp.StatusCode != http.StatusOK {
		g.logFailure(resp.StatusCode, payload)

		return nil, newStatusError(resp.StatusCode, parseRetryAfter(resp.Header.Get("Retry-After")))
	}

	return payload, nil
}

// logFailure records why Gemini refused a request, so a failure is not just a
// generic "unavailable". Only the error status and message that Google sends
// are logged, shortened; the request and the rest of the response never are.
// The message never reaches the client.
func (g *GeminiClient) logFailure(httpStatus int, payload []byte) {
	var body struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(payload, &body)

	log.Printf(
		"gemini request failed: model=%s http=%d status=%s message=%q",
		g.model,
		httpStatus,
		body.Error.Status,
		shorten(body.Error.Message, geminiMaxLoggedMessage),
	)
}

func shorten(text string, maxLength int) string {
	runes := []rune(text)
	if len(runes) <= maxLength {
		return text
	}

	return string(runes[:maxLength]) + "..."
}

// statusError is a non-success HTTP answer. It carries only the status, never
// the response body.
type statusError struct {
	status     int
	retryAfter time.Duration
	cause      error
}

func newStatusError(status int, retryAfter time.Duration) *statusError {
	cause := jobsapp.ErrAIUnavailable
	if status == http.StatusTooManyRequests {
		cause = jobsapp.ErrAIRateLimited
	}

	return &statusError{
		status:     status,
		retryAfter: retryAfter,
		cause:      cause,
	}
}

func (e *statusError) Error() string {
	return fmt.Sprintf("%v: status %d", e.cause, e.status)
}

func (e *statusError) Unwrap() error {
	return e.cause
}

// retryable is true for rate limits and temporary server errors. Other client
// errors (bad key, bad request, unknown model) will not get better.
func (e *statusError) retryable() bool {
	return e.status == http.StatusTooManyRequests || e.status >= http.StatusInternalServerError
}

// answerText returns the text the model produced, without its thinking parts.
func answerText(payload []byte) (string, error) {
	var response geminiResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return "", fmt.Errorf("%w: malformed response", jobsapp.ErrAIInvalidResponse)
	}
	if len(response.Candidates) == 0 {
		return "", fmt.Errorf("%w: no candidates", jobsapp.ErrAIInvalidResponse)
	}

	candidate := response.Candidates[0]
	if candidate.FinishReason != "" && candidate.FinishReason != "STOP" {
		return "", fmt.Errorf("%w: finish reason %s", jobsapp.ErrAIInvalidResponse, candidate.FinishReason)
	}

	var text strings.Builder
	for _, part := range candidate.Content.Parts {
		if !part.Thought {
			text.WriteString(part.Text)
		}
	}

	return text.String(), nil
}

func (g *GeminiClient) retryDelay(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return minDuration(retryAfter, geminiMaxBackoff)
	}

	delay := g.backoff
	for i := 1; i < attempt; i++ {
		delay *= 2
	}

	return minDuration(delay, geminiMaxBackoff)
}

func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds < 0 {
		return 0
	}

	return time.Duration(seconds) * time.Second
}

func sleep(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}

	return b
}
