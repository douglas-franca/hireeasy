package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	jobsapp "github.com/douglas-franca/hireeasy/internal/modules/jobs/app"
	"github.com/douglas-franca/hireeasy/internal/modules/jobs/domain"
	"github.com/google/uuid"
)

// liveBriefing is a realistic briefing used to look at the quality of the drafts.
const liveBriefing = `Quero contratar uma pessoa desenvolvedora backend para trabalhar na API do Minha Visita. Usamos Node.js com TypeScript, NestJS, Fastify, GraphQL, MySQL, MikroORM e Redis, com testes em Vitest. O trabalho envolve criar funcionalidades, corrigir bugs, desenvolver integrações com serviços externos e melhorar o desempenho da API e das consultas ao banco. Precisa ter experiência com backend em Node.js e TypeScript, bancos relacionais, APIs REST e GraphQL, autenticação, controle de acesso, testes automatizados e Git. É importante conseguir entender uma base de código existente, lidar com regras de negócio e ter autonomia para investigar problemas e propor soluções. Experiência com NestJS, Docker, CI/CD e aplicações com dados separados por empresa será um diferencial.`

// liveClient returns a client for the real Gemini API. These tests call it, which
// uses the account's quota, so they only run on request:
//
//	RUN_LIVE_AI_TESTS=1 GEMINI_API_KEY=... GEMINI_MODEL=... go test -run Live -v ./internal/modules/jobs/infra/ai/
func liveClient(t *testing.T) *GeminiClient {
	t.Helper()

	if os.Getenv("RUN_LIVE_AI_TESTS") != "1" {
		t.Skip("RUN_LIVE_AI_TESTS is not set to 1")
	}

	apiKey, model := os.Getenv("GEMINI_API_KEY"), os.Getenv("GEMINI_MODEL")
	if apiKey == "" || model == "" {
		t.Fatal("GEMINI_API_KEY and GEMINI_MODEL are required")
	}

	return NewGeminiClient(apiKey, model)
}

func TestLiveGeminiJobDrafter(t *testing.T) {
	drafter := NewGeminiJobDrafter(liveClient(t))

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	suggestion, err := drafter.SuggestJob(ctx, liveBriefing)
	if err != nil {
		t.Fatal(err)
	}

	printed, _ := json.MarshalIndent(suggestion, "", "  ")
	t.Logf("suggestion:\n%s", printed)

	if suggestion.Job.Name == "" || len(suggestion.Criteria) == 0 {
		t.Fatal("expected a job and criteria")
	}
}

// liveJob is the job of the manual quality checks: a front-end job in the Vue ecosystem.
func liveJob() (domain.Job, []domain.Criterion) {
	job := domain.Job{
		Name:        "Desenvolvedor Frontend/Mobile — Vue 3, Capacitor e Quasar",
		Description: "Desenvolvimento de interfaces web e aplicativos híbridos com Vue 3, Quasar e Capacitor.",
		Responsibilities: []string{
			"Construir interfaces responsivas com Vue 3 e Quasar.",
			"Integrar recursos nativos com Capacitor em aplicativos Android e iOS.",
		},
	}

	criterion := func(name, description string, classification domain.Classification, importance int) domain.Criterion {
		return domain.Criterion{
			ID:             uuid.New(),
			Name:           name,
			Description:    description,
			Classification: classification,
			Importance:     importance,
		}
	}

	return job, []domain.Criterion{
		criterion("Vue 3 e Composition API", "Experiência prática com Vue 3, Composition API, reatividade e componentes reutilizáveis.", domain.ClassificationMandatory, 5),
		criterion("Quasar", "Experiência desenvolvendo interfaces com componentes, layouts e ferramentas do Quasar Framework.", domain.ClassificationMandatory, 5),
		criterion("Capacitor", "Experiência com aplicativos híbridos usando Capacitor e integração com plugins ou recursos nativos.", domain.ClassificationMandatory, 5),
		criterion("JavaScript e TypeScript", "Domínio prático de JavaScript moderno e experiência com TypeScript.", domain.ClassificationMandatory, 4),
		criterion("Integração com APIs REST", "Experiência consumindo APIs, tratando erros e implementando fluxos autenticados.", domain.ClassificationMandatory, 4),
		criterion("Pinia e Vue Router", "Experiência com gerenciamento de estado usando Pinia e navegação usando Vue Router.", domain.ClassificationDesirable, 3),
		criterion("Testes e entrega mobile", "Experiência com testes de interfaces e processos de build ou distribuição Android/iOS.", domain.ClassificationDesirable, 2),
	}
}

