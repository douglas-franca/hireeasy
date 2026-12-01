package app

import (
	"fmt"
	"strings"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const (
	maxSuggestedNameLength        = 255
	maxSuggestedDescriptionLength = 2000
	maxSuggestedCriterionLength   = 600
	maxSuggestedItemLength        = 300
	maxSuggestedResponsibilities  = 8
	maxSuggestedCriteria          = 8
	maxSuggestedAssumptions       = 5
	maxSuggestedWarnings          = 8

	minCriterionImportance = 1
	maxCriterionImportance = 5

	// Product guidelines for good criteria. They are enforced here, in code, and
	// not only requested in the prompt.
	minRecommendedCriteria = 3
	maxRecommendedRequired = 3
)

// normalizeSuggestion checks the answer of a job drafter and returns the
// suggestion to show. Anything structurally wrong is rejected with
// ErrAIInvalidResponse; softer problems are corrected:
//
//   - importance outside 1 to 5 is moved to the nearest limit;
//   - an unknown seniority becomes empty;
//   - criteria with a repeated name are dropped;
//   - texts and lists are trimmed to a maximum size.
func normalizeSuggestion(raw *JobSuggestion) (*JobSuggestion, error) {
	if raw == nil {
		return nil, fmt.Errorf("%w: empty suggestion", ErrAIInvalidResponse)
	}

	name := truncate(raw.Job.Name, maxSuggestedNameLength)
	description := truncate(raw.Job.Description, maxSuggestedDescriptionLength)
	if name == "" || description == "" {
		return nil, fmt.Errorf("%w: job without name or description", ErrAIInvalidResponse)
	}

	criteria, err := normalizeCriteria(raw.Criteria)
	if err != nil {
		return nil, err
	}

	return &JobSuggestion{
		Job: SuggestedJob{
			Name:             name,
			Description:      description,
			Responsibilities: cleanItems(raw.Job.Responsibilities, maxSuggestedResponsibilities, maxSuggestedItemLength),
			Seniority:        knownSeniority(raw.Job.Seniority),
		},
		Criteria:    criteria,
		Assumptions: cleanItems(raw.Assumptions, maxSuggestedAssumptions, maxSuggestedItemLength),
		Warnings:    cleanWarnings(raw.Warnings),
	}, nil
}

func normalizeCriteria(raw []SuggestedCriterion) ([]SuggestedCriterion, error) {
	seen := make(map[string]bool, len(raw))
	criteria := make([]SuggestedCriterion, 0, len(raw))

	for _, item := range raw {
		name := truncate(item.Name, maxSuggestedNameLength)
		description := truncate(item.Description, maxSuggestedCriterionLength)
		if name == "" || description == "" {
			return nil, fmt.Errorf("%w: criterion without name or description", ErrAIInvalidResponse)
		}
		if item.Classification != domain.ClassificationMandatory && item.Classification != domain.ClassificationDesirable {
			return nil, fmt.Errorf("%w: unknown classification", ErrAIInvalidResponse)
		}

		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true

		criteria = append(criteria, SuggestedCriterion{
			Name:           name,
			Description:    description,
			Classification: item.Classification,
			Importance:     clampImportance(item.Importance),
		})
		if len(criteria) == maxSuggestedCriteria {
			break
		}
	}

	if len(criteria) == 0 {
		return nil, fmt.Errorf("%w: no criteria", ErrAIInvalidResponse)
	}

	return criteria, nil
}

// lintSuggestion adds the warnings that can be worked out from the criteria
// alone. They are added in code so they never depend on the AI noticing them.
func lintSuggestion(suggestion *JobSuggestion) {
	required := 0
	for _, criterion := range suggestion.Criteria {
		if criterion.Classification == domain.ClassificationMandatory {
			required++
		}
	}

	if required > maxRecommendedRequired {
		suggestion.Warnings = append(suggestion.Warnings, SuggestionWarning{
			Type: WarningTooManyMandatory,
			Message: fmt.Sprintf(
				"Há %d critérios obrigatórios. Muitos obrigatórios eliminam candidatos bons; deixe como obrigatório só o que é realmente eliminatório.",
				required,
			),
		})
	}

	if len(suggestion.Criteria) < minRecommendedCriteria {
		suggestion.Warnings = append(suggestion.Warnings, SuggestionWarning{
			Type:    WarningFewCriteria,
			Message: "Poucos critérios deixam a avaliação dos currículos imprecisa. Considere adicionar mais.",
		})
	}

	if hasUniformImportance(suggestion.Criteria) {
		suggestion.Warnings = append(suggestion.Warnings, SuggestionWarning{
			Type:    WarningUniformImportance,
			Message: "Todos os critérios têm a mesma importância, então o ranking não diferencia o que mais pesa. Ajuste a importância de cada um.",
		})
	}
}

func hasUniformImportance(criteria []SuggestedCriterion) bool {
	if len(criteria) < 2 {
		return false
	}

	for _, criterion := range criteria[1:] {
		if criterion.Importance != criteria[0].Importance {
			return false
		}
	}

	return true
}

func clampImportance(importance int) int {
	return min(max(importance, minCriterionImportance), maxCriterionImportance)
}

func knownSeniority(seniority domain.Seniority) domain.Seniority {
	switch seniority {
	case domain.SeniorityIntern, domain.SeniorityJunior, domain.SeniorityMid, domain.SenioritySenior:
		return seniority
	default:
		return ""
	}
}

func cleanWarnings(raw []SuggestionWarning) []SuggestionWarning {
	warnings := make([]SuggestionWarning, 0, len(raw))

	for _, warning := range raw {
		message := truncate(warning.Message, maxSuggestedItemLength)
		if message == "" {
			continue
		}

		warnings = append(warnings, SuggestionWarning{
			Type:    knownWarningType(warning.Type),
			Message: message,
		})
		if len(warnings) == maxSuggestedWarnings {
			break
		}
	}

	return warnings
}

// knownWarningType accepts only the types the AI may report; anything else
// becomes WarningOther. The structural types are added by lintSuggestion.
func knownWarningType(warningType WarningType) WarningType {
	switch warningType {
	case WarningVagueCriterion, WarningDiscriminatory:
		return warningType
	default:
		return WarningOther
	}
}
