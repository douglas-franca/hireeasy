package app

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

func goodSuggestion() *JobSuggestion {
	return &JobSuggestion{
		Job: SuggestedJob{
			Name:             "Desenvolvedor Backend",
			Description:      "Vaga para construir APIs.",
			Responsibilities: []string{"Desenvolver APIs"},
			Seniority:        domain.SeniorityMid,
		},
		Criteria: []SuggestedCriterion{
			{Name: "Go", Description: "2+ anos com Go.", Classification: domain.ClassificationMandatory, Importance: 5},
			{Name: "SQL", Description: "Modelagem em Postgres.", Classification: domain.ClassificationDesirable, Importance: 3},
			{Name: "Docker", Description: "Uso de contêineres.", Classification: domain.ClassificationDesirable, Importance: 2},
		},
		Assumptions: []string{"Assumi senioridade pleno."},
	}
}

func warningTypes(suggestion *JobSuggestion) []WarningType {
	types := make([]WarningType, 0, len(suggestion.Warnings))
	for _, warning := range suggestion.Warnings {
		types = append(types, warning.Type)
	}

	return types
}

func hasWarning(suggestion *JobSuggestion, expected WarningType) bool {
	for _, warningType := range warningTypes(suggestion) {
		if warningType == expected {
			return true
		}
	}

	return false
}

func TestNormalizeSuggestionKeepsAGoodSuggestion(t *testing.T) {
	raw := goodSuggestion()
	raw.Job.Name = "  Desenvolvedor Backend  "

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}

	if suggestion.Job.Name != "Desenvolvedor Backend" || suggestion.Job.Seniority != domain.SeniorityMid {
		t.Fatalf("unexpected job: %+v", suggestion.Job)
	}
	if len(suggestion.Criteria) != 3 || len(suggestion.Assumptions) != 1 {
		t.Fatal("expected the criteria and assumptions to be kept")
	}
}

func TestNormalizeSuggestionRejectsInvalidSuggestions(t *testing.T) {
	tests := map[string]func(s *JobSuggestion) *JobSuggestion{
		"nil": func(*JobSuggestion) *JobSuggestion {
			return nil
		},
		"job without name": func(s *JobSuggestion) *JobSuggestion {
			s.Job.Name = "   "
			return s
		},
		"job without description": func(s *JobSuggestion) *JobSuggestion {
			s.Job.Description = ""
			return s
		},
		"no criteria": func(s *JobSuggestion) *JobSuggestion {
			s.Criteria = nil
			return s
		},
		"criterion without name": func(s *JobSuggestion) *JobSuggestion {
			s.Criteria[0].Name = ""
			return s
		},
		"criterion without description": func(s *JobSuggestion) *JobSuggestion {
			s.Criteria[0].Description = " "
			return s
		},
		"unknown classification": func(s *JobSuggestion) *JobSuggestion {
			s.Criteria[0].Classification = "required"
			return s
		},
	}

	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := normalizeSuggestion(build(goodSuggestion()))
			if !errors.Is(err, ErrAIInvalidResponse) {
				t.Fatalf("expected ErrAIInvalidResponse, got %v", err)
			}
		})
	}
}

func TestNormalizeSuggestionClampsImportance(t *testing.T) {
	raw := goodSuggestion()
	raw.Criteria[0].Importance = 9
	raw.Criteria[1].Importance = 0
	raw.Criteria[2].Importance = -3

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}

	for index, expected := range []int{5, 1, 1} {
		if suggestion.Criteria[index].Importance != expected {
			t.Errorf("criterion %d: expected importance %d, got %d", index, expected, suggestion.Criteria[index].Importance)
		}
	}
}

func TestNormalizeSuggestionDropsUnknownSeniority(t *testing.T) {
	raw := goodSuggestion()
	raw.Job.Seniority = "wizard"

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}
	if suggestion.Job.Seniority != "" {
		t.Fatalf("expected an empty seniority, got %q", suggestion.Job.Seniority)
	}
}

func TestNormalizeSuggestionDropsRepeatedCriteria(t *testing.T) {
	raw := goodSuggestion()
	raw.Criteria = append(raw.Criteria, SuggestedCriterion{
		Name:           "  go ",
		Description:    "Outra descrição.",
		Classification: domain.ClassificationDesirable,
		Importance:     1,
	})

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}

	if len(suggestion.Criteria) != 3 {
		t.Fatalf("expected the repeated criterion to be dropped, got %d", len(suggestion.Criteria))
	}
	if suggestion.Criteria[0].Description != "2+ anos com Go." {
		t.Fatal("expected the first of the repeated criteria to be kept")
	}
}