// TestLiveGeminiResumeEvaluation runs the two AI steps on a real resume and
// shows how much the ratings change between runs. It is for judging quality by
// hand: nothing real is stored in the repository.
//
//	RUN_LIVE_AI_TESTS=1 GEMINI_API_KEY=... GEMINI_MODEL=... \
//	LIVE_RESUME_PDF=/path/to/resume.pdf LIVE_RUNS=3 \
//	go test -run LiveGeminiResumeEvaluation -v ./internal/modules/jobs/infra/ai/
func TestLiveGeminiResumeEvaluation(t *testing.T) {
	client := liveClient(t)

	path := os.Getenv("LIVE_RESUME_PDF")
	if path == "" {
		t.Skip("LIVE_RESUME_PDF is not set")
	}

	runs := 3
	if value, err := strconv.Atoi(os.Getenv("LIVE_RUNS")); err == nil && value > 0 {
		runs = value
	}

	pdf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(runs+1)*3*time.Minute)
	defer cancel()

	today := time.Now()

	extraction, err := NewGeminiExtractor(client).Extract(ctx, pdf)
	if err != nil {
		t.Fatal(err)
	}

	// The same steps the application takes: IDs in order and dates checked.
	profile := domain.ResumeProfile{}
	for index, entry := range extraction.Entries {
		entry.ID = fmt.Sprintf("E%d", index+1)
		profile.Entries = append(profile.Entries, entry.SanitizeDates(today))
	}

	printedProfile, _ := json.MarshalIndent(profile, "", "  ")
	t.Logf("profile (%d months of experience):\n%s", profile.ExperienceMonths(today), printedProfile)

	job, criteria := liveJob()
	request := jobsapp.EvaluationRequest{Job: job, Criteria: criteria, Profile: profile, Today: today}
	evaluator := NewGeminiEvaluator(client)

	seen := make(map[uuid.UUID]map[domain.Rating]int, len(criteria))
	for run := 1; run <= runs; run++ {
		result, err := evaluator.Evaluate(ctx, request)
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}

		ratings := make(map[uuid.UUID]domain.Rating, len(criteria))
		for _, assessment := range result.Criteria {
			ratings[assessment.CriterionID] = assessment.Rating

			if seen[assessment.CriterionID] == nil {
				seen[assessment.CriterionID] = map[domain.Rating]int{}
			}
			seen[assessment.CriterionID][assessment.Rating]++

			t.Logf("run %d | %-26s | %-6s | inferred=%-5v | cites %v | %s",
				run, nameOf(criteria, assessment.CriterionID), assessment.Rating, assessment.Inferred, assessment.EntryIDs, assessment.Evidence)
		}

		scoring := domain.CalculateScoring(criteria, ratings)
		t.Logf("run %d => overall %.1f, meets mandatory: %v", run, scoring.OverallScore, scoring.MeetsMandatory)
	}

	for _, criterion := range criteria {
		if len(seen[criterion.ID]) > 1 {
			t.Logf("VARIES between runs: %s -> %v", criterion.Name, seen[criterion.ID])
		}
	}
}

func nameOf(criteria []domain.Criterion, id uuid.UUID) string {
	for _, criterion := range criteria {
		if criterion.ID == id {
			return criterion.Name
		}
	}

	return id.String()
}
