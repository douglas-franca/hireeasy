package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/douglas-franca/hireeasy/internal/platform/httperror"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubEvaluateApplications struct {
	queued int
	err    error
}

func (s stubEvaluateApplications) Execute(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (int, error) {
	return s.queued, s.err
}

type stubEvaluateApplication struct {
	err error
}

func (s stubEvaluateApplication) Execute(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) error {
	return s.err
}

func newTestRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(httperror.Middleware())

	noAuth := func(c *gin.Context) {
		c.Next()
	}
	RegisterRoutes(router.Group("/api/v1"), handler, noAuth)

	return router
}

func request(router *gin.Engine, method, path string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(method, path, nil))

	return response
}

func evaluationPath(suffix string) string {
	return "/api/v1/companies/" + uuid.NewString() + "/jobs/" + uuid.NewString() + "/applications" + suffix
}

func TestEvaluateApplicationsReturnsAcceptedWithQueuedCount(t *testing.T) {
	router := newTestRouter(&Handler{
		evaluateApplications: stubEvaluateApplications{queued: 3},
	})

	response := request(router, nethttp.MethodPost, evaluationPath("/evaluate"))
	if response.Code != nethttp.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", response.Code, response.Body)
	}

	var body evaluateResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Queued != 3 {
		t.Fatalf("expected 3 queued, got %d", body.Queued)
	}
}

func TestEvaluateApplicationsReportsUnpublishedJobWithErrorContract(t *testing.T) {
	router := newTestRouter(&Handler{
		evaluateApplications: stubEvaluateApplications{err: domain.ErrJobNotPublished},
	})

	response := request(router, nethttp.MethodPost, evaluationPath("/evaluate"))
	if response.Code != nethttp.StatusConflict {
		t.Fatalf("expected 409, got %d", response.Code)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "JOB_NOT_PUBLISHED" {
		t.Fatalf("expected JOB_NOT_PUBLISHED, got %q", body.Error.Code)
	}
}

func TestEvaluateApplicationReturnsAcceptedAndReportsInProgress(t *testing.T) {
	applicationPath := evaluationPath("/" + uuid.NewString() + "/evaluate")

	accepted := newTestRouter(&Handler{evaluateApplication: stubEvaluateApplication{}})
	if response := request(accepted, nethttp.MethodPost, applicationPath); response.Code != nethttp.StatusAccepted {
		t.Fatalf("expected 202, got %d", response.Code)
	}

	busy := newTestRouter(&Handler{evaluateApplication: stubEvaluateApplication{err: domain.ErrEvaluationInProgress}})
	if response := request(busy, nethttp.MethodPost, applicationPath); response.Code != nethttp.StatusConflict {
		t.Fatalf("expected 409, got %d", response.Code)
	}
}

func TestEvaluationRoutesRejectInvalidIDs(t *testing.T) {
	router := newTestRouter(&Handler{
		evaluateApplications: stubEvaluateApplications{},
		evaluateApplication:  stubEvaluateApplication{},
	})

	path := "/api/v1/companies/not-a-uuid/jobs/" + uuid.NewString() + "/applications/evaluate"
	if response := request(router, nethttp.MethodPost, path); response.Code != nethttp.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}

func TestRoutesDoNotConflict(t *testing.T) {
	router := newTestRouter(&Handler{})

	expected := map[string]bool{
		"POST /api/v1/companies/:companyID/jobs/:jobID/applications/evaluate":                false,
		"GET /api/v1/companies/:companyID/jobs/:jobID/applications/:applicationID":           false,
		"POST /api/v1/companies/:companyID/jobs/:jobID/applications/:applicationID/evaluate": false,
		"GET /api/v1/companies/:companyID/jobs/:jobID/applications/:applicationID/resume":    false,
		"POST /api/v1/companies/:companyID/jobs/suggest":                                     false,
		"GET /api/v1/jobs/:jobID":               false,
		"POST /api/v1/jobs/:jobID/applications": false,
	}

	for _, route := range router.Routes() {
		delete(expected, route.Method+" "+route.Path)
	}
	if len(expected) != 0 {
		t.Fatalf("routes not registered: %v", expected)
	}
}

type stubSuggestJob struct {
	suggestion *jobsapp.JobSuggestion
	err        error
	briefing   string
}

func (s *stubSuggestJob) Execute(_ context.Context, _, _ uuid.UUID, briefing string) (*jobsapp.JobSuggestion, error) {
	s.briefing = briefing

	return s.suggestion, s.err
}

func suggestPath() string {
	return "/api/v1/companies/" + uuid.NewString() + "/jobs/suggest"
}

func postJSON(router *gin.Engine, path, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()

	req := httptest.NewRequest(nethttp.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(response, req)

	return response
}

func errorCode(t *testing.T, response *httptest.ResponseRecorder) string {
	t.Helper()

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	return body.Error.Code
}

func TestSuggestReturnsADraftThatUsesTheCreateRequestFields(t *testing.T) {
	stub := &stubSuggestJob{
		suggestion: &jobsapp.JobSuggestion{
			Job: jobsapp.SuggestedJob{
				Name:        "Desenvolvedor Backend",
				Description: "Vaga para construir APIs.",
				Seniority:   domain.SeniorityMid,
			},
			Criteria: []jobsapp.SuggestedCriterion{{
				Name:           "Go",
				Description:    "2+ anos com Go.",
				Classification: domain.ClassificationMandatory,
				Importance:     5,
			}},
			Warnings: []jobsapp.SuggestionWarning{{Type: jobsapp.WarningVagueCriterion, Message: "Proativo."}},
		},
	}
	router := newTestRouter(&Handler{suggestJob: stub})

	response := postJSON(router, suggestPath(), `{"briefing":"dev backend pleno com Go e 3 anos de experiência"}`)
	if response.Code != nethttp.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body)
	}
	if stub.briefing != "dev backend pleno com Go e 3 anos de experiência" {
		t.Fatalf("unexpected briefing: %q", stub.briefing)
	}

	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	job := body["job"].(map[string]any)
	for _, field := range []string{"name", "description", "responsibilities", "seniority"} {
		if _, found := job[field]; !found {
			t.Errorf("expected the job field %q, used by the create job request", field)
		}
	}
	if job["responsibilities"] == nil {
		t.Fatal("expected an empty list instead of null")
	}

	criterion := body["criteria"].([]any)[0].(map[string]any)
	for _, field := range []string{"name", "description", "classification", "importance"} {
		if _, found := criterion[field]; !found {
			t.Errorf("expected the criterion field %q, used by the add criterion request", field)
		}
	}

	if body["assumptions"] == nil {
		t.Fatal("expected an empty list instead of null")
	}
	warning := body["warnings"].([]any)[0].(map[string]any)
	if warning["type"] != "vague_criterion" || warning["message"] != "Proativo." {
		t.Fatalf("unexpected warning: %v", warning)
	}
}

