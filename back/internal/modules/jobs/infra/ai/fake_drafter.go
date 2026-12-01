package ai

import (
	"context"
	"strings"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

const fakeTitleWords = 6

// FakeJobDrafter is a free job drafter for development and tests. It does not
// read the briefing beyond using its first words as the job title.
type FakeJobDrafter struct{}

func NewFakeJobDrafter() *FakeJobDrafter {
	return &FakeJobDrafter{}
}

func (FakeJobDrafter) SuggestJob(_ context.Context, briefing string) (*jobsapp.JobSuggestion, error) {
	words := strings.Fields(briefing)
	if len(words) > fakeTitleWords {
		words = words[:fakeTitleWords]
	}

	return &jobsapp.JobSuggestion{
		Job: jobsapp.SuggestedJob{
			Name:        strings.Join(words, " "),
			Description: "[simulado] Descrição de exemplo gerada sem consultar nenhuma IA.",
			Responsibilities: []string{
				"[simulado] Desenvolver as entregas da área",
				"[simulado] Acompanhar a qualidade do que foi entregue",
			},
			Seniority: domain.SeniorityMid,
		},
		Criteria: []jobsapp.SuggestedCriterion{
			{
				Name:           "Experiência principal",
				Description:    "[simulado] Experiência profissional na tecnologia principal da vaga.",
				Classification: domain.ClassificationMandatory,
				Importance:     5,
			},
			{
				Name:           "Experiência complementar",
				Description:    "[simulado] Experiência em tecnologias que complementam a principal.",
				Classification: domain.ClassificationDesirable,
				Importance:     3,
			},
			{
				Name:           "Diferencial",
				Description:    "[simulado] Conhecimento que não é essencial, mas ajuda.",
				Classification: domain.ClassificationDesirable,
				Importance:     2,
			},
		},
		Assumptions: []string{"[simulado] Nenhuma IA foi consultada."},
	}, nil
}
