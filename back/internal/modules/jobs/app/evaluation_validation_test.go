package app

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

var testToday = time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

func testCriteria() []domain.Criterion {
	return []domain.Criterion{
		{ID: uuid.New(), Classification: domain.ClassificationMandatory, Importance: 5},
		{ID: uuid.New(), Classification: domain.ClassificationDesirable, Importance: 1},
	}
}

// testProfile has two jobs that do not overlap (36 months each), and a skills entry.
func testProfile() domain.ResumeProfile {
	return domain.ResumeProfile{Entries: []domain.ProfileEntry{
		{ID: "E1", Kind: domain.EntryExperience, Title: "Engineer", Start: "2024-01", Current: true},
		{ID: "E2", Kind: domain.EntryExperience, Title: "Developer", Start: "2020-01", End: "2022-12"},
		{ID: "E3", Kind: domain.EntrySkills, Title: "Skills", Technologies: []string{"Go"}},
	}}
}

// resultWithRatings rates every criterion, citing E1 for the ones that are not none.
func resultWithRatings(criteria []domain.Criterion, ratings ...domain.Rating) *EvaluationResult {
	assessments := make([]CriterionAssessment, 0, len(criteria))
	for index, criterion := range criteria {
		assessment := CriterionAssessment{
			CriterionID: criterion.ID,
			Reasoning:   "justificativa",
			Rating:      ratings[index],
		}
		if ratings[index] != domain.RatingNone {
			assessment.Evidence = "fato do currículo"
			assessment.EntryIDs = []string{"E1"}
		}

		assessments = append(assessments, assessment)
	}

	return &EvaluationResult{
		Summary:   "Resumo.",
		Strengths: []string{"Forte"},
		Gaps:      []string{"Lacuna"},
		Criteria:  assessments,
		Model:     "test-model",
	}
}

func build(criteria []domain.Criterion, result *EvaluationResult) (*domain.CompletedEvaluation, error) {
	return buildEvaluation(uuid.New(), criteria, testProfile(), testToday, result)
}

func TestBuildEvaluationCalculatesScoring(t *testing.T) {
	criteria := testCriteria()
	applicationID := uuid.New()

	evaluation, err := buildEvaluation(
		applicationID,
		criteria,
		testProfile(),
		testToday,
		resultWithRatings(criteria, domain.RatingStrong, domain.RatingNone),
	)
	if err != nil {
		t.Fatal(err)
	}

	if evaluation.ApplicationID != applicationID || evaluation.Model != "test-model" {
		t.Fatal("expected the application and model to be preserved")
	}
	// (5*100 + 1*0) / 6 = 83.3
	if evaluation.OverallScore != 83.3 || !evaluation.MeetsMandatory {
		t.Fatalf("unexpected scoring: %v / %v", evaluation.OverallScore, evaluation.MeetsMandatory)
	}
	if len(evaluation.Scores) != len(criteria) {
		t.Fatalf("expected %d scores, got %d", len(criteria), len(evaluation.Scores))
	}
}

func TestBuildEvaluationWorksOutMonthsFromTheCitedJobs(t *testing.T) {
	criteria := testCriteria()
	result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
	result.Criteria[0].EntryIDs = []string{"E1", "E2"}
	result.Criteria[1].EntryIDs = []string{"E3"}

	evaluation, err := build(criteria, result)
	if err != nil {
		t.Fatal(err)
	}

	months := evaluation.Scores[0].EvidenceMonths
	if months == nil || *months != 72 {
		t.Fatalf("expected 72 months from the two jobs, got %v", months)
	}
	if evaluation.Scores[1].EvidenceMonths != nil {
		t.Fatal("expected no months when only a skills entry is cited")
	}
}

func TestBuildEvaluationCountsOverlappingJobsOnce(t *testing.T) {
	criteria := testCriteria()
	profile := domain.ResumeProfile{Entries: []domain.ProfileEntry{
		{ID: "E1", Kind: domain.EntryExperience, Start: "2020-01", End: "2020-12"},
		{ID: "E2", Kind: domain.EntryExperience, Start: "2020-07", End: "2021-06"},
	}}

	result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
	result.Criteria[0].EntryIDs = []string{"E1", "E2"}

	evaluation, err := buildEvaluation(uuid.New(), criteria, profile, testToday, result)
	if err != nil {
		t.Fatal(err)
	}

	if months := evaluation.Scores[0].EvidenceMonths; months == nil || *months != 18 {
		t.Fatalf("expected 18 months, got %v", months)
	}
}

func TestBuildEvaluationNoneCarriesNoEvidence(t *testing.T) {
	criteria := testCriteria()
	result := resultWithRatings(criteria, domain.RatingNone, domain.RatingNone)
	result.Criteria[0].Evidence = "something that should be dropped"
	result.Criteria[0].EntryIDs = []string{"E1"}
	result.Criteria[0].Inferred = true

	evaluation, err := build(criteria, result)
	if err != nil {
		t.Fatal(err)
	}

	score := evaluation.Scores[0]
	if score.Rating != domain.RatingNone || score.Evidence != "" || len(score.EntryIDs) != 0 || score.Inferred {
		t.Fatalf("expected none to be cleaned, got %+v", score)
	}
}

