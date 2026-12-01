import { computed, shallowRef } from 'vue'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { useCompanyStore } from '@/features/company/stores/company'
import {
  addDraftCriterion,
  removeDraftCriterion,
  replaceDraftCriterion,
  toCriterionPayloads,
  toDraftCriteria,
  toFormValues,
} from '@/features/jobs/model/jobDraft'
import { type CreateJobFormInput, type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import {
  type Criterion,
  type JobSuggestion,
  type SuggestJobPayload,
  type SuggestionWarning,
} from '@/features/jobs/services/api/jobs.types'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useJobSuggestion() {
  const companyStore = useCompanyStore()
  const isSuggesting = shallowRef(false)
  const errorMessage = shallowRef<string | null>(null)
  const draftJob = shallowRef<CreateJobFormInput | null>(null)
  const draftVersion = shallowRef(0)
  const draftCriteria = shallowRef<Criterion[]>([])
  const assumptions = shallowRef<string[]>([])
  const warnings = shallowRef<SuggestionWarning[]>([])
  const isCriterionDialogOpen = shallowRef(false)
  const editingCriterion = shallowRef<Criterion | null>(null)
  const hasDraft = computed(() => draftJob.value !== null)
  const criterionPayloads = computed(() => toCriterionPayloads(draftCriteria.value))

  function applySuggestion(suggestion: JobSuggestion) {
    draftJob.value = toFormValues(suggestion.job)
    draftCriteria.value = toDraftCriteria(suggestion.criteria)
    assumptions.value = suggestion.assumptions
    warnings.value = suggestion.warnings
    draftVersion.value += 1
  }

  async function suggest(briefing: string) {
    const companyId = companyStore.selectedCompany?.id

    if (!companyId || isSuggesting.value) return false

    errorMessage.value = null
    isSuggesting.value = true

    try {
      const payload: SuggestJobPayload = { briefing }
      applySuggestion(await jobsApi.suggest(companyId, payload))
      toast.success(i18n.global.t('jobs.suggest.generated'))
      return true
    } catch (error) {
      errorMessage.value = getApiErrorMessage(error)
      return false
    } finally {
      isSuggesting.value = false
    }
  }

  function openAddCriterion() {
    editingCriterion.value = null
    isCriterionDialogOpen.value = true
  }

  function openEditCriterion(criterion: Criterion) {
    editingCriterion.value = criterion
    isCriterionDialogOpen.value = true
  }

  function closeCriterionDialog() {
    isCriterionDialogOpen.value = false
  }

  function saveCriterion(values: CriterionFormValues) {
    const editing = editingCriterion.value

    if (editing) draftCriteria.value = replaceDraftCriterion(draftCriteria.value, editing.id, values)
    else draftCriteria.value = addDraftCriterion(draftCriteria.value, values)

    closeCriterionDialog()
  }

  function removeCriterion(id: string) {
    draftCriteria.value = removeDraftCriterion(draftCriteria.value, id)
  }

  return {
    isSuggesting,
    errorMessage,
    draftJob,
    draftVersion,
    draftCriteria,
    assumptions,
    warnings,
    hasDraft,
    criterionPayloads,
    isCriterionDialogOpen,
    editingCriterion,
    suggest,
    openAddCriterion,
    openEditCriterion,
    closeCriterionDialog,
    saveCriterion,
    removeCriterion,
  }
}
