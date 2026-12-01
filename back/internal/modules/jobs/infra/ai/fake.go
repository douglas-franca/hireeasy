package ai

import (
	"context"
	"hash/fnv"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const fakeModel = "fake"

var fakeRatings = []domain.Rating{
	domain.RatingNone,
	domain.RatingWeak,
	domain.RatingMedium,
	domain.RatingStrong,
}

// FakeEvaluator is a free evaluator for development and tests. It does not read
// the profile: ratings are derived from a hash of the entries' titles, so the
// same candidate always gets the same ratings while different ones rank differently.
type FakeEvaluator struct{}

func NewFakeEvaluator() *FakeEvaluator {
	return &FakeEvaluator{}
}

func (FakeEvaluator) Evaluate(
	_ context.Context,
	request jobsapp.EvaluationRequest,
) (*jobsapp.EvaluationResult, error) {
	hash := fnv.New32a()
	for _, entry := range request.Profile.Entries {
		_, _ = hash.Write([]byte(entry.Title + entry.Organization))
	}
	seed := hash.Sum32()

	assessments := make([]jobsapp.CriterionAssessment, 0, len(request.Criteria))
	for index, criterion := range request.Criteria {
		rating := fakeRatings[int((seed>>(uint(index%15)*2))%4)]

		assessment := jobsapp.CriterionAssessment{
			CriterionID: criterion.ID,
			Reasoning:   "[simulado] Nota gerada pelo avaliador de teste.",
			Rating:      rating,
		}
		if rating != domain.RatingNone && len(request.Profile.Entries) > 0 {
			assessment.Evidence = "[fato simulado]"
			assessment.EntryIDs = []string{request.Profile.Entries[0].ID}
		}

		assessments = append(assessments, assessment)
	}

	return &jobsapp.EvaluationResult{
		Summary:   "[avaliação simulada] Nenhuma IA foi consultada.",
		Strengths: []string{"[simulado] Ponto forte de exemplo"},
		Gaps:      []string{"[simulado] Lacuna de exemplo"},
		Criteria:  assessments,
		Model:     fakeModel,
	}, nil
}