func TestBuildEvaluationLimitsInferredRatingToMedium(t *testing.T) {
	criteria := testCriteria()
	result := resultWithRatings(criteria, domain.RatingStrong, domain.RatingWeak)
	result.Criteria[0].Inferred = true
	result.Criteria[1].Inferred = true

	evaluation, err := build(criteria, result)
	if err != nil {
		t.Fatal(err)
	}

	if evaluation.Scores[0].Rating != domain.RatingMedium || !evaluation.Scores[0].Inferred {
		t.Fatalf("expected an inferred strong to become medium, got %+v", evaluation.Scores[0])
	}
	if evaluation.Scores[1].Rating != domain.RatingWeak {
		t.Fatal("expected an inferred weak to stay weak")
	}
}

func TestBuildEvaluationLowersRatingWithoutEvidenceText(t *testing.T) {
	criteria := testCriteria()
	result := resultWithRatings(criteria, domain.RatingStrong, domain.RatingWeak)
	result.Criteria[0].Evidence = "   "
	result.Criteria[1].Evidence = ""

	evaluation, err := build(criteria, result)
	if err != nil {
		t.Fatal(err)
	}

	if evaluation.Scores[0].Rating != domain.RatingWeak {
		t.Fatalf("expected strong without evidence to become weak, got %s", evaluation.Scores[0].Rating)
	}
	if evaluation.Scores[1].Rating != domain.RatingWeak {
		t.Fatal("expected weak to stay weak")
	}
}

func TestBuildEvaluationRejectsInvalidAnswers(t *testing.T) {
	tests := map[string]func(criteria []domain.Criterion) *EvaluationResult{
		"nil result": func([]domain.Criterion) *EvaluationResult {
			return nil
		},
		"missing criterion": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria = result.Criteria[:1]

			return result
		},
		"duplicated criterion": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[1].CriterionID = result.Criteria[0].CriterionID

			return result
		},
		"unknown criterion": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[1].CriterionID = uuid.New()

			return result
		},
		"extra criterion": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria = append(result.Criteria, CriterionAssessment{CriterionID: uuid.New()})

			return result
		},
		"unknown rating": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].Rating = "great"

			return result
		},
		"empty rating": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].Rating = ""

			return result
		},
		"rating without cited entries": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].EntryIDs = nil

			return result
		},
		"only blank entry IDs": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].EntryIDs = []string{"", "  "}

			return result
		},
		"cites an entry that does not exist": func(criteria []domain.Criterion) *EvaluationResult {
			result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
			result.Criteria[0].EntryIDs = []string{"E1", "E9"}

			return result
		},
	}

	for name, buildResult := range tests {
		t.Run(name, func(t *testing.T) {
			criteria := testCriteria()

			_, err := build(criteria, buildResult(criteria))
			if !errors.Is(err, ErrAIInvalidResponse) {
				t.Fatalf("expected ErrAIInvalidResponse, got %v", err)
			}
		})
	}
}

func TestBuildEvaluationCleansCitedEntries(t *testing.T) {
	criteria := testCriteria()
	profile := domain.ResumeProfile{}
	for _, id := range []string{"E1", "E2", "E3", "E4", "E5", "E6", "E7"} {
		profile.Entries = append(profile.Entries, domain.ProfileEntry{ID: id, Kind: domain.EntrySkills})
	}

	result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
	result.Criteria[0].EntryIDs = []string{" E1 ", "E1", "", "E2", "E3", "E4", "E5", "E6", "E7"}

	evaluation, err := buildEvaluation(uuid.New(), criteria, profile, testToday, result)
	if err != nil {
		t.Fatal(err)
	}

	ids := evaluation.Scores[0].EntryIDs
	if len(ids) != maxCitedEntries || ids[0] != "E1" || ids[1] != "E2" {
		t.Fatalf("expected %d distinct IDs starting with E1, E2, got %v", maxCitedEntries, ids)
	}
}

func TestBuildEvaluationTrimsTextsAndLists(t *testing.T) {
	criteria := testCriteria()
	result := resultWithRatings(criteria, domain.RatingMedium, domain.RatingMedium)
	result.Summary = strings.Repeat("a", maxSummaryLength+50)
	result.Criteria[0].Evidence = strings.Repeat("é", maxEvidenceLength+10)
	result.Strengths = []string{"1", "", "2", "3", "4", "5", "6", "7"}

	evaluation, err := build(criteria, result)
	if err != nil {
		t.Fatal(err)
	}

	if len([]rune(evaluation.Summary)) != maxSummaryLength {
		t.Fatal("expected the summary to be trimmed")
	}
	if len([]rune(evaluation.Scores[0].Evidence)) != maxEvidenceLength {
		t.Fatal("expected the evidence to be trimmed without breaking characters")
	}
	if len(evaluation.Strengths) != maxListItems {
		t.Fatalf("expected %d strengths without blanks, got %d", maxListItems, len(evaluation.Strengths))
	}
}
