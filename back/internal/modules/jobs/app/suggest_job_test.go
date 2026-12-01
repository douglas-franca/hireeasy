package app

import (
	"context"
	"errors"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

type stubDrafter struct {
	calls    int
	briefing string
	fn       func(call int) (*JobSuggestion, error)
}

func (d *stubDrafter) SuggestJob(_ context.Context, briefing string) (*JobSuggestion, error) {
	d.calls++
	d.briefing = briefing

	return d.fn(d.calls)
}

func newDrafter(fn func(call int) (*JobSuggestion, error)) *stubDrafter {
	return &stubDrafter{fn: fn}
}

func executeSuggestion(drafter *stubDrafter, access CompanyAccess) (*JobSuggestion, error) {
	return NewSuggestJob(access, drafter).Execute(
		context.Background(),
		uuid.New(),
		uuid.New(),
		"  dev backend pleno com Go e 3 anos de experiência  ",
	)
}

func TestSuggestJobReturnsNormalizedSuggestionWithCodeWarnings(t *testing.T) {
	drafter := newDrafter(func(int) (*JobSuggestion, error) {
		suggestion := goodSuggestion()
		suggestion.Warnings = []SuggestionWarning{{Type: WarningVagueCriterion, Message: "Proativo não é verificável."}}
		for index := range suggestion.Criteria {
			suggestion.Criteria[index].Classification = domain.ClassificationMandatory
		}
		suggestion.Criteria = append(suggestion.Criteria, SuggestedCriterion{
			Name:           "Git",
			Description:    "Uso de Git.",
			Classification: domain.ClassificationMandatory,
			Importance:     1,
		})

		return suggestion, nil
	})

	suggestion, err := executeSuggestion(drafter, fakeAccess{})
	if err != nil {
		t.Fatal(err)
	}

	if drafter.briefing != "dev backend pleno com Go e 3 anos de experiência" {
		t.Fatalf("expected the briefing to be trimmed, got %q", drafter.briefing)
	}
	if len(suggestion.Criteria) != 4 {
		t.Fatalf("expected 4 criteria, got %d", len(suggestion.Criteria))
	}
	if !hasWarning(suggestion, WarningVagueCriterion) || !hasWarning(suggestion, WarningTooManyMandatory) {
		t.Fatalf("expected the AI warning and the code warning, got %v", warningTypes(suggestion))
	}
}

func TestSuggestJobRejectsNonMemberWithoutCallingTheAI(t *testing.T) {
	denied := errors.New("not a member")
	drafter := newDrafter(func(int) (*JobSuggestion, error) {
		return goodSuggestion(), nil
	})

	_, err := executeSuggestion(drafter, fakeAccess{err: denied})
	if !errors.Is(err, denied) {
		t.Fatalf("expected the access error, got %v", err)
	}
	if drafter.calls != 0 {
		t.Fatal("expected the AI not to be called")
	}
}

func TestSuggestJobRejectsABriefingThatIsTooShortOnceTrimmed(t *testing.T) {
	briefings := map[string]string{
		"empty":       "",
		"only spaces": "                              ",
		"padded":      "   dev backend    \n\t   ",
	}

	for name, briefing := range briefings {
		t.Run(name, func(t *testing.T) {
			drafter := newDrafter(func(int) (*JobSuggestion, error) {
				return goodSuggestion(), nil
			})

			_, err := NewSuggestJob(fakeAccess{}, drafter).Execute(context.Background(), uuid.New(), uuid.New(), briefing)
			if !errors.Is(err, domain.ErrInvalidBriefing) {
				t.Fatalf("expected ErrInvalidBriefing, got %v", err)
			}
			if drafter.calls != 0 {
				t.Fatal("expected the AI not to be called")
			}
		})
	}
}

func TestSuggestJobRetriesAnInvalidAnswerOnce(t *testing.T) {
	drafter := newDrafter(func(call int) (*JobSuggestion, error) {
		if call == 1 {
			return nil, ErrAIInvalidResponse
		}

		return goodSuggestion(), nil
	})

	if _, err := executeSuggestion(drafter, fakeAccess{}); err != nil {
		t.Fatal(err)
	}
	if drafter.calls != 2 {
		t.Fatalf("expected 2 calls, got %d", drafter.calls)
	}
}

func TestSuggestJobRetriesWhenTheSuggestionFailsValidation(t *testing.T) {
	drafter := newDrafter(func(call int) (*JobSuggestion, error) {
		suggestion := goodSuggestion()
		if call == 1 {
			suggestion.Criteria = nil
		}

		return suggestion, nil
	})

	if _, err := executeSuggestion(drafter, fakeAccess{}); err != nil {
		t.Fatal(err)
	}
	if drafter.calls != 2 {
		t.Fatalf("expected 2 calls, got %d", drafter.calls)
	}
}

func TestSuggestJobReportsUnavailableAfterRepeatedInvalidAnswers(t *testing.T) {
	drafter := newDrafter(func(int) (*JobSuggestion, error) {
		return nil, ErrAIInvalidResponse
	})

	_, err := executeSuggestion(drafter, fakeAccess{})
	if !errors.Is(err, domain.ErrAIUnavailable) {
		t.Fatalf("expected ErrAIUnavailable, got %v", err)
	}
	if drafter.calls != invalidResponseAttempts {
		t.Fatalf("expected %d calls, got %d", invalidResponseAttempts, drafter.calls)
	}
}

func TestSuggestJobMapsProviderFailuresWithoutRetrying(t *testing.T) {
	tests := map[string]struct {
		provider error
		expected error
	}{
		"rate limit":  {provider: ErrAIRateLimited, expected: domain.ErrAIRateLimited},
		"unavailable": {provider: ErrAIUnavailable, expected: domain.ErrAIUnavailable},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			drafter := newDrafter(func(int) (*JobSuggestion, error) {
				return nil, test.provider
			})

			_, err := executeSuggestion(drafter, fakeAccess{})
			if !errors.Is(err, test.expected) {
				t.Fatalf("expected %v, got %v", test.expected, err)
			}
			if drafter.calls != 1 {
				t.Fatalf("expected a single call, got %d", drafter.calls)
			}
		})
	}
}

func TestSuggestJobPassesUnknownErrorsThrough(t *testing.T) {
	unexpected := errors.New("something else")
	drafter := newDrafter(func(int) (*JobSuggestion, error) {
		return nil, unexpected
	})

	_, err := executeSuggestion(drafter, fakeAccess{})
	if !errors.Is(err, unexpected) {
		t.Fatalf("expected the original error, got %v", err)
	}
}
