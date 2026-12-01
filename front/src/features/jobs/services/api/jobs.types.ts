export type JobSeniority = 'intern' | 'junior' | 'mid' | 'senior'
export type JobStatus = 'draft' | 'published'
export type CriterionClassification = 'mandatory' | 'desirable'

export interface Job {
  id: string
  company_id: string
  name: string
  description: string
  responsibilities: string[]
  seniority: JobSeniority | ''
  status: JobStatus
  published_at: string | null
  created_at: string
  updated_at: string
}

export interface Criterion {
  id: string
  name: string
  description: string
  classification: CriterionClassification
  importance: number
  position: number
}

export interface JobDetail extends Job {
  criteria: Criterion[]
}

export type EvaluationStatus = 'pending' | 'evaluating' | 'evaluated' | 'failed'

export interface ApplicationEvaluation {
  status: EvaluationStatus
  error_code: string | null
  overall_score: number | null
  meets_mandatory: boolean | null
  summary: string
  strengths: string[]
  gaps: string[]
  model: string
  evaluated_at: string | null
}

export interface Application {
  id: string
  job_id: string
  name: string
  email: string
  phone: string
  resume_filename: string
  created_at: string
  evaluation: ApplicationEvaluation
}

export type CriterionRating = 'none' | 'weak' | 'medium' | 'strong'

export interface CriterionScore {
  criterion_id: string
  name: string
  classification: CriterionClassification
  importance: number
  score: number
  rating: CriterionRating
  inferred: boolean
  entry_ids: string[]
  evidence: string
  evidence_months: number | null
  reasoning: string
}

type ResumeProfileEntryKind =
  | 'experience'
  | 'education'
  | 'project'
  | 'certification'
  | 'skills'
  | 'language'
  | 'other'

interface ResumeProfileEntry {
  id: string
  kind: ResumeProfileEntryKind
  title: string
  organization: string
  start: string
  end: string
  current: boolean
  months: number
  bullets: string[]
  technologies: string[]
}

export interface ResumeProfile {
  entries: ResumeProfileEntry[]
}

export interface ApplicationDetail extends Application {
  criteria: CriterionScore[]
  profile: ResumeProfile | null
}

export interface EvaluationQueued {
  queued: number
}

export interface CreateJobPayload {
  name: string
  description: string
  responsibilities: string[]
  seniority?: JobSeniority
}

export interface CreateCriterionPayload {
  name: string
  description: string
  classification: CriterionClassification
  importance: number
}

export type SuggestionWarningType =
  | 'vague_criterion'
  | 'discriminatory'
  | 'too_many_mandatory'
  | 'uniform_importance'
  | 'few_criteria'
  | 'other'

export interface JobDraft {
  name: string
  description: string
  responsibilities: string[]
  seniority: JobSeniority | ''
}

export type SuggestedCriterion = CreateCriterionPayload

export interface SuggestionWarning {
  type: SuggestionWarningType
  message: string
}

export interface JobSuggestion {
  job: JobDraft
  criteria: SuggestedCriterion[]
  assumptions: string[]
  warnings: SuggestionWarning[]
}

export interface SuggestJobPayload {
  briefing: string
}
