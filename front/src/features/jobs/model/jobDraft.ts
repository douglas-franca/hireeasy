import { type CreateJobFormInput, type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import {
  type CreateCriterionPayload,
  type Criterion,
  type JobDraft,
  type SuggestedCriterion,
  type SuggestionWarningType,
} from '@/features/jobs/services/api/jobs.types'

const DRAFT_ID_PREFIX = 'draft-'
const KNOWN_WARNING_TYPES: SuggestionWarningType[] = [
  'vague_criterion',
  'discriminatory',
  'too_many_mandatory',
  'uniform_importance',
  'few_criteria',
  'other',
]

function draftId(number: number) {
  return `${DRAFT_ID_PREFIX}${number}`
}

function highestDraftNumber(criteria: Criterion[]) {
  return criteria.reduce((highest, criterion) => {
    const number = Number(criterion.id.slice(DRAFT_ID_PREFIX.length))

    return Number.isNaN(number) ? highest : Math.max(highest, number)
  }, 0)
}

function renumber(criteria: Criterion[]) {
  return criteria.map((criterion, position) => ({ ...criterion, position }))
}

export function toDraftCriteria(suggested: SuggestedCriterion[]): Criterion[] {
  return suggested.map((criterion, index) => ({
    ...criterion,
    id: draftId(index + 1),
    position: index,
  }))
}

export function addDraftCriterion(criteria: Criterion[], values: CriterionFormValues): Criterion[] {
  const added: Criterion = {
    ...values,
    id: draftId(highestDraftNumber(criteria) + 1),
    position: criteria.length,
  }

  return [...criteria, added]
}

export function replaceDraftCriterion(
  criteria: Criterion[],
  id: string,
  values: CriterionFormValues,
): Criterion[] {
  return criteria.map((criterion) => (criterion.id === id ? { ...criterion, ...values } : criterion))
}

export function removeDraftCriterion(criteria: Criterion[], id: string): Criterion[] {
  return renumber(criteria.filter((criterion) => criterion.id !== id))
}

export function toCriterionPayloads(criteria: Criterion[]): CreateCriterionPayload[] {
  return criteria.map((criterion) => ({
    name: criterion.name,
    description: criterion.description,
    classification: criterion.classification,
    importance: criterion.importance,
  }))
}

export function toFormValues(job: JobDraft): CreateJobFormInput {
  return {
    name: job.name,
    description: job.description,
    seniority: job.seniority,
    responsibilities: job.responsibilities.length > 0 ? [...job.responsibilities] : [''],
  }
}

export function warningLabelKey(type: SuggestionWarningType) {
  const knownType = KNOWN_WARNING_TYPES.includes(type) ? type : 'other'

  return `jobs.suggest.warnings.types.${knownType}`
}
