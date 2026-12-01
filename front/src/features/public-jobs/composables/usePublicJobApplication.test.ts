import { flushPromises } from '@vue/test-utils'
import { AxiosError, type AxiosResponse } from 'axios'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { usePublicJobApplication } from '@/features/public-jobs/composables/usePublicJobApplication'
import { publicJobsApi } from '@/features/public-jobs/services/api/publicJobs.api'
import { type ApplyToJobPayload } from '@/features/public-jobs/services/api/publicJobs.types'
import { makeApplication, makeCriterion, makeJobDetail } from '@/test-utils/factories'

vi.mock('@/features/public-jobs/services/api/publicJobs.api', () => ({
  publicJobsApi: { get: vi.fn(), apply: vi.fn() },
}))

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'x' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

const values: ApplyToJobPayload = {
  name: 'Bruno Costa',
  email: 'bruno@example.com',
  phone: '',
  resume: new File(['%PDF-'], 'cv.pdf', { type: 'application/pdf' }),
}

describe('usePublicJobApplication', () => {
  beforeEach(() => {
    vi.mocked(publicJobsApi.get).mockReset()
    vi.mocked(publicJobsApi.apply).mockReset()
  })

  it('loads the public job', async () => {
    const job = makeJobDetail({ status: 'published', criteria: [makeCriterion()] })
    vi.mocked(publicJobsApi.get).mockResolvedValue(job)

    const application = usePublicJobApplication('job-1')
    await flushPromises()

    expect(publicJobsApi.get).toHaveBeenCalledWith('job-1')
    expect(application.job.value).toEqual(job)
    expect(application.isLoading.value).toBe(false)
  })

  it('shows the unavailable state when the job is missing or still a draft', async () => {
    vi.mocked(publicJobsApi.get).mockRejectedValue(makeApiError(404, 'JOB_NOT_FOUND'))

    const application = usePublicJobApplication('job-404')
    await flushPromises()

    expect(application.job.value).toBeNull()
    expect(application.isNotFound.value).toBe(true)
  })

  it('reports a load error that is not a 404', async () => {
    vi.mocked(publicJobsApi.get).mockRejectedValue(makeApiError(500, 'INTERNAL_ERROR'))

    const application = usePublicJobApplication('job-1')
    await flushPromises()

    expect(application.isNotFound.value).toBe(false)
    expect(application.loadError.value).toBe('Ocorreu um erro inesperado. Tente novamente em instantes.')
  })

  it('marks the application as submitted on success', async () => {
    vi.mocked(publicJobsApi.get).mockResolvedValue(makeJobDetail({ status: 'published' }))
    vi.mocked(publicJobsApi.apply).mockResolvedValue(makeApplication())
    const application = usePublicJobApplication('job-1')
    await flushPromises()

    const submitted = await application.submit(values)

    expect(submitted).toBe(true)
    expect(publicJobsApi.apply).toHaveBeenCalledWith('job-1', values)
    expect(application.isSubmitted.value).toBe(true)
    expect(application.submitError.value).toBeNull()
  })

  it('explains that the candidate already applied', async () => {
    vi.mocked(publicJobsApi.get).mockResolvedValue(makeJobDetail({ status: 'published' }))
    vi.mocked(publicJobsApi.apply).mockRejectedValue(makeApiError(409, 'APPLICATION_ALREADY_EXISTS'))
    const application = usePublicJobApplication('job-1')
    await flushPromises()

    const submitted = await application.submit(values)

    expect(submitted).toBe(false)
    expect(application.isSubmitted.value).toBe(false)
    expect(application.submitError.value).toBe('Você já se candidatou a esta vaga.')
    expect(application.isSubmitting.value).toBe(false)
  })

  it('explains an invalid resume rejected by the server', async () => {
    vi.mocked(publicJobsApi.get).mockResolvedValue(makeJobDetail({ status: 'published' }))
    vi.mocked(publicJobsApi.apply).mockRejectedValue(makeApiError(400, 'INVALID_RESUME'))
    const application = usePublicJobApplication('job-1')
    await flushPromises()

    await application.submit(values)

    expect(application.submitError.value).toBe('Envie o currículo em PDF com até 5 MB.')
  })
})
