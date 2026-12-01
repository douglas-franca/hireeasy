package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"testing"
	"time"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	jobsai "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/ai"
	jobspostgres "github.com/douglas-franca/hireeasy/internal/modules/jobs/infra/postgres"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// allowAll lets the use cases run without a companies module.
type allowAll struct{}

func (allowAll) EnsureMember(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type integrationFixture struct {
	repository *jobspostgres.Repository
	job        *domain.Job
	criteria   []domain.Criterion
}

// newIntegrationFixture creates a company with a published job and two criteria
// in a database that already has the migrations applied. It removes everything
// it created when the test ends.
//
// Run it with TEST_DATABASE_URL pointing at a throwaway database:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/modules/jobs/infra/postgres/
func newIntegrationFixture(t *testing.T) *integrationFixture {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var companyID uuid.UUID
	err = pool.QueryRow(ctx, `INSERT INTO companies (name) VALUES ('Integration test company') RETURNING id`).Scan(&companyID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM companies WHERE id = $1`, companyID)
	})

	repository := jobspostgres.NewRepository(pool)

	job, err := repository.Create(ctx, &domain.NewJob{
		CompanyID:   companyID,
		Name:        "Backend Developer",
		Description: "Build APIs.",
	})
	if err != nil {
		t.Fatal(err)
	}

	mandatory, err := repository.CreateCriterion(ctx, &domain.NewCriterion{
		JobID:          job.ID,
		Name:           "Go",
		Description:    "Go experience.",
		Classification: domain.ClassificationMandatory,
		Importance:     5,
	})
	if err != nil {
		t.Fatal(err)
	}

	desirable, err := repository.CreateCriterion(ctx, &domain.NewCriterion{
		JobID:          job.ID,
		Name:           "Kubernetes",
		Description:    "Kubernetes experience.",
		Classification: domain.ClassificationDesirable,
		Importance:     1,
	})
	if err != nil {
		t.Fatal(err)
	}

	job, err = repository.Publish(ctx, job.ID)
	if err != nil {
		t.Fatal(err)
	}

	return &integrationFixture{
		repository: repository,
		job:        job,
		criteria:   []domain.Criterion{*mandatory, *desirable},
	}
}

func (f *integrationFixture) apply(t *testing.T, email, resume string) *domain.Application {
	t.Helper()

	application, err := f.repository.CreateApplication(context.Background(), &domain.NewApplication{
		JobID:          f.job.ID,
		Name:           "Candidate " + email,
		Email:          email,
		ResumeFilename: "cv.pdf",
		ResumePDF:      []byte("%PDF-1.7 " + resume),
	})
	if err != nil {
		t.Fatal(err)
	}

	return application
}

func (f *integrationFixture) waitUntilEvaluated(t *testing.T, total int) []domain.Application {
	t.Helper()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		applications, err := f.repository.ListApplications(context.Background(), f.job.ID)
		if err != nil {
			t.Fatal(err)
		}

		evaluated := 0
		for _, application := range applications {
			if application.Evaluation.Status == domain.EvaluationEvaluated {
				evaluated++
			}
		}
		if evaluated == total {
			return applications
		}

		time.Sleep(50 * time.Millisecond)
	}

	t.Fatal("applications were not evaluated in time")

	return nil
}

func TestEvaluationFlowAgainstDatabase(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	for index := range 5 {
		fixture.apply(t, fmt.Sprintf("candidate%d@example.com", index), fmt.Sprintf("resume number %d", index))
	}

	_, err := fixture.repository.CreateApplication(ctx, &domain.NewApplication{
		JobID:          fixture.job.ID,
		Name:           "Duplicate",
		Email:          "candidate0@example.com",
		ResumeFilename: "cv.pdf",
		ResumePDF:      []byte("%PDF-1.7"),
	})
	if !errors.Is(err, domain.ErrApplicationAlreadyExists) {
		t.Fatalf("expected ErrApplicationAlreadyExists, got %v", err)
	}

	pending, err := fixture.repository.ListApplications(ctx, fixture.job.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, application := range pending {
		evaluation := application.Evaluation
		if evaluation.Status != domain.EvaluationPending || evaluation.OverallScore != nil || evaluation.MeetsMandatory != nil {
			t.Fatalf("expected a pending application without scores, got %+v", evaluation)
		}
	}

	runner := jobsapp.NewEvaluationRunner(fixture.repository, jobsai.NewFakeExtractor(), jobsai.NewFakeEvaluator(), 2)
	evaluate := jobsapp.NewEvaluateApplications(allowAll{}, fixture.repository, runner)

	queued, err := evaluate.Execute(ctx, uuid.New(), fixture.job.CompanyID, fixture.job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if queued != 5 {
		t.Fatalf("expected 5 queued, got %d", queued)
	}

	ranked := fixture.waitUntilEvaluated(t, 5)

	assertRankingOrder(t, ranked)

	for _, application := range ranked {
		evaluation := application.Evaluation
		if evaluation.OverallScore == nil || evaluation.MeetsMandatory == nil {
			t.Fatalf("expected scores on an evaluated application, got %+v", evaluation)
		}
		if evaluation.Model != "fake" || evaluation.EvaluatedAt == "" || evaluation.Summary == "" {
			t.Fatalf("expected the evaluation details to be stored, got %+v", evaluation)
		}
	}

	again, err := evaluate.Execute(ctx, uuid.New(), fixture.job.CompanyID, fixture.job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again != 0 {
		t.Fatalf("expected nothing left to evaluate, got %d", again)
	}

	best := ranked[0]
	detail, err := fixture.repository.FindApplication(ctx, fixture.job.ID, best.ID)
	if err != nil {
		t.Fatal(err)
	}
	scores, err := fixture.repository.ListCriterionScores(ctx, best.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.ID != best.ID || len(scores) != 2 {
		t.Fatalf("expected the detail and 2 criterion scores, got %d scores", len(scores))
	}

	// The resume was read once and its profile kept; the ratings cite its entries.
	profile, err := fixture.repository.FindResumeProfile(ctx, fixture.job.ID, best.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile == nil || len(profile.Entries) == 0 || profile.Entries[0].ID != "E1" {
		t.Fatalf("expected the stored profile with assigned IDs, got %+v", profile)
	}
	for _, score := range scores {
		if score.Rating != domain.RatingNone && (len(score.EntryIDs) == 0 || score.EntryIDs[0] != "E1") {
			t.Fatalf("expected a rating above none to cite entry E1, got %+v", score)
		}
		if _, found := profile.Entry("E1"); !found {
			t.Fatal("expected the cited entry to exist in the profile")
		}
	}
	if scores[0].Name != "Go" || scores[1].Name != "Kubernetes" {
		t.Fatalf("expected scores in criteria order, got %q, %q", scores[0].Name, scores[1].Name)
	}

	// The stored score must match the domain scoring applied to the stored criterion scores.
	byCriterion := map[uuid.UUID]domain.Rating{}
	for _, score := range scores {
		byCriterion[score.CriterionID] = score.Rating
	}
	expected := domain.CalculateScoring(fixture.criteria, byCriterion)
	if *detail.Evaluation.OverallScore != expected.OverallScore || *detail.Evaluation.MeetsMandatory != expected.MeetsMandatory {
		t.Fatalf("stored scoring %v/%v does not match calculated %+v",
			*detail.Evaluation.OverallScore, *detail.Evaluation.MeetsMandatory, expected)
	}

	if _, err := fixture.repository.FindApplication(ctx, fixture.job.ID, uuid.New()); !errors.Is(err, domain.ErrApplicationNotFound) {
		t.Fatalf("expected ErrApplicationNotFound, got %v", err)
	}
}

func assertRankingOrder(t *testing.T, applications []domain.Application) {
	t.Helper()

	expected := append([]domain.Application(nil), applications...)
	sort.SliceStable(expected, func(i, j int) bool {
		a, b := expected[i].Evaluation, expected[j].Evaluation
		if *a.MeetsMandatory != *b.MeetsMandatory {
			return *a.MeetsMandatory
		}
		if *a.OverallScore != *b.OverallScore {
			return *a.OverallScore > *b.OverallScore
		}

		return expected[i].CreatedAt < expected[j].CreatedAt
	})

	for index := range applications {
		if applications[index].ID != expected[index].ID {
			t.Fatalf("ranking order is wrong at position %d", index)
		}
	}
}

func TestClaimingAndFailureLifecycle(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	application := fixture.apply(t, "claim@example.com", "resume")

	if err := fixture.repository.ClaimApplication(ctx, fixture.job.ID, application.ID); err != nil {
		t.Fatal(err)
	}
	if err := fixture.repository.ClaimApplication(ctx, fixture.job.ID, application.ID); !errors.Is(err, domain.ErrEvaluationInProgress) {
		t.Fatalf("expected ErrEvaluationInProgress, got %v", err)
	}

	claimed, err := fixture.repository.ClaimPendingApplications(ctx, fixture.job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 0 {
		t.Fatal("expected an application being evaluated not to be claimed again")
	}

	// An interrupted evaluation goes back to pending.
	if err := fixture.repository.ResetStaleEvaluations(ctx); err != nil {
		t.Fatal(err)
	}
	reset, _ := fixture.repository.FindApplication(ctx, fixture.job.ID, application.ID)
	if reset.Evaluation.Status != domain.EvaluationPending {
		t.Fatalf("expected pending after a reset, got %s", reset.Evaluation.Status)
	}

	if err := fixture.repository.FailEvaluation(ctx, application.ID, domain.EvaluationErrorRateLimited); err != nil {
		t.Fatal(err)
	}
	failed, _ := fixture.repository.FindApplication(ctx, fixture.job.ID, application.ID)
	if failed.Evaluation.Status != domain.EvaluationFailed || failed.Evaluation.ErrorCode != domain.EvaluationErrorRateLimited {
		t.Fatalf("expected a failed evaluation with its code, got %+v", failed.Evaluation)
	}

	claimed, err = fixture.repository.ClaimPendingApplications(ctx, fixture.job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 1 || claimed[0] != application.ID {
		t.Fatal("expected a failed application to be claimed again")
	}
	retrying, _ := fixture.repository.FindApplication(ctx, fixture.job.ID, application.ID)
	if retrying.Evaluation.ErrorCode != "" {
		t.Fatal("expected the failure code to be cleared when claimed again")
	}
}

func TestSaveEvaluationIsAtomic(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	application := fixture.apply(t, "atomic@example.com", "resume")

	// The second score points to a criterion that does not exist, so the
	// transaction must roll back, including the update of the application.
	err := fixture.repository.SaveEvaluation(ctx, &domain.CompletedEvaluation{
		ApplicationID:  application.ID,
		OverallScore:   90,
		MeetsMandatory: true,
		Summary:        "Should not be stored.",
		Model:          "test",
		Scores: []domain.NewCriterionScore{
			{CriterionID: fixture.criteria[0].ID, Rating: domain.RatingStrong, Evidence: "evidence", Reasoning: "reasoning"},
			{CriterionID: uuid.New(), Rating: domain.RatingStrong, Evidence: "evidence", Reasoning: "reasoning"},
		},
	})
	if err == nil {
		t.Fatal("expected the save to fail")
	}

	after, err := fixture.repository.FindApplication(ctx, fixture.job.ID, application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Evaluation.Status != domain.EvaluationPending || after.Evaluation.OverallScore != nil || after.Evaluation.Summary != "" {
		t.Fatalf("expected the application to stay untouched, got %+v", after.Evaluation)
	}

	scores, err := fixture.repository.ListCriterionScores(ctx, application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(scores) != 0 {
		t.Fatalf("expected no criterion scores to be stored, got %d", len(scores))
	}
}

func TestSaveEvaluationReplacesPreviousScores(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	application := fixture.apply(t, "again@example.com", "resume")

	save := func(rating domain.Rating, overall float64, summary string) {
		t.Helper()

		err := fixture.repository.SaveEvaluation(ctx, &domain.CompletedEvaluation{
			ApplicationID:  application.ID,
			OverallScore:   overall,
			MeetsMandatory: true,
			Summary:        summary,
			Model:          "test",
			Scores: []domain.NewCriterionScore{
				{CriterionID: fixture.criteria[0].ID, Rating: rating, Evidence: "evidence", Reasoning: "reasoning"},
				{CriterionID: fixture.criteria[1].ID, Rating: rating, Evidence: "evidence", Reasoning: "reasoning"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	save(domain.RatingWeak, 35, "First evaluation.")
	save(domain.RatingStrong, 100, "Second evaluation.")

	scores, err := fixture.repository.ListCriterionScores(ctx, application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(scores) != 2 || scores[0].Rating != domain.RatingStrong || scores[1].Rating != domain.RatingStrong {
		t.Fatalf("expected the scores to be replaced, got %+v", scores)
	}

	after, _ := fixture.repository.FindApplication(ctx, fixture.job.ID, application.ID)
	if after.Evaluation.Summary != "Second evaluation." || *after.Evaluation.OverallScore != 100 {
		t.Fatalf("expected the second evaluation to be stored, got %+v", after.Evaluation)
	}
	if after.Evaluation.Strengths == nil || after.Evaluation.Gaps == nil {
		t.Fatal("expected empty lists, not nil, for an evaluation without strengths and gaps")
	}
}

func TestCriterionScoresKeepCitedEntriesInferenceAndMonths(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	application := fixture.apply(t, "cited@example.com", "resume")
	months := 39

	err := fixture.repository.SaveEvaluation(ctx, &domain.CompletedEvaluation{
		ApplicationID:  application.ID,
		OverallScore:   70,
		MeetsMandatory: true,
		Model:          "test",
		Scores: []domain.NewCriterionScore{
			{
				CriterionID:    fixture.criteria[0].ID,
				Rating:         domain.RatingMedium,
				Evidence:       "3 years with Go",
				EntryIDs:       []string{"E1", "E3"},
				Inferred:       true,
				EvidenceMonths: &months,
				Reasoning:      "reasoning",
			},
			{
				CriterionID: fixture.criteria[1].ID,
				Rating:      domain.RatingNone,
				Reasoning:   "nothing found",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	scores, err := fixture.repository.ListCriterionScores(ctx, application.ID)
	if err != nil {
		t.Fatal(err)
	}

	cited, none := scores[0], scores[1]
	if cited.Rating != domain.RatingMedium || !cited.Inferred || len(cited.EntryIDs) != 2 || cited.EntryIDs[1] != "E3" {
		t.Fatalf("unexpected cited score: %+v", cited)
	}
	if cited.EvidenceMonths == nil || *cited.EvidenceMonths != 39 {
		t.Fatalf("expected 39 months, got %v", cited.EvidenceMonths)
	}
	if none.Rating != domain.RatingNone || none.Inferred || none.EvidenceMonths != nil {
		t.Fatalf("unexpected none score: %+v", none)
	}
	if none.EntryIDs == nil || len(none.EntryIDs) != 0 {
		t.Fatalf("expected an empty list of entries, got %v", none.EntryIDs)
	}
}

func TestResumeProfileIsStoredAndFound(t *testing.T) {
	fixture := newIntegrationFixture(t)
	ctx := context.Background()

	application := fixture.apply(t, "profile@example.com", "resume")

	before, err := fixture.repository.FindResumeProfile(ctx, fixture.job.ID, application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before != nil {
		t.Fatal("expected no profile before the resume is read")
	}

	profile := &domain.ResumeProfile{Entries: []domain.ProfileEntry{
		{
			ID:           "E1",
			Kind:         domain.EntryExperience,
			Title:        "Engineer",
			Organization: "Acme",
			Start:        "2024-01",
			Current:      true,
			Bullets:      []string{"Built APIs"},
			Technologies: []string{"Go", "Vue.js"},
		},
		{ID: "E2", Kind: domain.EntrySkills, Title: "Skills", Technologies: []string{"SQL"}},
	}}
	if err := fixture.repository.SaveResumeProfile(ctx, application.ID, profile, "test-extractor"); err != nil {
		t.Fatal(err)
	}

	found, err := fixture.repository.FindResumeProfile(ctx, fixture.job.ID, application.ID)
	if err != nil {
		t.Fatal(err)
	}
	if found == nil || len(found.Entries) != 2 {
		t.Fatalf("expected the stored profile, got %+v", found)
	}
	job := found.Entries[0]
	if job.ID != "E1" || job.Start != "2024-01" || !job.Current || len(job.Technologies) != 2 || job.Bullets[0] != "Built APIs" {
		t.Fatalf("unexpected entry: %+v", job)
	}

	replacement := &domain.ResumeProfile{Entries: []domain.ProfileEntry{{ID: "E1", Kind: domain.EntryOther, Title: "New"}}}
	if err := fixture.repository.SaveResumeProfile(ctx, application.ID, replacement, "test-extractor"); err != nil {
		t.Fatal(err)
	}
	replaced, _ := fixture.repository.FindResumeProfile(ctx, fixture.job.ID, application.ID)
	if len(replaced.Entries) != 1 || replaced.Entries[0].Title != "New" {
		t.Fatalf("expected the profile to be replaced, got %+v", replaced)
	}

	if _, err := fixture.repository.FindResumeProfile(ctx, fixture.job.ID, uuid.New()); !errors.Is(err, domain.ErrApplicationNotFound) {
		t.Fatalf("expected ErrApplicationNotFound, got %v", err)
	}
}
