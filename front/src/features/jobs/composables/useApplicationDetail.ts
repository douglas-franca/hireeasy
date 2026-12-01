import { type MaybeRefOrGetter, computed, shallowRef, toValue, watch } from 'vue'

import { useCompanyStore } from '@/features/company/stores/company'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type Application, type CriterionScore } from '@/features/jobs/services/api/jobs.types'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useApplicationDetail(
  jobId: MaybeRefOrGetter<string>,
  applications: MaybeRefOrGetter<Application[]>,
) {
  const companyStore = useCompanyStore()
  const isOpen = shallowRef(false)
  const selectedId = shallowRef<string | null>(null)
  const criteria = shallowRef<CriterionScore[]>([])
  const isLoading = shallowRef(false)
  const errorMessage = shallowRef<string | null>(null)
  const application = computed(
    () => toValue(applications).find((candidate) => candidate.id === selectedId.value) ?? null,
  )
  let latestRequest = 0

  function startRequest() {
    latestRequest += 1
    isLoading.value = true
    errorMessage.value = null

    return latestRequest
  }

  function isLatest(request: number) {
    return request === latestRequest
  }

  function applyCriteria(request: number, scores: CriterionScore[]) {
    if (isLatest(request)) criteria.value = scores
  }

  function applyFailure(request: number, error: unknown) {
    if (!isLatest(request)) return

    criteria.value = []
    errorMessage.value = getApiErrorMessage(error)
  }

  function finishRequest(request: number) {
    if (isLatest(request)) isLoading.value = false
  }

  async function loadCriteria(applicationId: string) {
    const companyId = companyStore.selectedCompany?.id

    if (!companyId) return

    const request = startRequest()

    try {
      const detail = await jobsApi.getApplication(companyId, toValue(jobId), applicationId)
      applyCriteria(request, detail.criteria)
    } catch (error) {
      applyFailure(request, error)
    } finally {
      finishRequest(request)
    }
  }

  async function open(selected: Application) {
    selectedId.value = selected.id
    criteria.value = []
    isOpen.value = true

    await loadCriteria(selected.id)
  }

  function close() {
    isOpen.value = false
  }

  watch(
    () => ({ id: selectedId.value, evaluatedAt: application.value?.evaluation.evaluated_at ?? null }),
    (current, previous) => {
      if (!isOpen.value || current.id === null || current.id !== previous.id) return

      if (current.evaluatedAt === null || current.evaluatedAt === previous.evaluatedAt) return

      void loadCriteria(current.id)
    },
  )

  return { isOpen, application, criteria, isLoading, errorMessage, open, close }
}
