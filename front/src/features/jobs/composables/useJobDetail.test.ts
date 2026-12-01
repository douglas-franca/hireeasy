import { flushPromises } from '@vue/test-utils'
import { AxiosError, type AxiosResponse } from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useCompanyStore } from '@/features/company/stores/company'
import { useJobDetail } from '@/features/jobs/composables/useJobDetail'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { makeCompany, makeCriterion, makeJob, makeJobDetail } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { get: vi.fn(), addCriterion: vi.fn(), publish: vi.fn() },
}))

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'x' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

const criterionValues = {
  name: 'Experiência com Go',
  description: 'Pelo menos 2 anos.',
  classification: 'mandatory' as const,
  importance: 4,
}

describe('useJobDetail', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.get).mockReset()
    vi.mocked(jobsApi.addCriterion).mockReset()
    vi.mocked(jobsApi.publish).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('loads the job of the selected company', async () => {
    const detail = makeJobDetail({ criteria: [makeCriterion()] })
    vi.mocked(jobsApi.get).mockResolvedValue(detail)

    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    expect(jobsApi.get).toHaveBeenCalledWith('company-1', 'job-1')
    expect(jobDetail.job.value).toEqual(detail)
    expect(jobDetail.isLoading.value).toBe(false)
  })

  it('flags a missing job so the page can offer a way back', async () => {
    vi.mocked(jobsApi.get).mockRejectedValue(makeApiError(404, 'JOB_NOT_FOUND'))

    const jobDetail = useJobDetail('job-404')
    await flushPromises()

    expect(jobDetail.job.value).toBeNull()
    expect(jobDetail.isNotFound.value).toBe(true)
  })

  it('appends a created criterion to the loaded job', async () => {
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [] }))
    const criterion = makeCriterion({ id: 'new' })
    vi.mocked(jobsApi.addCriterion).mockResolvedValue(criterion)
    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    const added = await jobDetail.addCriterion(criterionValues)

    expect(added).toBe(true)
    expect(jobsApi.addCriterion).toHaveBeenCalledWith('company-1', 'job-1', criterionValues)
    expect(jobDetail.job.value?.criteria).toEqual([criterion])
  })

  it('closes the criterion dialog after adding and keeps it open on failure', async () => {
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [] }))
    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    jobDetail.openCriterionDialog()
    expect(jobDetail.isCriterionDialogOpen.value).toBe(true)

    vi.mocked(jobsApi.addCriterion).mockRejectedValue(makeApiError(409, 'JOB_NOT_DRAFT'))
    await jobDetail.addCriterion(criterionValues)
    expect(jobDetail.isCriterionDialogOpen.value).toBe(true)

    vi.mocked(jobsApi.addCriterion).mockResolvedValue(makeCriterion({ id: 'new' }))
    await jobDetail.addCriterion(criterionValues)
    expect(jobDetail.isCriterionDialogOpen.value).toBe(false)
    expect(jobDetail.criterionError.value).toBeNull()
  })

  it('clears a previous criterion error when the dialog is reopened', async () => {
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [] }))
    vi.mocked(jobsApi.addCriterion).mockRejectedValue(makeApiError(409, 'JOB_NOT_DRAFT'))
    const jobDetail = useJobDetail('job-1')
    await flushPromises()
    await jobDetail.addCriterion(criterionValues)
    expect(jobDetail.criterionError.value).not.toBeNull()

    jobDetail.closeCriterionDialog()
    jobDetail.openCriterionDialog()

    expect(jobDetail.criterionError.value).toBeNull()
  })

  it('keeps the criteria and reports the error when adding fails', async () => {
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [] }))
    vi.mocked(jobsApi.addCriterion).mockRejectedValue(makeApiError(409, 'JOB_NOT_DRAFT'))
    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    const added = await jobDetail.addCriterion(criterionValues)

    expect(added).toBe(false)
    expect(jobDetail.criterionError.value).toBe('A vaga já foi publicada e não pode mais ser alterada.')
    expect(jobDetail.job.value?.criteria).toEqual([])
  })

  it('publishes the job while keeping its criteria', async () => {
    const criterion = makeCriterion()
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [criterion] }))
    vi.mocked(jobsApi.publish).mockResolvedValue(
      makeJob({ status: 'published', published_at: '2026-11-03T12:00:00Z' }),
    )
    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    const published = await jobDetail.publish()

    expect(published).toBe(true)
    expect(jobsApi.publish).toHaveBeenCalledWith('company-1', 'job-1')
    expect(jobDetail.job.value?.status).toBe('published')
    expect(jobDetail.job.value?.published_at).toBe('2026-11-03T12:00:00Z')
    expect(jobDetail.job.value?.criteria).toEqual([criterion])
  })

  it('translates the missing-criteria error when publishing fails', async () => {
    vi.mocked(jobsApi.get).mockResolvedValue(makeJobDetail({ criteria: [] }))
    vi.mocked(jobsApi.publish).mockRejectedValue(makeApiError(400, 'JOB_CRITERIA_REQUIRED'))
    const jobDetail = useJobDetail('job-1')
    await flushPromises()

    const published = await jobDetail.publish()

    expect(published).toBe(false)
    expect(jobDetail.publishError.value).toBe('Adicione ao menos um critério antes de publicar a vaga.')
    expect(jobDetail.job.value?.status).toBe('draft')
  })
})