func TestSuggestRejectsInvalidBriefings(t *testing.T) {
	stub := &stubSuggestJob{}
	router := newTestRouter(&Handler{suggestJob: stub})

	tests := map[string]string{
		"missing":      `{}`,
		"empty":        `{"briefing":""}`,
		"too short":    `{"briefing":"dev backend"}`,
		"too long":     `{"briefing":"` + strings.Repeat("a", 4001) + `"}`,
		"not json":     `briefing`,
		"wrong type":   `{"briefing":123}`,
		"other fields": `{"text":"dev backend pleno com Go e 3 anos de experiência"}`,
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			response := postJSON(router, suggestPath(), body)

			if response.Code != nethttp.StatusBadRequest || errorCode(t, response) != "VALIDATION_ERROR" {
				t.Fatalf("expected 400 VALIDATION_ERROR, got %d: %s", response.Code, response.Body)
			}
		})
	}
}

func TestSuggestReportsAIFailuresWithTheErrorContract(t *testing.T) {
	tests := map[string]struct {
		err    error
		status int
		code   string
	}{
		"busy":         {err: domain.ErrAIRateLimited, status: nethttp.StatusTooManyRequests, code: "AI_RATE_LIMITED"},
		"unavailable":  {err: domain.ErrAIUnavailable, status: nethttp.StatusServiceUnavailable, code: "AI_UNAVAILABLE"},
		"not a member": {err: domain.ErrJobNotFound, status: nethttp.StatusNotFound, code: "JOB_NOT_FOUND"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			router := newTestRouter(&Handler{suggestJob: &stubSuggestJob{err: test.err}})

			response := postJSON(router, suggestPath(), `{"briefing":"dev backend pleno com Go e 3 anos de experiência"}`)
			if response.Code != test.status || errorCode(t, response) != test.code {
				t.Fatalf("expected %d %s, got %d: %s", test.status, test.code, response.Code, response.Body)
			}
		})
	}
}

