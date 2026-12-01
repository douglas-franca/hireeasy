package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// stubExtractor answers with a function, so each test decides what the AI does.
type stubExtractor struct {
	mu    sync.Mutex
	calls int
	fn    func(call int, pdf []byte) (*ExtractionResult, error)
}

func (e *stubExtractor) Extract(_ context.Context, pdf []byte) (*ExtractionResult, error) {
	e.mu.Lock()
	e.calls++
	call := e.calls
	e.mu.Unlock()

	return e.fn(call, pdf)
}

// stubEvaluator answers with a function, so each test decides what the AI does.
type stubEvaluator struct {
	mu      sync.Mutex
	calls   int
	lastReq EvaluationRequest
	fn      func(call int, request EvaluationRequest) (*EvaluationResult, error)
}

func (e *stubEvaluator) Evaluate(_ context.Context, request EvaluationRequest) (*EvaluationResult, error) {
	e.mu.Lock()
	e.calls++
	call := e.calls
	e.lastReq = request
	e.mu.Unlock()

	return e.fn(call, request)
}

func goodExtraction() *ExtractionResult {
	return &ExtractionResult{
		Model: "test-extractor",
		Entries: []domain.ProfileEntry{
			{Kind: domain.EntryExperience, Title: "Engineer", Organization: "Acme", Start: "2024-01", Current: true},
			{Kind: domain.EntrySkills, Title: "Skills", Technologies: []string{"Go"}},
		},
	}
}

type evaluationFixture struct {
	repository *fakeRepository
	extractor  *stubExtractor
	evaluator  *stubEvaluator
	runner     *EvaluationRunner
	criteria   []domain.Criterion
}

func newEvaluationFixture(applicationIDs ...uuid.UUID) *evaluationFixture {
	criteria := testCriteria()
	repository := &fakeRepository{
		job: &domain.Job{
			ID:     uuid.New(),
			Status: domain.StatusPublished,
		},
		criteria:    criteria,
		claimable:   applicationIDs,
		application: &domain.Application{},
	}

	extractor := &stubExtractor{
		fn: func(int, []byte) (*ExtractionResult, error) {
			return goodExtraction(), nil
		},
	}
	evaluator := &stubEvaluator{
		fn: func(_ int, request EvaluationRequest) (*EvaluationResult, error) {
			return resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium), nil
		},
	}

	runner := NewEvaluationRunner(repository, extractor, evaluator, 2)
	runner.now = func() time.Time {
		return testToday
	}
	runner.spawn = func(work func()) {
		work()
	}

	return &evaluationFixture{
		repository: repository,
		extractor:  extractor,
		evaluator:  evaluator,
		runner:     runner,
		criteria:   criteria,
	}
}

func (f *evaluationFixture) evaluateAll() (int, error) {
	use := NewEvaluateApplications(fakeAccess{}, f.repository, f.runner)

	return use.Execute(context.Background(), uuid.New(), uuid.New(), f.repository.job.ID)
}

func (f *evaluationFixture) evaluateOne(applicationID uuid.UUID) error {
	use := NewEvaluateApplication(fakeAccess{}, f.repository, f.runner)

	return use.Execute(context.Background(), uuid.New(), uuid.New(), f.repository.job.ID, applicationID)
}

func TestEvaluateApplicationsEvaluatesEveryClaimedApplication(t *testing.T) {
	first, second := uuid.New(), uuid.New()
	fixture := newEvaluationFixture(first, second)

	queued, err := fixture.evaluateAll()
	if err != nil {
		t.Fatal(err)
	}

	if queued != 2 {
		t.Fatalf("expected 2 queued applications, got %d", queued)
	}
	if len(fixture.repository.saved) != 2 || len(fixture.repository.failures) != 0 {
		t.Fatalf("expected 2 saved evaluations and no failures, got %d / %d",
			len(fixture.repository.saved), len(fixture.repository.failures))
	}
	for _, evaluation := range fixture.repository.saved {
		// Two criteria rated medium: 70 points each.
		if evaluation.OverallScore != 70 || !evaluation.MeetsMandatory {
			t.Fatalf("unexpected scoring: %+v", evaluation)
		}
	}

	if fixture.extractor.calls != 2 || fixture.evaluator.calls != 2 {
		t.Fatalf("expected one extraction and one evaluation each, got %d / %d",
			fixture.extractor.calls, fixture.evaluator.calls)
	}
	for _, id := range []uuid.UUID{first, second} {
		stored := fixture.repository.profiles[id]
		if stored == nil || len(stored.Entries) != 2 || stored.Entries[0].ID != "E1" {
			t.Fatalf("expected the profile with assigned IDs to be stored, got %+v", stored)
		}
		if fixture.repository.profileModels[id] != "test-extractor" {
			t.Fatal("expected the extractor's model to be stored with the profile")
		}
	}
}

