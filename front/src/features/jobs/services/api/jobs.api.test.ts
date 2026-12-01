import { beforeEach, describe, expect, it, vi } from 'vitest'

import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import {
  type CreateCriterionPayload,
  type CreateJobPayload,
  type SuggestJobPayload,
} from '@/features/jobs/services/api/jobs.types'
import { http } from '@/shared/lib/http'
import {
  makeApplication,
  makeApplicationDetail,
  makeCriterion,
  makeJob,
  makeJobDetail,
  makeJobSuggestion,
} from '@/test-utils/factories'

vi.mock('@/shared/lib/http', () => ({
  http: { get: vi.fn(), post: vi.fn() },
}))

describe('jobsApi', () => {
  beforeEach(() => {
    vi.mocked(http.get).mockReset()
    vi.mocked(http.post).mockReset()
  })

  it('lists the jobs of a company', async () => {
    const jobs = [makeJob()]
    vi.mocked(http.get).mockResolvedValue({ data: jobs })

    const result = await jobsApi.list('company-1')

    expect(http.get).toHaveBeenCalledWith('/companies/company-1/jobs')
    expect(result).toEqual(jobs)
  })

  it('creates a job under the company', async () => {
    const job = makeJob()
    const payload: CreateJobPayload = { name: 'Vaga', description: 'Desc', responsibilities: [] }
    vi.mocked(http.post).mockResolvedValue({ data: job })

    const result = await jobsApi.create('company-1', payload)

    expect(http.post).toHaveBeenCalledWith('/companies/company-1/jobs', payload)
    expect(result).toEqual(job)
  })

  it('gets a job with its criteria', async () => {
    const detail = makeJobDetail({ criteria: [makeCriterion()] })
    vi.mocked(http.get).mockResolvedValue({ data: detail })

    const result = await jobsApi.get('company-1', 'job-1')

    expect(http.get).toHaveBeenCalledWith('/companies/company-1/jobs/job-1')
    expect(result).toEqual(detail)
  })

  it('adds a criterion to a job', async () => {
    const criterion = makeCriterion()
    const payload: CreateCriterionPayload = {
      name: criterion.name,
      description: criterion.description,
      classification: 'mandatory',
      importance: 4,
    }
    vi.mocked(http.post).mockResolvedValue({ data: criterion })

    const result = await jobsApi.addCriterion('company-1', 'job-1', payload)

    expect(http.post).toHaveBeenCalledWith('/companies/company-1/jobs/job-1/criteria', payload)
    expect(result).toEqual(criterion)
  })

  it('publishes a job without a body', async () => {
    const job = makeJob({ status: 'published' })
    vi.mocked(http.post).mockResolvedValue({ data: job })

    const result = await jobsApi.publish('company-1', 'job-1')

    expect(http.post).toHaveBeenCalledWith('/companies/company-1/jobs/job-1/publish')
    expect(result).toEqual(job)
  })

  it('lists the applications of a job', async () => {
    const applications = [makeApplication()]
    vi.mocked(http.get).mockResolvedValue({ data: applications })

    const result = await jobsApi.listApplications('company-1', 'job-1')

    expect(http.get).toHaveBeenCalledWith('/companies/company-1/jobs/job-1/applications')
    expect(result).toEqual(applications)
  })

  it('downloads a resume as a blob', async () => {
    const resume = new Blob(['%PDF-'], { type: 'application/pdf' })
    vi.mocked(http.get).mockResolvedValue({ data: resume })

    const result = await jobsApi.downloadResume('company-1', 'job-1', 'application-1')

    expect(http.get).toHaveBeenCalledWith(
      '/companies/company-1/jobs/job-1/applications/application-1/resume',
      { responseType: 'blob' },
    )
    expect(result).toBe(resume)
  })

  it('starts the evaluation of every pending application', async () => {
    vi.mocked(http.post).mockResolvedValue({ data: { queued: 3 } })

    const result = await jobsApi.evaluateApplications('company-1', 'job-1')

    expect(http.post).toHaveBeenCalledWith('/companies/company-1/jobs/job-1/applications/evaluate')
    expect(result).toEqual({ queued: 3 })
  })

  it('starts the evaluation of a single application', async () => {
    vi.mocked(http.post).mockResolvedValue({ data: { queued: 1 } })

    const result = await jobsApi.evaluateApplication('company-1', 'job-1', 'application-1')

    expect(http.post).toHaveBeenCalledWith(
      '/companies/company-1/jobs/job-1/applications/application-1/evaluate',
    )
    expect(result).toEqual({ queued: 1 })
  })

  it('gets the application detail with its criteria scores', async () => {
    const detail = makeApplicationDetail()
    vi.mocked(http.get).mockResolvedValue({ data: detail })

    const result = await jobsApi.getApplication('company-1', 'job-1', 'application-1')

    expect(http.get).toHaveBeenCalledWith('/companies/company-1/jobs/job-1/applications/application-1')
    expect(result).toEqual(detail)
  })

  it('asks the AI for a job draft with a timeout longer than the global one', async () => {
    const suggestion = makeJobSuggestion()
    vi.mocked(http.post).mockResolvedValue({ data: suggestion })
    const payload: SuggestJobPayload = { briefing: 'Preciso de uma pessoa para o backend em Go.' }

    const result = await jobsApi.suggest('company-1', payload)

    expect(http.post).toHaveBeenCalledWith('/companies/company-1/jobs/suggest', payload, {
      timeout: 70_000,
    })
    expect(result).toEqual(suggestion)
  })
})
