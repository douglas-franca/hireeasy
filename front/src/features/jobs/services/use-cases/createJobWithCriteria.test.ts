import { beforeEach, describe, expect, it, vi } from 'vitest'

import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import {
  type CreateCriterionPayload,
  type CreateJobPayload,
} from '@/features/jobs/services/api/jobs.types'
import { createJobWithCriteria } from '@/features/jobs/services/use-cases/createJobWithCriteria'
import { makeCriterion, makeJob } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { create: vi.fn(), addCriterion: vi.fn() },
}))

const jobPayload: CreateJobPayload = { name: 'Vaga', description: 'Descrição', responsibilities: [] }

function criterionPayload(name: string): CreateCriterionPayload {
  return { name, description: `${name} desc`, classification: 'mandatory', importance: 3 }
}

describe('createJobWithCriteria', () => {
  beforeEach(() => {
    vi.mocked(jobsApi.create).mockReset()
    vi.mocked(jobsApi.addCriterion).mockReset()
  })

  it('creates only the job when there are no criteria', async () => {
    const job = makeJob({ id: 'job-9' })
    vi.mocked(jobsApi.create).mockResolvedValue(job)

    const result = await createJobWithCriteria('company-1', jobPayload, [])

    expect(jobsApi.create).toHaveBeenCalledWith('company-1', jobPayload)
    expect(jobsApi.addCriterion).not.toHaveBeenCalled()
    expect(result).toEqual({ job, addedCount: 0, failedCount: 0 })
  })

  it('adds the criteria to the new job one at a time and in order', async () => {
    vi.mocked(jobsApi.create).mockResolvedValue(makeJob({ id: 'job-9' }))
    const events: string[] = []
    vi.mocked(jobsApi.addCriterion).mockImplementation(async (_company, _job, payload) => {
      events.push(`start ${payload.name}`)
      await Promise.resolve()
      events.push(`end ${payload.name}`)
      return makeCriterion()
    })

    const result = await createJobWithCriteria('company-1', jobPayload, [
      criterionPayload('A'),
      criterionPayload('B'),
      criterionPayload('C'),
    ])

    expect(events).toEqual(['start A', 'end A', 'start B', 'end B', 'start C', 'end C'])
    expect(jobsApi.addCriterion).toHaveBeenCalledWith('company-1', 'job-9', criterionPayload('A'))
    expect(result.addedCount).toBe(3)
    expect(result.failedCount).toBe(0)
  })

  it('keeps going and reports how many criteria could not be added', async () => {
    vi.mocked(jobsApi.create).mockResolvedValue(makeJob({ id: 'job-9' }))
    vi.mocked(jobsApi.addCriterion)
      .mockResolvedValueOnce(makeCriterion())
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce(makeCriterion())

    const result = await createJobWithCriteria('company-1', jobPayload, [
      criterionPayload('A'),
      criterionPayload('B'),
      criterionPayload('C'),
    ])

    expect(jobsApi.addCriterion).toHaveBeenCalledTimes(3)
    expect(result.job.id).toBe('job-9')
    expect(result.addedCount).toBe(2)
    expect(result.failedCount).toBe(1)
  })

  it('does not add criteria when the job cannot be created', async () => {
    vi.mocked(jobsApi.create).mockRejectedValue(new Error('network'))

    await expect(
      createJobWithCriteria('company-1', jobPayload, [criterionPayload('A')]),
    ).rejects.toThrow('network')

    expect(jobsApi.addCriterion).not.toHaveBeenCalled()
  })
})