func TestNormalizeSuggestionTrimsListsAndTexts(t *testing.T) {
	raw := goodSuggestion()
	raw.Job.Description = strings.Repeat("é", maxSuggestedDescriptionLength+20)
	raw.Job.Responsibilities = []string{"", " a "}
	for index := range 12 {
		raw.Job.Responsibilities = append(raw.Job.Responsibilities, fmt.Sprintf("responsabilidade %d", index))
	}
	for index := range 12 {
		raw.Criteria = append(raw.Criteria, SuggestedCriterion{
			Name:           fmt.Sprintf("Critério %d", index),
			Description:    "descrição",
			Classification: domain.ClassificationDesirable,
			Importance:     2,
		})
	}

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}

	if len([]rune(suggestion.Job.Description)) != maxSuggestedDescriptionLength {
		t.Fatal("expected the description to be trimmed without breaking characters")
	}
	if len(suggestion.Job.Responsibilities) != maxSuggestedResponsibilities || suggestion.Job.Responsibilities[0] != "a" {
		t.Fatalf("unexpected responsibilities: %v", suggestion.Job.Responsibilities)
	}
	if len(suggestion.Criteria) != maxSuggestedCriteria {
		t.Fatalf("expected %d criteria, got %d", maxSuggestedCriteria, len(suggestion.Criteria))
	}
}

func TestNormalizeSuggestionOnlyKeepsWarningsTheAICanReport(t *testing.T) {
	raw := goodSuggestion()
	raw.Warnings = []SuggestionWarning{
		{Type: WarningDiscriminatory, Message: "Pediu idade máxima."},
		{Type: WarningVagueCriterion, Message: "Proativo."},
		{Type: WarningTooManyMandatory, Message: "Tentou imitar um aviso do código."},
		{Type: "invented", Message: "Tipo desconhecido."},
		{Type: WarningOther, Message: "   "},
	}

	suggestion, err := normalizeSuggestion(raw)
	if err != nil {
		t.Fatal(err)
	}

	expected := []WarningType{WarningDiscriminatory, WarningVagueCriterion, WarningOther, WarningOther}
	got := warningTypes(suggestion)
	if len(got) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
	for index := range expected {
		if got[index] != expected[index] {
			t.Fatalf("expected %v, got %v", expected, got)
		}
	}
}

func TestLintSuggestionWarnsAboutTooManyMandatoryCriteria(t *testing.T) {
	suggestion := goodSuggestion()
	for index := range suggestion.Criteria {
		suggestion.Criteria[index].Classification = domain.ClassificationMandatory
	}

	lintSuggestion(suggestion)
	if hasWarning(suggestion, WarningTooManyMandatory) {
		t.Fatal("expected no warning for exactly 3 mandatory criteria")
	}

	suggestion.Criteria = append(suggestion.Criteria, SuggestedCriterion{
		Name:           "Git",
		Description:    "Uso de Git.",
		Classification: domain.ClassificationMandatory,
		Importance:     1,
	})

	lintSuggestion(suggestion)
	if !hasWarning(suggestion, WarningTooManyMandatory) {
		t.Fatal("expected a warning for 4 mandatory criteria")
	}
}

func TestLintSuggestionWarnsAboutFewCriteria(t *testing.T) {
	suggestion := goodSuggestion()
	suggestion.Criteria = suggestion.Criteria[:2]

	lintSuggestion(suggestion)
	if !hasWarning(suggestion, WarningFewCriteria) {
		t.Fatal("expected a warning for 2 criteria")
	}

	complete := goodSuggestion()
	lintSuggestion(complete)
	if hasWarning(complete, WarningFewCriteria) {
		t.Fatal("expected no warning for 3 criteria")
	}
}

func TestLintSuggestionWarnsAboutUniformImportance(t *testing.T) {
	uniform := goodSuggestion()
	for index := range uniform.Criteria {
		uniform.Criteria[index].Importance = 5
	}

	lintSuggestion(uniform)
	if !hasWarning(uniform, WarningUniformImportance) {
		t.Fatal("expected a warning when every criterion has the same importance")
	}

	varied := goodSuggestion()
	lintSuggestion(varied)
	if hasWarning(varied, WarningUniformImportance) {
		t.Fatal("expected no warning when the importance varies")
	}

	single := goodSuggestion()
	single.Criteria = single.Criteria[:1]
	lintSuggestion(single)
	if hasWarning(single, WarningUniformImportance) {
		t.Fatal("expected no uniform warning for a single criterion")
	}
}

func TestLintSuggestionKeepsTheWarningsOfTheAI(t *testing.T) {
	suggestion := goodSuggestion()
	suggestion.Warnings = []SuggestionWarning{{Type: WarningVagueCriterion, Message: "Proativo."}}
	suggestion.Criteria[0].Importance = 3

	for index := range suggestion.Criteria {
		suggestion.Criteria[index].Importance = 3
	}

	lintSuggestion(suggestion)

	types := warningTypes(suggestion)
	if types[0] != WarningVagueCriterion || !hasWarning(suggestion, WarningUniformImportance) {
		t.Fatalf("expected the AI warning first, then the code warning, got %v", types)
	}
}
