package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

const (
	maxSummaryLength   = 1000
	maxEvidenceLength  = 500
	maxReasoningLength = 1000
	maxListItemLength  = 300
	maxListItems       = 5
	maxCitedEntries    = 5

	// maxInferredRating is the best rating a criterion can get when it relies on
	// something the resume does not state but that follows from a technology it names.
	maxInferredRating = domain.RatingMedium
	// maxRatingWithoutEvidence is the best rating a criterion can get when the
	// AI cites entries but writes no evidence for them.
	maxRatingWithoutEvidence = domain.RatingWeak
)

// buildEvaluation checks an evaluator's answer against the profile it was given
// and turns it into the evaluation to store. Anything structurally wrong is
// rejected with ErrAIInvalidResponse; softer problems are corrected:
//
//   - a rating other than none must cite at least one entry of the profile, and
//     every cited entry must exist, so evidence can always be traced;
//   - none carries no evidence and no entries;
//   - an inferred rating is limited to medium;
//   - a rating above weak without any evidence text is lowered to weak;
//   - texts and lists are trimmed to a maximum size.
//
// The months covered by the cited jobs are worked out here from their dates and
// not by the AI.
func buildEvaluation(
	applicationID uuid.UUID,
	criteria []domain.Criterion,
	profile domain.ResumeProfile,
	today time.Time,
	result *EvaluationResult,
) (*domain.CompletedEvaluation, error) {
	if result == nil {
		return nil, fmt.Errorf("%w: empty result", ErrAIInvalidResponse)
	}

	assessments := make(map[uuid.UUID]CriterionAssessment, len(result.Criteria))
	for _, assessment := range result.Criteria {
		if _, duplicated := assessments[assessment.CriterionID]; duplicated {
			return nil, fmt.Errorf("%w: duplicated criterion", ErrAIInvalidResponse)
		}
		assessments[assessment.CriterionID] = assessment
	}

	if len(assessments) != len(criteria) {
		return nil, fmt.Errorf("%w: expected %d criteria, got %d", ErrAIInvalidResponse, len(criteria), len(assessments))
	}

	ratings := make(map[uuid.UUID]domain.Rating, len(criteria))
	scores := make([]domain.NewCriterionScore, 0, len(criteria))

	for _, criterion := range criteria {
		assessment, found := assessments[criterion.ID]
		if !found {
			return nil, fmt.Errorf("%w: unknown criterion", ErrAIInvalidResponse)
		}

		score, err := buildCriterionScore(criterion.ID, profile, today, assessment)
		if err != nil {
			return nil, err
		}

		ratings[criterion.ID] = score.Rating
		scores = append(scores, *score)
	}

	scoring := domain.CalculateScoring(criteria, ratings)

	return &domain.CompletedEvaluation{
		ApplicationID:  applicationID,
		OverallScore:   scoring.OverallScore,
		MeetsMandatory: scoring.MeetsMandatory,
		Summary:        truncate(result.Summary, maxSummaryLength),
		Strengths:      cleanList(result.Strengths),
		Gaps:           cleanList(result.Gaps),
		Model:          result.Model,
		Scores:         scores,
	}, nil
}

func buildCriterionScore(
	criterionID uuid.UUID,
	profile domain.ResumeProfile,
	today time.Time,
	assessment CriterionAssessment,
) (*domain.NewCriterionScore, error) {
	if !assessment.Rating.Valid() {
		return nil, fmt.Errorf("%w: unknown rating", ErrAIInvalidResponse)
	}

	reasoning := truncate(assessment.Reasoning, maxReasoningLength)

	if assessment.Rating == domain.RatingNone {
		return &domain.NewCriterionScore{
			CriterionID: criterionID,
			Rating:      domain.RatingNone,
			Reasoning:   reasoning,
		}, nil
	}

	entries, err := citedEntries(profile, assessment.EntryIDs)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("%w: rating without cited entries", ErrAIInvalidResponse)
	}

	evidence := truncate(assessment.Evidence, maxEvidenceLength)

	rating := assessment.Rating
	if assessment.Inferred {
		rating = rating.CapAt(maxInferredRating)
	}
	if evidence == "" {
		rating = rating.CapAt(maxRatingWithoutEvidence)
	}

	entryIDs := make([]string, 0, len(entries))
	for _, entry := range entries {
		entryIDs = append(entryIDs, entry.ID)
	}

	return &domain.NewCriterionScore{
		CriterionID:    criterionID,
		Rating:         rating,
		Evidence:       evidence,
		EntryIDs:       entryIDs,
		Inferred:       assessment.Inferred,
		EvidenceMonths: evidenceMonths(entries, today),
		Reasoning:      reasoning,
	}, nil
}

// citedEntries returns the entries behind the given IDs, without repeats. An ID
// that is not in the profile makes the whole answer invalid.
func citedEntries(profile domain.ResumeProfile, ids []string) ([]domain.ProfileEntry, error) {
	entries := make([]domain.ProfileEntry, 0, len(ids))
	seen := make(map[string]bool, len(ids))

	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true

		entry, found := profile.Entry(id)
		if !found {
			return nil, fmt.Errorf("%w: cited an entry that does not exist", ErrAIInvalidResponse)
		}

		entries = append(entries, entry)
		if len(entries) == maxCitedEntries {
			break
		}
	}

	return entries, nil
}

// evidenceMonths is how long the cited jobs cover together, counting overlapping
// jobs once. It is nil when no cited job has usable dates.
func evidenceMonths(entries []domain.ProfileEntry, today time.Time) *int {
	jobs := make([]domain.ProfileEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Kind == domain.EntryExperience {
			jobs = append(jobs, entry)
		}
	}

	months := domain.MergedMonths(jobs, today)
	if months == 0 {
		return nil
	}

	return &months
}

func truncate(text string, maxLength int) string {
	text = strings.TrimSpace(text)

	runes := []rune(text)
	if len(runes) <= maxLength {
		return text
	}

	return string(runes[:maxLength])
}

func cleanList(items []string) []string {
	return cleanItems(items, maxListItems, maxListItemLength)
}

// cleanItems trims every item, drops the empty ones and keeps at most maxItems.
func cleanItems(items []string, maxItems int, maxLength int) []string {
	cleaned := make([]string, 0, len(items))

	for _, item := range items {
		item = truncate(item, maxLength)
		if item == "" {
			continue
		}

		cleaned = append(cleaned, item)
		if len(cleaned) == maxItems {
			break
		}
	}

	return cleaned
}