func TestEvaluationGivesTheEvaluatorTheProfileAndTodaysDate(t *testing.T) {
	fixture := newEvaluationFixture(uuid.New())

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	request := fixture.evaluator.lastReq
	if !request.Today.Equal(testToday) {
		t.Fatalf("expected today to be %v, got %v", testToday, request.Today)
	}
	if len(request.Profile.Entries) != 2 || request.Profile.Entries[0].ID != "E1" {
		t.Fatalf("expected the normalized profile, got %+v", request.Profile)
	}
	if len(request.Criteria) != len(fixture.criteria) {
		t.Fatal("expected the criteria of the job")
	}
}

func TestEvaluateApplicationsReusesStoredProfiles(t *testing.T) {
	applicationID := uuid.New()
	fixture := newEvaluationFixture(applicationID)
	fixture.repository.profiles = map[uuid.UUID]*domain.ResumeProfile{
		applicationID: {Entries: []domain.ProfileEntry{
			{ID: "E1", Kind: domain.EntryExperience, Title: "Stored"},
		}},
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if fixture.extractor.calls != 0 {
		t.Fatal("expected the stored profile to be used without reading the resume again")
	}
	if fixture.evaluator.lastReq.Profile.Entries[0].Title != "Stored" {
		t.Fatal("expected the evaluator to receive the stored profile")
	}
	if len(fixture.repository.saved) != 1 {
		t.Fatal("expected the application to be evaluated")
	}
}

func TestEvaluateApplicationReadsTheResumeAgain(t *testing.T) {
	applicationID := uuid.New()
	fixture := newEvaluationFixture()
	fixture.repository.profiles = map[uuid.UUID]*domain.ResumeProfile{
		applicationID: {Entries: []domain.ProfileEntry{
			{ID: "E1", Kind: domain.EntryExperience, Title: "Stored"},
		}},
	}

	if err := fixture.evaluateOne(applicationID); err != nil {
		t.Fatal(err)
	}

	if fixture.extractor.calls != 1 {
		t.Fatalf("expected the resume to be read again, got %d extractions", fixture.extractor.calls)
	}
	if fixture.repository.profiles[applicationID].Entries[0].Title != "Engineer" {
		t.Fatal("expected the new profile to replace the stored one")
	}
	if len(fixture.repository.saved) != 1 || fixture.repository.saved[0].ApplicationID != applicationID {
		t.Fatal("expected the application to be evaluated")
	}
}

func TestEvaluateApplicationsDoesNothingWithoutPendingApplications(t *testing.T) {
	fixture := newEvaluationFixture()

	queued, err := fixture.evaluateAll()
	if err != nil {
		t.Fatal(err)
	}

	if queued != 0 || fixture.extractor.calls != 0 || fixture.evaluator.calls != 0 {
		t.Fatal("expected no AI call to be made")
	}
}

func TestEvaluateApplicationsRequiresPublishedJob(t *testing.T) {
	fixture := newEvaluationFixture(uuid.New())
	fixture.repository.job.Status = domain.StatusDraft

	_, err := fixture.evaluateAll()
	if !errors.Is(err, domain.ErrJobNotPublished) {
		t.Fatalf("expected ErrJobNotPublished, got %v", err)
	}
	if fixture.repository.claimedPending {
		t.Fatal("expected no application to be claimed")
	}
}

func TestEvaluateApplicationsRejectsNonMember(t *testing.T) {
	fixture := newEvaluationFixture(uuid.New())
	denied := errors.New("not a member")

	use := NewEvaluateApplications(fakeAccess{err: denied}, fixture.repository, fixture.runner)

	_, err := use.Execute(context.Background(), uuid.New(), uuid.New(), uuid.New())
	if !errors.Is(err, denied) {
		t.Fatalf("expected the access error, got %v", err)
	}
	if fixture.repository.claimedPending || fixture.extractor.calls != 0 || fixture.evaluator.calls != 0 {
		t.Fatal("expected nothing to be claimed or evaluated")
	}
}

func TestExtractionRateLimitFailsOnlyThatApplication(t *testing.T) {
	good, bad := uuid.New(), uuid.New()
	fixture := newEvaluationFixture(good, bad)

	fixture.extractor.fn = func(_ int, pdf []byte) (*ExtractionResult, error) {
		if string(pdf) == bad.String() {
			return nil, ErrAIRateLimited
		}

		return goodExtraction(), nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if len(fixture.repository.saved) != 1 || fixture.repository.saved[0].ApplicationID != good {
		t.Fatal("expected only the good application to be saved")
	}
	if fixture.repository.failures[bad] != domain.EvaluationErrorRateLimited {
		t.Fatalf("expected a rate limit failure, got %q", fixture.repository.failures[bad])
	}
	if fixture.repository.profiles[bad] != nil {
		t.Fatal("expected no profile to be stored for the failed extraction")
	}
}

func TestExtractionRetriesAnInvalidAnswerOnce(t *testing.T) {
	fixture := newEvaluationFixture(uuid.New())

	fixture.extractor.fn = func(call int, _ []byte) (*ExtractionResult, error) {
		if call == 1 {
			return nil, ErrAIInvalidResponse
		}

		return goodExtraction(), nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if fixture.extractor.calls != 2 || len(fixture.repository.saved) != 1 {
		t.Fatalf("expected a retry that succeeds, got %d extractions and %d saved",
			fixture.extractor.calls, len(fixture.repository.saved))
	}
}

func TestExtractionOfAnUnreadableResumeFailsWithoutEvaluating(t *testing.T) {
	applicationID := uuid.New()
	fixture := newEvaluationFixture(applicationID)

	fixture.extractor.fn = func(int, []byte) (*ExtractionResult, error) {
		return &ExtractionResult{Model: "test-extractor"}, nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if fixture.repository.failures[applicationID] != domain.EvaluationErrorResumeUnreadable {
		t.Fatalf("expected an unreadable resume failure, got %q", fixture.repository.failures[applicationID])
	}
	if fixture.extractor.calls != invalidResponseAttempts {
		t.Fatalf("expected %d attempts, got %d", invalidResponseAttempts, fixture.extractor.calls)
	}
	if fixture.evaluator.calls != 0 || len(fixture.repository.saved) != 0 || fixture.repository.profiles[applicationID] != nil {
		t.Fatal("expected nothing to be evaluated or stored")
	}
}

func TestEvaluationFailureDoesNotStopOtherApplications(t *testing.T) {
	good, bad := uuid.New(), uuid.New()
	fixture := newEvaluationFixture(good, bad)

	fixture.extractor.fn = func(_ int, pdf []byte) (*ExtractionResult, error) {
		result := goodExtraction()
		if string(pdf) == bad.String() {
			result.Entries[0].Title = "bad"
		}

		return result, nil
	}
	fixture.evaluator.fn = func(_ int, request EvaluationRequest) (*EvaluationResult, error) {
		if request.Profile.Entries[0].Title == "bad" {
			return nil, ErrAIRateLimited
		}

		return resultWithRatings(request.Criteria, domain.RatingWeak, domain.RatingWeak), nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if len(fixture.repository.saved) != 1 || fixture.repository.saved[0].ApplicationID != good {
		t.Fatal("expected only the good application to be saved")
	}
	if fixture.repository.failures[bad] != domain.EvaluationErrorRateLimited {
		t.Fatalf("expected a rate limit failure, got %q", fixture.repository.failures[bad])
	}
	if fixture.repository.profiles[bad] == nil {
		t.Fatal("expected the profile to stay stored, so trying again only repeats the evaluation")
	}
}

func TestEvaluationRetriesAnInvalidAnswerOnce(t *testing.T) {
	fixture := newEvaluationFixture(uuid.New())

	fixture.evaluator.fn = func(call int, request EvaluationRequest) (*EvaluationResult, error) {
		if call == 1 {
			return nil, ErrAIInvalidResponse
		}

		return resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium), nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if fixture.evaluator.calls != 2 || len(fixture.repository.saved) != 1 {
		t.Fatalf("expected a retry that succeeds, got %d evaluations and %d saved",
			fixture.evaluator.calls, len(fixture.repository.saved))
	}
	if fixture.extractor.calls != 1 {
		t.Fatal("expected the resume to be read only once")
	}
}

func TestEvaluationFailsAfterRepeatedInvalidAnswers(t *testing.T) {
	tests := map[string]func(request EvaluationRequest) *EvaluationResult{
		"criterion that does not exist": func(request EvaluationRequest) *EvaluationResult {
			result := resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].CriterionID = uuid.New()

			return result
		},
		"entry that does not exist": func(request EvaluationRequest) *EvaluationResult {
			result := resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].EntryIDs = []string{"E9"}

			return result
		},
		"rating without entries": func(request EvaluationRequest) *EvaluationResult {
			result := resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[1].EntryIDs = nil

			return result
		},
	}

	for name, answer := range tests {
		t.Run(name, func(t *testing.T) {
			applicationID := uuid.New()
			fixture := newEvaluationFixture(applicationID)

			fixture.evaluator.fn = func(_ int, request EvaluationRequest) (*EvaluationResult, error) {
				return answer(request), nil
			}

			if _, err := fixture.evaluateAll(); err != nil {
				t.Fatal(err)
			}

			if fixture.evaluator.calls != invalidResponseAttempts {
				t.Fatalf("expected %d attempts, got %d", invalidResponseAttempts, fixture.evaluator.calls)
			}
			if len(fixture.repository.saved) != 0 {
				t.Fatal("expected nothing to be saved")
			}
			if fixture.repository.failures[applicationID] != domain.EvaluationErrorInvalidResponse {
				t.Fatalf("expected an invalid response failure, got %q", fixture.repository.failures[applicationID])
			}
		})
	}
}

func TestEvaluationRecoversFromPanic(t *testing.T) {
	good, bad := uuid.New(), uuid.New()
	fixture := newEvaluationFixture(good, bad)

	fixture.extractor.fn = func(_ int, pdf []byte) (*ExtractionResult, error) {
		result := goodExtraction()
		if string(pdf) == bad.String() {
			result.Entries[0].Title = "bad"
		}

		return result, nil
	}
	fixture.evaluator.fn = func(_ int, request EvaluationRequest) (*EvaluationResult, error) {
		if request.Profile.Entries[0].Title == "bad" {
			panic("boom")
		}

		return resultWithRatings(request.Criteria, domain.RatingMedium, domain.RatingMedium), nil
	}

	if _, err := fixture.evaluateAll(); err != nil {
		t.Fatal(err)
	}

	if len(fixture.repository.saved) != 1 {
		t.Fatal("expected the other application to be evaluated")
	}
	if fixture.repository.failures[bad] != domain.EvaluationErrorInternal {
		t.Fatalf("expected an internal failure, got %q", fixture.repository.failures[bad])
	}
}

func TestEvaluateApplicationRejectsApplicationInProgress(t *testing.T) {
	fixture := newEvaluationFixture()
	fixture.repository.claimErr = domain.ErrEvaluationInProgress

	err := fixture.evaluateOne(uuid.New())
	if !errors.Is(err, domain.ErrEvaluationInProgress) {
		t.Fatalf("expected ErrEvaluationInProgress, got %v", err)
	}
	if fixture.extractor.calls != 0 || fixture.evaluator.calls != 0 {
		t.Fatal("expected no AI call to be made")
	}
}

func TestEvaluateApplicationRejectsUnknownApplication(t *testing.T) {
	fixture := newEvaluationFixture()
	fixture.repository.application = nil

	err := fixture.evaluateOne(uuid.New())
	if !errors.Is(err, domain.ErrApplicationNotFound) {
		t.Fatalf("expected ErrApplicationNotFound, got %v", err)
	}
	if fixture.repository.claimedOne {
		t.Fatal("expected nothing to be claimed")
	}
}

func TestEvaluateApplicationRequiresPublishedJob(t *testing.T) {
	fixture := newEvaluationFixture()
	fixture.repository.job.Status = domain.StatusDraft

	err := fixture.evaluateOne(uuid.New())
	if !errors.Is(err, domain.ErrJobNotPublished) {
		t.Fatalf("expected ErrJobNotPublished, got %v", err)
	}
}
