import { describe, expect, it } from 'vitest'

import { toCreateJobPayload } from '@/features/jobs/model/jobPayload'
import { createJobSchema, criterionSchema } from '@/features/jobs/model/jobValidation'

describe('createJobSchema', () => {
  const validValues = {
    name: 'Desenvolvedora Backend',
    description: 'Construir APIs em Go.',
    seniority: 'mid',
    responsibilities: ['Desenhar APIs'],
  }

  it('accepts a complete job', () => {
    expect(createJobSchema.safeParse(validValues).success).toBe(true)
  })

  it('requires a name and a description', () => {
    const noName = createJobSchema.safeParse({ ...validValues, name: '  ' })
    const noDescription = createJobSchema.safeParse({ ...validValues, description: '' })

    expect(noName.error?.issues[0]?.message).toBe('jobs.validation.nameRequired')
    expect(noDescription.error?.issues[0]?.message).toBe('jobs.validation.descriptionRequired')
  })

  it('rejects names longer than 255 characters', () => {
    const result = createJobSchema.safeParse({ ...validValues, name: 'a'.repeat(256) })

    expect(result.error?.issues[0]?.message).toBe('jobs.validation.nameTooLong')
  })

  it('allows an empty seniority and rejects unknown ones', () => {
    expect(createJobSchema.safeParse({ ...validValues, seniority: '' }).success).toBe(true)
    expect(createJobSchema.safeParse({ ...validValues, seniority: 'lead' }).success).toBe(false)
  })

  it('drops blank responsibilities and trims the rest', () => {
    const result = createJobSchema.parse({
      ...validValues,
      responsibilities: ['  Desenhar APIs  ', '', '   '],
    })

    expect(result.responsibilities).toEqual(['Desenhar APIs'])
  })
})

describe('toCreateJobPayload', () => {
  it('always sends responsibilities, even when empty', () => {
    const payload = toCreateJobPayload({
      name: 'Vaga',
      description: 'Descrição',
      seniority: '',
      responsibilities: [],
    })

    expect(payload).toEqual({ name: 'Vaga', description: 'Descrição', responsibilities: [] })
  })

  it('includes the seniority only when it was chosen', () => {
    const payload = toCreateJobPayload({
      name: 'Vaga',
      description: 'Descrição',
      seniority: 'senior',
      responsibilities: ['Liderar'],
    })

    expect(payload).toEqual({
      name: 'Vaga',
      description: 'Descrição',
      responsibilities: ['Liderar'],
      seniority: 'senior',
    })
  })
})

describe('criterionSchema', () => {
  const validValues = {
    name: 'Experiência com Go',
    description: 'Pelo menos 2 anos.',
    classification: 'mandatory',
    importance: 3,
  }

  it('accepts a valid criterion', () => {
    expect(criterionSchema.safeParse(validValues).success).toBe(true)
  })

  it('requires name and description', () => {
    expect(criterionSchema.safeParse({ ...validValues, name: '' }).error?.issues[0]?.message).toBe(
      'jobs.validation.criterionNameRequired',
    )
    expect(
      criterionSchema.safeParse({ ...validValues, description: ' ' }).error?.issues[0]?.message,
    ).toBe('jobs.validation.criterionDescriptionRequired')
  })

  it('keeps importance between 1 and 5', () => {
    expect(criterionSchema.safeParse({ ...validValues, importance: 0 }).success).toBe(false)
    expect(criterionSchema.safeParse({ ...validValues, importance: 6 }).success).toBe(false)
    expect(criterionSchema.safeParse({ ...validValues, importance: 2.5 }).success).toBe(false)
    expect(criterionSchema.safeParse({ ...validValues, importance: 5 }).success).toBe(true)
  })

  it('only accepts known classifications', () => {
    expect(criterionSchema.safeParse({ ...validValues, classification: 'optional' }).success).toBe(false)
  })
})
