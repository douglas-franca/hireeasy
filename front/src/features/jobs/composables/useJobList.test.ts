import { flushPromises } from '@vue/test-utils'
import { AxiosError, type AxiosResponse } from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useCompanyStore } from '@/features/company/stores/company'
import { useJobList } from '@/features/jobs/composables/useJobList'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { makeCompany, makeJob } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { list: vi.fn() },
}))

describe('useJobList', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.list).mockReset()
  })

  it('loads the jobs of the selected company', async () => {
    const jobs = [makeJob()]
    vi.mocked(jobsApi.list).mockResolvedValue(jobs)
    useCompanyStore().add(makeCompany({ id: 'company-1' }))

    const list = useJobList()
    await flushPromises()

    expect(jobsApi.list).toHaveBeenCalledWith('company-1')
    expect(list.jobs.value).toEqual(jobs)
    expect(list.isLoading.value).toBe(false)
  })

  it('waits for a company before loading', async () => {
    const list = useJobList()
    await flushPromises()

    expect(jobsApi.list).not.toHaveBeenCalled()
    expect(list.isLoading.value).toBe(true)

    vi.mocked(jobsApi.list).mockResolvedValue([])
    useCompanyStore().add(makeCompany({ id: 'company-2' }))
    await flushPromises()

    expect(jobsApi.list).toHaveBeenCalledWith('company-2')
    expect(list.isLoading.value).toBe(false)
  })

  it('reloads when another company is selected', async () => {
    vi.mocked(jobsApi.list).mockResolvedValue([])
    const store = useCompanyStore()
    store.add(makeCompany({ id: 'company-1' }))
    useJobList()
    await flushPromises()

    store.add(makeCompany({ id: 'company-2', name: 'Outra' }))
    await flushPromises()

    expect(jobsApi.list).toHaveBeenLastCalledWith('company-2')
  })

  it('exposes a translated error when loading fails', async () => {
    const response = {
      status: 500,
      data: { error: { code: 'INTERNAL_ERROR', message: 'boom' } },
    } as AxiosResponse
    vi.mocked(jobsApi.list).mockRejectedValue(
      new AxiosError('x', undefined, undefined, undefined, response),
    )
    useCompanyStore().add(makeCompany())

    const list = useJobList()
    await flushPromises()

    expect(list.errorMessage.value).toBe('Ocorreu um erro inesperado. Tente novamente em instantes.')
    expect(list.isLoading.value).toBe(false)
  })
})
