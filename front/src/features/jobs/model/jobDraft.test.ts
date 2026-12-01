import { describe, expect, it } from 'vitest'

import {
  addDraftCriterion,
  removeDraftCriterion,
  replaceDraftCriterion,
  toCriterionPayloads,
  toDraftCriteria,
  toFormValues,
  warningLabelKey,
} from '@/features/jobs/model/jobDraft'
import { makeJobSuggestion, makeSuggestedCriterion } from '@/test-utils/factories'

const criterionValues = {
  name: 'Inglês',
  description: 'Leitura técnica',
  classification: 'desirable' as const,
  importance: 2,
}

describe('toDraftCriteria', () => {
  it('gives each suggestion a local id and its position in the list', () => {
    const draft = toDraftCriteria([
      makeSuggestedCriterion({ name: 'A' }),
      makeSuggestedCriterion({ name: 'B' }),
    ])

    expect(draft.map((criterion) => criterion.id)).toEqual(['draft-1', 'draft-2'])
    expect(draft.map((criterion) => criterion.position)).toEqual([0, 1])
    expect(draft.map((criterion) => criterion.name)).toEqual(['A', 'B'])
  })
})

describe('draft criteria editing', () => {
  const draft = toDraftCriteria([
    makeSuggestedCriterion({ name: 'A' }),
    makeSuggestedCriterion({ name: 'B' }),
    makeSuggestedCriterion({ name: 'C' }),
  ])

  it('appends a criterion with a fresh id and the last position', () => {
    const result = addDraftCriterion(draft, criterionValues)

    expect(result).toHaveLength(4)
    expect(result[3]).toMatchObject({ ...criterionValues, id: 'draft-4', position: 3 })
  })

  it('never reuses the id of a removed criterion', () => {
    const afterRemoval = removeDraftCriterion(draft, 'draft-3')
    const result = addDraftCriterion(afterRemoval, criterionValues)

    expect(result.map((criterion) => criterion.id)).toEqual(['draft-1', 'draft-2', 'draft-3'])
    expect(result[2]?.name).toBe('Inglês')
  })

  it('replaces the values of one criterion keeping its id and position', () => {
    const result = replaceDraftCriterion(draft, 'draft-2', criterionValues)

    expect(result[1]).toMatchObject({ ...criterionValues, id: 'draft-2', position: 1 })
    expect(result[0]?.name).toBe('A')
    expect(result[2]?.name).toBe('C')
  })

  it('removes a criterion and renumbers the positions', () => {
    const result = removeDraftCriterion(draft, 'draft-1')

    expect(result.map((criterion) => criterion.name)).toEqual(['B', 'C'])
    expect(result.map((criterion) => criterion.position)).toEqual([0, 1])
  })

  it('does not change the original list', () => {
    removeDraftCriterion(draft, 'draft-1')
    replaceDraftCriterion(draft, 'draft-2', criterionValues)
    addDraftCriterion(draft, criterionValues)

    expect(draft.map((criterion) => criterion.name)).toEqual(['A', 'B', 'C'])
  })
})

describe('toCriterionPayloads', () => {
  it('keeps only the API fields, in list order', () => {
    const draft = toDraftCriteria([
      makeSuggestedCriterion({ name: 'A', importance: 4 }),
      makeSuggestedCriterion({ name: 'B', classification: 'desirable', importance: 1 }),
    ])

    expect(toCriterionPayloads(draft)).toEqual([
      {
        name: 'A',
        description: 'Pelo menos 2 anos com Go em produção.',
        classification: 'mandatory',
        importance: 4,
      },
      {
        name: 'B',
        description: 'Pelo menos 2 anos com Go em produção.',
        classification: 'desirable',
        importance: 1,
      },
    ])
  })
})

describe('toFormValues', () => {
  it('fills the form with the suggested job', () => {
    const { job } = makeJobSuggestion()

    expect(toFormValues(job)).toEqual({
      name: 'Desenvolvedora Backend Go',
      description: 'Construir e manter APIs em Go.',
      seniority: 'mid',
      responsibilities: ['Desenhar APIs', 'Escrever testes'],
    })
  })

  it('keeps one empty responsibility row when the AI suggested none', () => {
    const { job } = makeJobSuggestion()

    expect(toFormValues({ ...job, responsibilities: [] }).responsibilities).toEqual([''])
  })

  it('keeps an unknown seniority empty', () => {
    const { job } = makeJobSuggestion()

    expect(toFormValues({ ...job, seniority: '' }).seniority).toBe('')
  })
})

describe('warningLabelKey', () => {
  it('maps known warning types to translation keys', () => {
    expect(warningLabelKey('discriminatory')).toBe('jobs.suggest.warnings.types.discriminatory')
    expect(warningLabelKey('too_many_mandatory')).toBe('jobs.suggest.warnings.types.too_many_mandatory')
  })

  it('falls back to the generic label for unexpected types', () => {
    expect(warningLabelKey('brand_new_type' as never)).toBe('jobs.suggest.warnings.types.other')
  })
})
