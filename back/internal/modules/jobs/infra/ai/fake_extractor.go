package ai

import (
	"context"
	"fmt"
	"hash/fnv"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
)

// FakeExtractor is a free extractor for development and tests. It does not read
// the resume: it builds a small profile from a hash of the file, so the same
// resume always gives the same profile and different ones differ.
type FakeExtractor struct{}

func NewFakeExtractor() *FakeExtractor {
	return &FakeExtractor{}
}

func (FakeExtractor) Extract(_ context.Context, pdf []byte) (*jobsapp.ExtractionResult, error) {
	hash := fnv.New32a()
	_, _ = hash.Write(pdf)
	seed := hash.Sum32()

	startYear := 2016 + int(seed%8)

	return &jobsapp.ExtractionResult{
		Model: fakeModel,
		Entries: []domain.ProfileEntry{
			{
				Kind:         domain.EntryExperience,
				Title:        fmt.Sprintf("[simulado] Engenheiro %d", seed%1000),
				Organization: "Empresa Exemplo",
				Start:        fmt.Sprintf("%d-01", startYear),
				Current:      true,
				Bullets:      []string{"[simulado] Desenvolveu e manteve funcionalidades"},
				Technologies: []string{"Go", "Vue.js"},
			},
			{
				Kind:         domain.EntryEducation,
				Title:        "[simulado] Ciência da Computação",
				Organization: "Universidade Exemplo",
				Start:        fmt.Sprintf("%d-01", startYear-4),
				End:          fmt.Sprintf("%d-12", startYear-1),
			},
			{
				Kind:         domain.EntrySkills,
				Title:        "Skills",
				Technologies: []string{"Go", "Vue.js", "SQL"},
			},
		},
	}, nil
}