func TestSuggestRejectsInvalidCompanyID(t *testing.T) {
	router := newTestRouter(&Handler{suggestJob: &stubSuggestJob{}})

	response := postJSON(router, "/api/v1/companies/not-a-uuid/jobs/suggest", `{"briefing":"dev backend pleno com Go e 3 anos de experiência"}`)
	if response.Code != nethttp.StatusBadRequest {
		t.Fatalf("expected 400, got %d", response.Code)
	}
}

func TestApplicationDetailKeepsTheLevelAndAddsTheRatingAndProfile(t *testing.T) {
	months := 39
	detail := &jobsapp.ApplicationDetail{
		Application: &domain.Application{
			ID:         uuid.New(),
			Evaluation: domain.Evaluation{Status: domain.EvaluationEvaluated},
		},
		Scores: []domain.CriterionScore{
			{
				CriterionID:    uuid.New(),
				Name:           "Go",
				Classification: domain.ClassificationMandatory,
				Importance:     5,
				Rating:         domain.RatingStrong,
				Evidence:       "3 years with Go",
				EntryIDs:       []string{"E1"},
				Inferred:       true,
				EvidenceMonths: &months,
				Reasoning:      "reasoning",
			},
			{CriterionID: uuid.New(), Name: "Kubernetes", Rating: domain.RatingNone},
		},
		Profile: &domain.ResumeProfile{Entries: []domain.ProfileEntry{{
			ID:           "E1",
			Kind:         domain.EntryExperience,
			Title:        "Engineer",
			Organization: "Acme",
			Start:        "2024-01",
			Current:      true,
		}}},
	}

	encoded, err := json.Marshal(applicationDetailResponseFrom(detail))
	if err != nil {
		t.Fatal(err)
	}

	var body map[string]any
	if err := json.Unmarshal(encoded, &body); err != nil {
		t.Fatal(err)
	}

	criteria := body["criteria"].([]any)
	strong := criteria[0].(map[string]any)
	if strong["score"].(float64) != 3 || strong["rating"] != "strong" || strong["inferred"] != true {
		t.Fatalf("expected level 3, rating strong and inferred, got %v", strong)
	}
	if strong["evidence_months"].(float64) != 39 || strong["entry_ids"].([]any)[0] != "E1" {
		t.Fatalf("expected the months and cited entries, got %v", strong)
	}

	none := criteria[1].(map[string]any)
	if none["score"].(float64) != 0 || none["rating"] != "none" {
		t.Fatalf("expected level 0 and rating none, got %v", none)
	}
	if none["entry_ids"] == nil || none["evidence_months"] != nil {
		t.Fatalf("expected an empty list of entries and null months, got %v", none)
	}

	entry := body["profile"].(map[string]any)["entries"].([]any)[0].(map[string]any)
	if entry["id"] != "E1" || entry["kind"] != "experience" || entry["months"].(float64) < 1 {
		t.Fatalf("unexpected profile entry: %v", entry)
	}
	for _, personal := range []string{"name", "email", "phone"} {
		if _, found := entry[personal]; found {
			t.Errorf("the profile must not carry %q", personal)
		}
	}
}

func TestApplicationDetailHasNoProfileUntilTheResumeIsRead(t *testing.T) {
	detail := &jobsapp.ApplicationDetail{Application: &domain.Application{ID: uuid.New()}}

	encoded, _ := json.Marshal(applicationDetailResponseFrom(detail))

	var body map[string]any
	_ = json.Unmarshal(encoded, &body)

	if body["profile"] != nil {
		t.Fatalf("expected a null profile, got %v", body["profile"])
	}
	if body["criteria"] == nil {
		t.Fatal("expected an empty list of criteria instead of null")
	}
}

func TestApplicationResponseExposesEvaluationWithoutSecrets(t *testing.T) {
	score := 82.5
	meets := true

	response := applicationResponseFrom(domain.Application{
		ID: uuid.New(),
		Evaluation: domain.Evaluation{
			Status:         domain.EvaluationEvaluated,
			OverallScore:   &score,
			MeetsMandatory: &meets,
			Summary:        "Boa aderência.",
		},
	})

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}

	var decoded map[string]any
	_ = json.Unmarshal(encoded, &decoded)

	evaluation := decoded["evaluation"].(map[string]any)
	if evaluation["status"] != "evaluated" || evaluation["overall_score"].(float64) != 82.5 {
		t.Fatalf("unexpected evaluation: %v", evaluation)
	}
	if evaluation["strengths"] == nil || evaluation["gaps"] == nil {
		t.Fatal("expected empty lists instead of null")
	}
	if evaluation["error_code"] != nil || evaluation["evaluated_at"] != nil {
		t.Fatal("expected unset values to be null")
	}
}
