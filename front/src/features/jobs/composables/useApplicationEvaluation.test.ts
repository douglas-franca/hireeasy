import { AxiosError, type AxiosResponse } from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toast } from 'vue-sonner'

import { useCompanyStore } from '@/features/company/stores/company'
import { useApplicationEvaluation } from '@/features/jobs/composables/useApplicationEvaluation'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { makeApplication, makeCompany } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { evaluateApplications: vi.fn(), evaluateApplication: vi.fn() },
}))
vi.mock('vue-sonner', () => ({ toast: { success: vi.fn(), info: vi.fn(), error: vi.fn() } }))

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'x' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

describe('useApplicationEvaluation', () => {
  const onQueued = vi.fn()

  beforeEach(() => {
    setActivePinia(createPinia())
    onQueued.mockReset()
    vi.mocked(jobsApi.evaluateApplications).mockReset()
    vi.mocked(jobsApi.evaluateApplication).mockReset()
    vi.mocked(toast.success).mockReset()
    vi.mocked(toast.info).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('queues every pending application and refreshes the list', async () => {
    vi.mocked(jobsApi.evaluateApplications).mockResolvedValue({ queued: 3 })

    const evaluation = useApplicationEvaluation('job-1', onQueued)
    const started = await evaluation.evaluateAll()

    expect(started).toBe(true)
    expect(jobsApi.evaluateApplications).toHaveBeenCalledWith('company-1', 'job-1')
    expect(onQueued).toHaveBeenCalledTimes(1)
    expect(toast.success).toHaveBeenCalledWith('3 currículos na fila de avaliação.')
    expect(evaluation.isEvaluatingAll.value).toBe(false)
  })

  it('uses the singular when only one resume was queued', async () => {
    vi.mocked(jobsApi.evaluateApplications).mockResolvedValue({ queued: 1 })

    await useApplicationEvaluation('job-1', onQueued).evaluateAll()

    expect(toast.success).toHaveBeenCalledWith('1 currículo na fila de avaliação.')
  })

  it('tells the user when there was nothing to evaluate', async () => {
    vi.mocked(jobsApi.evaluateApplications).mockResolvedValue({ queued: 0 })

    const started = await useApplicationEvaluation('job-1', onQueued).evaluateAll()

    expect(started).toBe(true)
    expect(toast.info).toHaveBeenCalledWith('Nenhum currículo para avaliar.')
  })

  it('explains that the job must be published first', async () => {
    vi.mocked(jobsApi.evaluateApplications).mockRejectedValue(makeApiError(409, 'JOB_NOT_PUBLISHED'))

    const evaluation = useApplicationEvaluation('job-1', onQueued)
    const started = await evaluation.evaluateAll()

    expect(started).toBe(false)
    expect(evaluation.errorMessage.value).toBe('Publique a vaga antes de avaliar as candidaturas.')
    expect(onQueued).not.toHaveBeenCalled()
  })

  it('queues a single application and tracks which one is being started', async () => {
    const application = makeApplication({ id: 'application-7' })
    vi.mocked(jobsApi.evaluateApplication).mockResolvedValue({ queued: 1 })
    const evaluation = useApplicationEvaluation('job-1', onQueued)

    const starting = evaluation.evaluateOne(application)
    expect(evaluation.evaluatingId.value).toBe('application-7')
    const started = await starting

    expect(started).toBe(true)
    expect(jobsApi.evaluateApplication).toHaveBeenCalledWith('company-1', 'job-1', 'application-7')
    expect(onQueued).toHaveBeenCalledTimes(1)
    expect(evaluation.evaluatingId.value).toBeNull()
  })

  it('resyncs the list when the application was already being evaluated', async () => {
    vi.mocked(jobsApi.evaluateApplication).mockRejectedValue(makeApiError(409, 'EVALUATION_IN_PROGRESS'))
    const evaluation = useApplicationEvaluation('job-1', onQueued)

    const started = await evaluation.evaluateOne(makeApplication())

    expect(started).toBe(false)
    expect(evaluation.errorMessage.value).toBe('Esta candidatura já está sendo avaliada.')
    expect(onQueued).toHaveBeenCalledTimes(1)
  })

  it('ignores a second request while one is in flight', async () => {
    vi.mocked(jobsApi.evaluateApplications).mockResolvedValue({ queued: 1 })
    const evaluation = useApplicationEvaluation('job-1', onQueued)

    const first = evaluation.evaluateAll()
    const second = await evaluation.evaluateAll()
    await first

    expect(second).toBe(false)
    expect(jobsApi.evaluateApplications).toHaveBeenCalledTimes(1)
  })
})
