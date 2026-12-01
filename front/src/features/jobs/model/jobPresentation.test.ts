import { describe, expect, it } from 'vitest'

import {
  canAddCriterion,
  canPublishJob,
  classificationLabelKey,
  groupCriteriaByClassification,
  publicJobPath,
  publicJobUrl,
  seniorityLabelKey,
  statusLabelKey,
} from '@/features/jobs/model/jobPresentation'
import { makeCriterion, makeJobDetail } from '@/test-utils/factories'

describe('jobPresentation', () => {
  it('only lets a draft with criteria be published', () => {
    const draftWithCriteria = makeJobDetail({ criteria: [makeCriterion()] })
    const draftWithoutCriteria = makeJobDetail({ criteria: [] })
    const published = makeJobDetail({ status: 'published', criteria: [makeCriterion()] })

    expect(canPublishJob(draftWithCriteria)).toBe(true)
    expect(canPublishJob(draftWithoutCriteria)).toBe(false)
    expect(canPublishJob(published)).toBe(false)
  })

  it('only lets drafts receive criteria', () => {
    expect(canAddCriterion(makeJobDetail({ status: 'draft' }))).toBe(true)
    expect(canAddCriterion(makeJobDetail({ status: 'published' }))).toBe(false)
  })

  it('builds the public job path and url from the job id', () => {
    expect(publicJobPath('job-1')).toBe('/vagas/job-1')
    expect(publicJobUrl('https://hireeasy.app', 'job-1')).toBe('https://hireeasy.app/vagas/job-1')
  })

  it('maps domain values to translation keys', () => {
    expect(statusLabelKey('draft')).toBe('jobs.status.draft')
    expect(statusLabelKey('published')).toBe('jobs.status.published')
    expect(seniorityLabelKey('senior')).toBe('jobs.seniority.senior')
    expect(seniorityLabelKey('')).toBe('jobs.seniority.none')
    expect(classificationLabelKey('mandatory')).toBe('jobs.classification.mandatory')
  })

  it('groups criteria by classification keeping their order', () => {
    const first = makeCriterion({ id: 'a', classification: 'desirable', position: 0 })
    const second = makeCriterion({ id: 'b', classification: 'mandatory', position: 1 })
    const third = makeCriterion({ id: 'c', classification: 'desirable', position: 2 })

    const grouped = groupCriteriaByClassification([first, second, third])

    expect(grouped.mandatory).toEqual([second])
    expect(grouped.desirable).toEqual([first, third])
  })
})
