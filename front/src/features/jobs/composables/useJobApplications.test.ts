import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'

import { useCompanyStore } from '@/features/company/stores/company'
import { useJobApplications } from '@/features/jobs/composables/useJobApplications'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { saveBlobAsFile } from '@/shared/lib/saveBlobAsFile'
import {
  makeApplication,
  makeCompany,
  makeEvaluation,
  makePendingEvaluation,
} from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { listApplications: vi.fn(), downloadResume: vi.fn() },
}))
vi.mock('@/shared/lib/saveBlobAsFile', () => ({ saveBlobAsFile: vi.fn() }))

describe('useJobApplications', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.listApplications).mockReset()
    vi.mocked(jobsApi.downloadResume).mockReset()
    vi.mocked(saveBlobAsFile).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('loads the applications of the job', async () => {
    const applications = [makeApplication()]
    vi.mocked(jobsApi.listApplications).mockResolvedValue(applications)

    const list = useJobApplications('job-1')
    await flushPromises()

    expect(jobsApi.listApplications).toHaveBeenCalledWith('company-1', 'job-1')
    expect(list.applications.value).toEqual(applications)
    expect(list.isLoading.value).toBe(false)
  })

  it('saves the resume using the original file name', async () => {
    const application = makeApplication({ id: 'application-7', resume_filename: 'ana.pdf' })
    const resume = new Blob(['%PDF-'])
    vi.mocked(jobsApi.listApplications).mockResolvedValue([application])
    vi.mocked(jobsApi.downloadResume).mockResolvedValue(resume)
    const list = useJobApplications('job-1')
    await flushPromises()

    await list.downloadResume(application)

    expect(jobsApi.downloadResume).toHaveBeenCalledWith('company-1', 'job-1', 'application-7')
    expect(saveBlobAsFile).toHaveBeenCalledWith(resume, 'ana.pdf')
    expect(list.downloadingId.value).toBeNull()
  })

  it('reports a failed download without saving anything', async () => {
    const application = makeApplication()
    vi.mocked(jobsApi.listApplications).mockResolvedValue([application])
    vi.mocked(jobsApi.downloadResume).mockRejectedValue(new Error('network'))
    const list = useJobApplications('job-1')
    await flushPromises()

    await list.downloadResume(application)

    expect(saveBlobAsFile).not.toHaveBeenCalled()
    expect(list.downloadError.value).toBe('Não foi possível baixar o currículo.')
  })

  describe('evaluation polling', () => {
    const evaluating = makeApplication({ evaluation: makePendingEvaluation({ status: 'evaluating' }) })
    const evaluated = makeApplication({ evaluation: makeEvaluation() })

    afterEach(() => {
      vi.useRealTimers()
    })

    it('refreshes silently without showing the loading state', async () => {
      vi.mocked(jobsApi.listApplications).mockResolvedValueOnce([makeApplication()])
      const list = useJobApplications('job-1')
      await flushPromises()

      vi.mocked(jobsApi.listApplications).mockResolvedValueOnce([evaluated])
      const refreshing = list.refresh()

      expect(list.isLoading.value).toBe(false)
      await refreshing
      expect(list.applications.value).toEqual([evaluated])
    })

    it('keeps the current list when a refresh fails', async () => {
      vi.mocked(jobsApi.listApplications).mockResolvedValueOnce([evaluated])
      const list = useJobApplications('job-1')
      await flushPromises()

      vi.mocked(jobsApi.listApplications).mockRejectedValueOnce(new Error('network'))
      await list.refresh()

      expect(list.applications.value).toEqual([evaluated])
      expect(list.errorMessage.value).toBeNull()
    })

    it('polls every 3 seconds while an application is being evaluated and stops afterwards', async () => {
      vi.useFakeTimers()
      vi.mocked(jobsApi.listApplications)
        .mockResolvedValueOnce([evaluating])
        .mockResolvedValueOnce([evaluating])
        .mockResolvedValue([evaluated])
      const list = useJobApplications('job-1')
      await vi.advanceTimersByTimeAsync(0)
      expect(jobsApi.listApplications).toHaveBeenCalledTimes(1)
      expect(list.hasEvaluationInProgress.value).toBe(true)

      await vi.advanceTimersByTimeAsync(3000)
      expect(jobsApi.listApplications).toHaveBeenCalledTimes(2)

      await vi.advanceTimersByTimeAsync(3000)
      expect(jobsApi.listApplications).toHaveBeenCalledTimes(3)
      expect(list.hasEvaluationInProgress.value).toBe(false)

      await vi.advanceTimersByTimeAsync(15_000)
      expect(jobsApi.listApplications).toHaveBeenCalledTimes(3)
    })

    it('does not poll when nothing is being evaluated', async () => {
      vi.useFakeTimers()
      vi.mocked(jobsApi.listApplications).mockResolvedValue([evaluated])
      useJobApplications('job-1')
      await vi.advanceTimersByTimeAsync(0)

      await vi.advanceTimersByTimeAsync(15_000)

      expect(jobsApi.listApplications).toHaveBeenCalledTimes(1)
    })

    it('stops polling when the page scope is disposed', async () => {
      vi.useFakeTimers()
      vi.mocked(jobsApi.listApplications).mockResolvedValue([evaluating])
      const scope = effectScope()
      scope.run(() => useJobApplications('job-1'))
      await vi.advanceTimersByTimeAsync(0)
      expect(jobsApi.listApplications).toHaveBeenCalledTimes(1)

      scope.stop()
      await vi.advanceTimersByTimeAsync(15_000)

      expect(jobsApi.listApplications).toHaveBeenCalledTimes(1)
    })
  })
})
