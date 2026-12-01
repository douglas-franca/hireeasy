import {
  type Application,
  type CriterionRating,
  type EvaluationStatus,
  type Job,
} from '@/features/jobs/services/api/jobs.types'

const STRONG_SCORE_THRESHOLD = 70
const MEDIUM_SCORE_THRESHOLD = 40
const KNOWN_ERROR_CODES = [
  'EVALUATION_INVALID_RESPONSE',
  'EVALUATION_RATE_LIMITED',
  'EVALUATION_PROVIDER_ERROR',
  'EVALUATION_RESUME_UNREADABLE',
  'EVALUATION_INTERNAL_ERROR',
]

export const MAXIMUM_RATING_LEVEL = 3

export type ScoreTone = 'strong' | 'medium' | 'weak'

export function rankingPosition(application: Application, index: number) {
  if (application.evaluation.overall_score === null) return null

  return index + 1
}

export function countEvaluated(applications: Application[]) {
  return applications.filter((application) => application.evaluation.status === 'evaluated').length
}

function waitsForEvaluation(application: Application) {
  const { status } = application.evaluation

  return status === 'pending' || status === 'failed'
}

export function countPendingEvaluation(applications: Application[]) {
  return applications.filter(waitsForEvaluation).length
}

export function hasEvaluationInProgress(applications: Application[]) {
  return applications.some((application) => application.evaluation.status === 'evaluating')
}

export function canEvaluateApplication(application: Application) {
  return application.evaluation.status !== 'evaluating'
}

export function canEvaluateAll(job: Pick<Job, 'status'>, applications: Application[]) {
  return job.status === 'published' && countPendingEvaluation(applications) > 0
}

export function evaluationStatusLabelKey(status: EvaluationStatus) {
  return `jobs.evaluation.status.${status}`
}

export function evaluationErrorLabelKey(errorCode: string | null) {
  if (errorCode && KNOWN_ERROR_CODES.includes(errorCode)) return `jobs.evaluation.errors.${errorCode}`

  return 'jobs.evaluation.errors.default'
}

export function scoreTone(score: number): ScoreTone {
  if (score >= STRONG_SCORE_THRESHOLD) return 'strong'

  if (score >= MEDIUM_SCORE_THRESHOLD) return 'medium'

  return 'weak'
}

const SCORE_FORMAT = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 1 })

export function formatScore(score: number) {
  return SCORE_FORMAT.format(score)
}

export function evaluateActionLabelKey(application: Application) {
  if (application.evaluation.status === 'evaluated') return 'jobs.applications.ranking.reevaluate'

  return 'jobs.applications.ranking.evaluate'
}

export function ratingLabelKey(rating: CriterionRating) {
  return `jobs.evaluation.rating.${rating}`
}
