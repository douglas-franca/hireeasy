import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { shallowRef } from 'vue'

import { useCompanyStore } from '@/features/company/stores/company'
import { useApplicationDetail } from '@/features/jobs/composables/useApplicationDetail'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type Application } from '@/features/jobs/services/api/jobs.types'
import {
  makeApplication,
  makeApplicationDetail,
  makeCompany,
  makeCriterionScore,
  makeEvaluation,
} from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { getApplication: vi.fn() },
}))

describe('useApplicationDetail', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.getApplication).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('opens with the row data and loads the criteria scores', async () => {
    const application = makeApplication({ id: 'a', evaluation: makeEvaluation() })
    const criteria = [makeCriterionScore({ score: 5 })]
    vi.mocked(jobsApi.getApplication).mockResolvedValue(makeApplicationDetail({ id: 'a', criteria }))
    const applications = shallowRef<Application[]>([application])
    const detail = useApplicationDetail('job-1', applications)

    const opening = detail.open(application)
    expect(detail.isOpen.value).toBe(true)
    expect(detail.application.value).toEqual(application)
    expect(detail.isLoading.value).toBe(true)
    await opening

    expect(jobsApi.getApplication).toHaveBeenCalledWith('company-1', 'job-1', 'a')
    expect(detail.criteria.value).toEqual(criteria)
    expect(detail.isLoading.value).toBe(false)
  })

  it('keeps the row data and reports an error when the detail cannot be loaded', async () => {
    const application = makeApplication({ id: 'a' })
    vi.mocked(jobsApi.getApplication).mockRejectedValue(new Error('network'))
    const detail = useApplicationDetail('job-1', shallowRef([application]))

    await detail.open(application)

    expect(detail.application.value).toEqual(application)
    expect(detail.criteria.value).toEqual([])
    expect(detail.errorMessage.value).toBe('Não foi possível concluir a solicitação. Tente novamente.')
  })

  it('discards the answer of a previous candidate when another one is opened', async () => {
    const first = makeApplication({ id: 'a' })
    const second = makeApplication({ id: 'b' })
    let resolveFirst: (value: ReturnType<typeof makeApplicationDetail>) => void = () => undefined
    vi.mocked(jobsApi.getApplication)
      .mockImplementationOnce(
        () =>
          new Promise((resolve) => {
            resolveFirst = resolve
          }),
      )
      .mockResolvedValueOnce(
        makeApplicationDetail({ id: 'b', criteria: [makeCriterionScore({ criterion_id: 'second' })] }),
      )
    const detail = useApplicationDetail('job-1', shallowRef([first, second]))

    const openingFirst = detail.open(first)
    await detail.open(second)
    resolveFirst(
      makeApplicationDetail({ id: 'a', criteria: [makeCriterionScore({ criterion_id: 'first' })] }),
    )
    await openingFirst

    expect(detail.application.value?.id).toBe('b')
    expect(detail.criteria.value.map((criterion) => criterion.criterion_id)).toEqual(['second'])
  })

  it('follows the live list item and reloads the scores after a re-evaluation', async () => {
    const before = makeApplication({
      id: 'a',
      evaluation: makeEvaluation({ evaluated_at: '2026-11-03T12:00:00Z' }),
    })
    vi.mocked(jobsApi.getApplication).mockResolvedValue(makeApplicationDetail({ id: 'a' }))
    const applications = shallowRef<Application[]>([before])
    const detail = useApplicationDetail('job-1', applications)
    await detail.open(before)
    expect(jobsApi.getApplication).toHaveBeenCalledTimes(1)

    const after = makeApplication({
      id: 'a',
      evaluation: makeEvaluation({ overall_score: 91, evaluated_at: '2026-11-04T12:00:00Z' }),
    })
    applications.value = [after]
    await flushPromises()

    expect(detail.application.value?.evaluation.overall_score).toBe(91)
    expect(jobsApi.getApplication).toHaveBeenCalledTimes(2)
  })

  it('closes without forgetting the last candidate', async () => {
    const application = makeApplication({ id: 'a' })
    vi.mocked(jobsApi.getApplication).mockResolvedValue(makeApplicationDetail({ id: 'a' }))
    const detail = useApplicationDetail('job-1', shallowRef([application]))
    await detail.open(application)

    detail.close()

    expect(detail.isOpen.value).toBe(false)
  })
})
