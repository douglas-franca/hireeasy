import {
  type Criterion,
  type CriterionClassification,
  type JobDetail,
  type JobSeniority,
  type JobStatus,
} from '@/features/jobs/services/api/jobs.types'

export function canPublishJob(job: JobDetail) {
  return job.status === 'draft' && job.criteria.length > 0
}

export function canAddCriterion(job: JobDetail) {
  return job.status === 'draft'
}

export function publicJobPath(jobId: string) {
  return `/vagas/${jobId}`
}

export function publicJobUrl(origin: string, jobId: string) {
  return `${origin}${publicJobPath(jobId)}`
}

export function statusLabelKey(status: JobStatus) {
  return `jobs.status.${status}`
}

export function seniorityLabelKey(seniority: JobSeniority | '') {
  if (seniority === '') return 'jobs.seniority.none'

  return `jobs.seniority.${seniority}`
}

export function classificationLabelKey(classification: CriterionClassification) {
  return `jobs.classification.${classification}`
}

export function groupCriteriaByClassification(criteria: Criterion[]) {
  return {
    mandatory: criteria.filter((criterion) => criterion.classification === 'mandatory'),
    desirable: criteria.filter((criterion) => criterion.classification === 'desirable'),
  }
}

export const seniorityOptions: JobSeniority[] = ['intern', 'junior', 'mid', 'senior']
export const classificationOptions: CriterionClassification[] = ['mandatory', 'desirable']
const MINIMUM_IMPORTANCE = 1
const MAXIMUM_IMPORTANCE = 5

export const importanceOptions = Array.from(
  { length: MAXIMUM_IMPORTANCE },
  (_, index) => index + MINIMUM_IMPORTANCE,
)

export function isJobSeniority(value: unknown): value is JobSeniority {
  return seniorityOptions.includes(value as JobSeniority)
}

export function isCriterionClassification(value: unknown): value is CriterionClassification {
  return classificationOptions.includes(value as CriterionClassification)
}
