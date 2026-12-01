package ai

import (
	"context"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

func TestFakeEvaluatorRatesEveryCriterionAndCitesEntriesThatExist(t *testing.T) {
	request := testRequest()
	for range 12 {
		request.Criteria = append(request.Criteria, domain.Criterion{ID: uuid.New()})
	}

	result, err := NewFakeEvaluator().Evaluate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Criteria) != len(request.Criteria) {
		t.Fatalf("expected %d assessments, got %d", len(request.Criteria), len(result.Criteria))
	}

	for index, assessment := range result.Criteria {
		if assessment.CriterionID != request.Criteria[index].ID {
			t.Fatal("expected assessments in the order of the criteria")
		}
		if !assessment.Rating.Valid() {
			t.Fatalf("rating %q is not valid", assessment.Rating)
		}

		if assessment.Rating == domain.RatingNone {
			if len(assessment.EntryIDs) != 0 || assessment.Evidence != "" {
				t.Fatal("expected none to carry no evidence")
			}

			continue
		}

		if assessment.Evidence == "" || len(assessment.EntryIDs) == 0 {
			t.Fatal("expected evidence and cited entries for a rating above none")
		}
		for _, id := range assessment.EntryIDs {
			if _, found := request.Profile.Entry(id); !found {
				t.Fatalf("cited entry %q is not in the profile", id)
			}
		}
	}
}

func TestFakeExtractorBuildsAProfileWithoutPersonalData(t *testing.T) {
	result, err := NewFakeExtractor().Extract(context.Background(), []byte("%PDF-1.7 resume"))
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Entries) == 0 || result.Model == "" {
		t.Fatalf("expected entries and a model, got %+v", result)
	}

	kinds := map[domain.EntryKind]bool{}
	for _, entry := range result.Entries {
		kinds[entry.Kind] = true
	}
	if !kinds[domain.EntryExperience] || !kinds[domain.EntrySkills] {
		t.Fatalf("expected a job and a skills entry, got %v", kinds)
	}
}

func TestFakeExtractorIsDeterministicPerResume(t *testing.T) {
	first, _ := NewFakeExtractor().Extract(context.Background(), []byte("%PDF-1.7 one"))
	again, _ := NewFakeExtractor().Extract(context.Background(), []byte("%PDF-1.7 one"))
	other, _ := NewFakeExtractor().Extract(context.Background(), []byte("%PDF-1.7 two"))

	if first.Entries[0].Title != again.Entries[0].Title {
		t.Fatal("expected the same resume to give the same profile")
	}
	if first.Entries[0].Title == other.Entries[0].Title {
		t.Fatal("expected different resumes to give different profiles")
	}
}

func TestFakeJobDrafterDraftsFromTheBriefing(t *testing.T) {
	suggestion, err := NewFakeJobDrafter().SuggestJob(
		context.Background(),
		"desenvolvedor backend pleno com Go e três anos de experiência em APIs",
	)
	if err != nil {
		t.Fatal(err)
	}

	if suggestion.Job.Name != "desenvolvedor backend pleno com Go e" {
		t.Fatalf("expected the first words as the title, got %q", suggestion.Job.Name)
	}
	if suggestion.Job.Description == "" || len(suggestion.Job.Responsibilities) == 0 {
		t.Fatal("expected a description and responsibilities")
	}

	importances := map[int]bool{}
	mandatory := 0
	for _, criterion := range suggestion.Criteria {
		importances[criterion.Importance] = true
		if criterion.Description == "" {
			t.Fatal("expected every criterion to have a description")
		}
		if criterion.Classification == domain.ClassificationMandatory {
			mandatory++
		}
	}
	if len(suggestion.Criteria) < 3 || len(importances) < 2 || mandatory == 0 || mandatory > 3 {
		t.Fatalf("expected a usable set of criteria, got %+v", suggestion.Criteria)
	}
}

func TestFakeEvaluatorIsDeterministicPerProfile(t *testing.T) {
	request := testRequest()

	first, _ := NewFakeEvaluator().Evaluate(context.Background(), request)
	second, _ := NewFakeEvaluator().Evaluate(context.Background(), request)

	if first.Criteria[0].Rating != second.Criteria[0].Rating {
		t.Fatal("expected the same profile to get the same ratings")
	}
}
