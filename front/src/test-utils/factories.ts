import { type CurrentUser } from '@/features/auth/services/api/auth.types'
import { type Company } from '@/features/company/services/api/company.types'
import {
  type Application,
  type ApplicationDetail,
  type ApplicationEvaluation,
  type Criterion,
  type CriterionScore,
  type Job,
  type JobDetail,
  type JobSuggestion,
  type ResumeProfile,
  type SuggestedCriterion,
} from '@/features/jobs/services/api/jobs.types'

export function makeUser(overrides: Partial<CurrentUser> = {}): CurrentUser {
  return {
    id: 'user-1',
    name: 'Ana Silva',
    email: 'ana@example.com',
    email_verified: true,
    ...overrides,
  }
}

export function makeCompany(overrides: Partial<Company> = {}): Company {
  return {
    id: 'company-1',
    name: 'Acme Ltda',
    role: 'owner',
    ...overrides,
  }
}

export function makeJob(overrides: Partial<Job> = {}): Job {
  return {
    id: 'job-1',
    company_id: 'company-1',
    name: 'Desenvolvedora Backend',
    description: 'Construir APIs em Go.',
    responsibilities: ['Desenhar APIs'],
    seniority: 'mid',
    status: 'draft',
    published_at: null,
    created_at: '2026-11-01T12:00:00Z',
    updated_at: '2026-11-01T12:00:00Z',
    ...overrides,
  }
}

export function makeCriterion(overrides: Partial<Criterion> = {}): Criterion {
  return {
    id: 'criterion-1',
    name: 'Experiência com Go',
    description: 'Pelo menos 2 anos com Go em produção.',
    classification: 'mandatory',
    importance: 4,
    position: 0,
    ...overrides,
  }
}

export function makeJobDetail(overrides: Partial<JobDetail> = {}): JobDetail {
  return { ...makeJob(), criteria: [], ...overrides }
}

export function makePendingEvaluation(
  overrides: Partial<ApplicationEvaluation> = {},
): ApplicationEvaluation {
  return {
    status: 'pending',
    error_code: null,
    overall_score: null,
    meets_mandatory: null,
    summary: '',
    strengths: [],
    gaps: [],
    model: '',
    evaluated_at: null,
    ...overrides,
  }
}

export function makeEvaluation(overrides: Partial<ApplicationEvaluation> = {}): ApplicationEvaluation {
  return makePendingEvaluation({
    status: 'evaluated',
    overall_score: 82.5,
    meets_mandatory: true,
    summary: 'Boa aderência à vaga.',
    strengths: ['Go em produção'],
    gaps: ['Pouca experiência com filas'],
    model: 'gemini-test',
    evaluated_at: '2026-11-03T12:00:00Z',
    ...overrides,
  })
}

export function makeApplication(overrides: Partial<Application> = {}): Application {
  return {
    id: 'application-1',
    job_id: 'job-1',
    name: 'Bruno Costa',
    email: 'bruno@example.com',
    phone: '11999999999',
    resume_filename: 'bruno.pdf',
    created_at: '2026-11-02T12:00:00Z',
    evaluation: makePendingEvaluation(),
    ...overrides,
  }
}

export function makeCriterionScore(overrides: Partial<CriterionScore> = {}): CriterionScore {
  return {
    criterion_id: 'criterion-1',
    name: 'Experiência com Go',
    classification: 'mandatory',
    importance: 4,
    score: 3,
    rating: 'strong',
    inferred: false,
    entry_ids: ['E1'],
    evidence: 'Atuou por 3 anos e 2 meses como engenheira Go na Acme.',
    evidence_months: 38,
    reasoning: 'Experiência comprovada em produção.',
    ...overrides,
  }
}

function makeResumeProfile(overrides: Partial<ResumeProfile> = {}): ResumeProfile {
  return {
    entries: [
      {
        id: 'E1',
        kind: 'experience',
        title: 'Engenheira de Software',
        organization: 'Acme',
        start: '2021-01',
        end: '',
        current: true,
        months: 38,
        bullets: ['APIs em Go'],
        technologies: ['Go', 'PostgreSQL'],
      },
    ],
    ...overrides,
  }
}

export function makeApplicationDetail(overrides: Partial<ApplicationDetail> = {}): ApplicationDetail {
  return {
    ...makeApplication({ evaluation: makeEvaluation() }),
    criteria: [makeCriterionScore()],
    profile: makeResumeProfile(),
    ...overrides,
  }
}

export function makeSuggestedCriterion(overrides: Partial<SuggestedCriterion> = {}): SuggestedCriterion {
  return {
    name: 'Experiência com Go',
    description: 'Pelo menos 2 anos com Go em produção.',
    classification: 'mandatory',
    importance: 5,
    ...overrides,
  }
}

export function makeJobSuggestion(overrides: Partial<JobSuggestion> = {}): JobSuggestion {
  return {
    job: {
      name: 'Desenvolvedora Backend Go',
      description: 'Construir e manter APIs em Go.',
      responsibilities: ['Desenhar APIs', 'Escrever testes'],
      seniority: 'mid',
    },
    criteria: [
      makeSuggestedCriterion(),
      makeSuggestedCriterion({ name: 'PostgreSQL', classification: 'desirable', importance: 3 }),
    ],
    assumptions: ['Trabalho remoto.'],
    warnings: [{ type: 'few_criteria', message: 'Considere adicionar mais critérios.' }],
    ...overrides,
  }
}
