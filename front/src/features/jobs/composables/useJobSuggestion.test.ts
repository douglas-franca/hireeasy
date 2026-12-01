import { AxiosError, type AxiosResponse } from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { toast } from 'vue-sonner'

import { useCompanyStore } from '@/features/company/stores/company'
import { useJobSuggestion } from '@/features/jobs/composables/useJobSuggestion'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { makeCompany, makeJobSuggestion, makeSuggestedCriterion } from '@/test-utils/factories'

vi.mock('@/features/jobs/services/api/jobs.api', () => ({
  jobsApi: { suggest: vi.fn() },
}))
vi.mock('vue-sonner', () => ({ toast: { success: vi.fn(), warning: vi.fn() } }))

const briefing = 'Preciso de uma pessoa para o backend em Go.'
const criterionValues = {
  name: 'Inglês',
  description: 'Leitura técnica',
  classification: 'desirable' as const,
  importance: 2,
}

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'x' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

describe('useJobSuggestion', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(jobsApi.suggest).mockReset()
    vi.mocked(toast.success).mockReset()
    useCompanyStore().add(makeCompany({ id: 'company-1' }))
  })

  it('starts without a draft', () => {
    const suggestion = useJobSuggestion()

    expect(suggestion.hasDraft.value).toBe(false)
    expect(suggestion.draftCriteria.value).toEqual([])
  })

  it('turns the AI answer into a reviewable draft', async () => {
    vi.mocked(jobsApi.suggest).mockResolvedValue(makeJobSuggestion())
    const suggestion = useJobSuggestion()

    const suggested = await suggestion.suggest(briefing)

    expect(suggested).toBe(true)
    expect(jobsApi.suggest).toHaveBeenCalledWith('company-1', { briefing })
    expect(suggestion.hasDraft.value).toBe(true)
    expect(suggestion.draftJob.value?.name).toBe('Desenvolvedora Backend Go')
    expect(suggestion.draftJob.value?.responsibilities).toEqual(['Desenhar APIs', 'Escrever testes'])
    expect(suggestion.draftCriteria.value.map((criterion) => criterion.id)).toEqual([
      'draft-1',
      'draft-2',
    ])
    expect(suggestion.assumptions.value).toEqual(['Trabalho remoto.'])
    expect(suggestion.warnings.value).toEqual([
      { type: 'few_criteria', message: 'Considere adicionar mais critérios.' },
    ])
    expect(suggestion.isSuggesting.value).toBe(false)
    expect(toast.success).toHaveBeenCalledWith(
      'Rascunho gerado. Revise os campos antes de criar a vaga.',
    )
  })

  it('replaces the previous draft and asks the form to start over', async () => {
    vi.mocked(jobsApi.suggest)
      .mockResolvedValueOnce(makeJobSuggestion())
      .mockResolvedValueOnce(
        makeJobSuggestion({ criteria: [makeSuggestedCriterion({ name: 'Novo' })], assumptions: [] }),
      )
    const suggestion = useJobSuggestion()
    await suggestion.suggest(briefing)
    const firstVersion = suggestion.draftVersion.value

    await suggestion.suggest(briefing)

    expect(suggestion.draftVersion.value).toBeGreaterThan(firstVersion)
    expect(suggestion.draftCriteria.value.map((criterion) => criterion.name)).toEqual(['Novo'])
    expect(suggestion.assumptions.value).toEqual([])
  })

  it('keeps the current draft and explains the failure when the AI is unavailable', async () => {
    vi.mocked(jobsApi.suggest).mockResolvedValueOnce(makeJobSuggestion())
    const suggestion = useJobSuggestion()
    await suggestion.suggest(briefing)

    vi.mocked(jobsApi.suggest).mockRejectedValueOnce(makeApiError(503, 'AI_UNAVAILABLE'))
    const suggested = await suggestion.suggest(briefing)

    expect(suggested).toBe(false)
    expect(suggestion.errorMessage.value).toBe(
      'O assistente de IA está indisponível. Tente novamente em instantes.',
    )
    expect(suggestion.hasDraft.value).toBe(true)
    expect(suggestion.isSuggesting.value).toBe(false)
    expect(toast.success).toHaveBeenCalledTimes(1)
  })

  it('explains when the AI is rate limited and clears the message on the next try', async () => {
    vi.mocked(jobsApi.suggest).mockRejectedValueOnce(makeApiError(429, 'AI_RATE_LIMITED'))
    const suggestion = useJobSuggestion()

    await suggestion.suggest(briefing)
    expect(suggestion.errorMessage.value).toBe(
      'O assistente de IA está ocupado. Tente novamente em instantes.',
    )

    vi.mocked(jobsApi.suggest).mockResolvedValueOnce(makeJobSuggestion())
    await suggestion.suggest(briefing)
    expect(suggestion.errorMessage.value).toBeNull()
  })

  it('ignores a second request while one is running', async () => {
    vi.mocked(jobsApi.suggest).mockResolvedValue(makeJobSuggestion())
    const suggestion = useJobSuggestion()

    const first = suggestion.suggest(briefing)
    const second = await suggestion.suggest(briefing)
    await first

    expect(second).toBe(false)
    expect(jobsApi.suggest).toHaveBeenCalledTimes(1)
  })

  it('does nothing without a selected company', async () => {
    useCompanyStore().reset()
    const suggestion = useJobSuggestion()

    expect(await suggestion.suggest(briefing)).toBe(false)
    expect(jobsApi.suggest).not.toHaveBeenCalled()
  })

  describe('reviewing the suggested criteria', () => {
    async function makeSuggestionWithDraft() {
      vi.mocked(jobsApi.suggest).mockResolvedValue(makeJobSuggestion())
      const suggestion = useJobSuggestion()
      await suggestion.suggest(briefing)

      return suggestion
    }

    it('removes a criterion', async () => {
      const suggestion = await makeSuggestionWithDraft()

      suggestion.removeCriterion('draft-1')

      expect(suggestion.draftCriteria.value.map((criterion) => criterion.name)).toEqual(['PostgreSQL'])
    })

    it('adds a criterion through the dialog and closes it', async () => {
      const suggestion = await makeSuggestionWithDraft()

      suggestion.openAddCriterion()
      expect(suggestion.isCriterionDialogOpen.value).toBe(true)
      expect(suggestion.editingCriterion.value).toBeNull()

      suggestion.saveCriterion(criterionValues)

      expect(suggestion.draftCriteria.value).toHaveLength(3)
      expect(suggestion.draftCriteria.value[2]).toMatchObject(criterionValues)
      expect(suggestion.isCriterionDialogOpen.value).toBe(false)
    })

    it('edits a criterion through the dialog and closes it', async () => {
      const suggestion = await makeSuggestionWithDraft()
      const [first] = suggestion.draftCriteria.value

      suggestion.openEditCriterion(first as NonNullable<typeof first>)
      expect(suggestion.editingCriterion.value?.id).toBe('draft-1')

      suggestion.saveCriterion(criterionValues)

      expect(suggestion.draftCriteria.value).toHaveLength(2)
      expect(suggestion.draftCriteria.value[0]).toMatchObject({ ...criterionValues, id: 'draft-1' })
      expect(suggestion.isCriterionDialogOpen.value).toBe(false)
    })

    it('closes the dialog without changing anything', async () => {
      const suggestion = await makeSuggestionWithDraft()

      suggestion.openAddCriterion()
      suggestion.closeCriterionDialog()

      expect(suggestion.isCriterionDialogOpen.value).toBe(false)
      expect(suggestion.draftCriteria.value).toHaveLength(2)
    })

    it('exposes the edited criteria as API payloads', async () => {
      const suggestion = await makeSuggestionWithDraft()
      suggestion.removeCriterion('draft-2')
      suggestion.openAddCriterion()
      suggestion.saveCriterion(criterionValues)

      expect(suggestion.criterionPayloads.value).toEqual([
        {
          name: 'Experiência com Go',
          description: 'Pelo menos 2 anos com Go em produção.',
          classification: 'mandatory',
          importance: 5,
        },
        criterionValues,
      ])
    })
  })
})
