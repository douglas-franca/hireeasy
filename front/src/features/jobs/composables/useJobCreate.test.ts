import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toast } from 'vue-sonner'

import { useCompanyStore } from '@/features/company/stores/company'
import { useJobCreate } from '@/features/jobs/composables/useJobCreate'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { makeCompany, makeCriterion, makeJob } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { create: vi.fn(), addCriterion: vi.fn() },
}))
vi.mock('vue-sonner', () => ({ toast: { success: vi.fn(), warning: vi.fn() } }))

describe('useJobCreate', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.create).mockReset()
    vi.mocked(jobsApi.addCriterion).mockReset()
    vi.mocked(toast.success).mockReset()
    vi.mocked(toast.warning).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('creates the draft with an explicit responsibilities list and returns the result', async () => {
    const job = makeJob({ id: 'job-9' })
    vi.mocked(jobsApi.create).mockResolvedValue(job)

    const create = useJobCreate()
    const created = await create.submit({
      name: 'Vaga',
      description: 'Descrição',
      seniority: '',
      responsibilities: [],
    })

    expect(jobsApi.create).toHaveBeenCalledWith('company-1', {
      name: 'Vaga',
      description: 'Descrição',
      responsibilities: [],
    })
    expect(created).toEqual({ job, addedCount: 0, failedCount: 0 })
    expect(create.errorMessage.value).toBeNull()
    expect(toast.success).toHaveBeenCalledWith('Rascunho criado. Agora adicione os critérios.')
  })

  it('returns null and keeps a message when the API rejects the job', async () => {
    vi.mocked(jobsApi.create).mockRejectedValue(new Error('network'))

    const create = useJobCreate()
    const created = await create.submit({
      name: 'Vaga',
      description: 'Descrição',
      seniority: 'junior',
      responsibilities: ['Algo'],
    })

    expect(created).toBeNull()
    expect(create.errorMessage.value).toBe('Não foi possível concluir a solicitação. Tente novamente.')
    expect(create.isSubmitting.value).toBe(false)
  })

  it('also adds the reviewed criteria and tells how many were added', async () => {
    const job = makeJob({ id: 'job-9' })
    vi.mocked(jobsApi.create).mockResolvedValue(job)
    vi.mocked(jobsApi.addCriterion).mockResolvedValue(makeCriterion())
    const criteria = [
      { name: 'Go', description: 'Go em produção', classification: 'mandatory' as const, importance: 5 },
      { name: 'SQL', description: 'Modelagem', classification: 'desirable' as const, importance: 2 },
    ]

    const create = useJobCreate()
    const created = await create.submit(
      { name: 'Vaga', description: 'Descrição', seniority: 'mid', responsibilities: [] },
      criteria,
    )

    expect(jobsApi.addCriterion).toHaveBeenNthCalledWith(1, 'company-1', 'job-9', criteria[0])
    expect(jobsApi.addCriterion).toHaveBeenNthCalledWith(2, 'company-1', 'job-9', criteria[1])
    expect(created).toEqual({ job, addedCount: 2, failedCount: 0 })
    expect(toast.success).toHaveBeenCalledWith('Rascunho criado com 2 critérios.')
  })

  it('uses the singular when a single criterion was added', async () => {
    vi.mocked(jobsApi.create).mockResolvedValue(makeJob())
    vi.mocked(jobsApi.addCriterion).mockResolvedValue(makeCriterion())

    await useJobCreate().submit(
      { name: 'Vaga', description: 'Descrição', seniority: '', responsibilities: [] },
      [{ name: 'Go', description: 'Go', classification: 'mandatory', importance: 5 }],
    )

    expect(toast.success).toHaveBeenCalledWith('Rascunho criado com 1 critério.')
  })

  it('reports criteria that could not be added while still returning the job', async () => {
    const job = makeJob({ id: 'job-9' })
    vi.mocked(jobsApi.create).mockResolvedValue(job)
    vi.mocked(jobsApi.addCriterion).mockRejectedValue(new Error('network'))

    const create = useJobCreate()
    const created = await create.submit(
      { name: 'Vaga', description: 'Descrição', seniority: '', responsibilities: [] },
      [{ name: 'Go', description: 'Go', classification: 'mandatory', importance: 5 }],
    )

    expect(created).toEqual({ job, addedCount: 0, failedCount: 1 })
    expect(create.errorMessage.value).toBeNull()
    expect(toast.warning).toHaveBeenCalledWith(
      '1 critério não foi adicionado. Adicione-o na aba Critérios.',
    )
    expect(toast.success).not.toHaveBeenCalled()
  })

  it('does not announce anything when the job could not be created', async () => {
    vi.mocked(jobsApi.create).mockRejectedValue(new Error('network'))

    await useJobCreate().submit({
      name: 'Vaga',
      description: 'Descrição',
      seniority: '',
      responsibilities: [],
    })

    expect(toast.success).not.toHaveBeenCalled()
    expect(toast.warning).not.toHaveBeenCalled()
  })
})
