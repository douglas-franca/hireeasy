import { type MaybeRefOrGetter, computed, shallowRef, toValue } from 'vue'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { useCompanyStore } from '@/features/company/stores/company'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type Application } from '@/features/jobs/services/api/jobs.types'
import { toApiError } from '@/shared/lib/apiError'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useApplicationEvaluation(
  jobId: MaybeRefOrGetter<string>,
  onQueued: () => Promise<void> | void,
) {
  const companyStore = useCompanyStore()
  const isEvaluatingAll = shallowRef(false)
  const evaluatingId = shallowRef<string | null>(null)
  const errorMessage = shallowRef<string | null>(null)
  const isBusy = computed(() => isEvaluatingAll.value || evaluatingId.value !== null)

  function notifyQueued(queued: number) {
    const { t } = i18n.global

    if (queued === 0) {
      toast.info(t('jobs.applications.ranking.nothingToEvaluate'))
      return
    }

    toast.success(t('jobs.applications.ranking.queued', { count: queued }, queued))
  }

  async function evaluateAll() {
    const companyId = companyStore.selectedCompany?.id

    if (!companyId || isBusy.value) return false

    errorMessage.value = null
    isEvaluatingAll.value = true

    try {
      const { queued } = await jobsApi.evaluateApplications(companyId, toValue(jobId))
      notifyQueued(queued)
      await onQueued()
      return true
    } catch (error) {
      errorMessage.value = getApiErrorMessage(error)
      return false
    } finally {
      isEvaluatingAll.value = false
    }
  }

  async function evaluateOne(application: Application) {
    const companyId = companyStore.selectedCompany?.id

    if (!companyId || isBusy.value) return false

    errorMessage.value = null
    evaluatingId.value = application.id

    try {
      const { queued } = await jobsApi.evaluateApplication(companyId, toValue(jobId), application.id)
      notifyQueued(queued)
      await onQueued()
      return true
    } catch (error) {
      errorMessage.value = getApiErrorMessage(error)

      if (toApiError(error).code === 'EVALUATION_IN_PROGRESS') await onQueued()

      return false
    } finally {
      evaluatingId.value = null
    }
  }

  return { isEvaluatingAll, evaluatingId, errorMessage, evaluateAll, evaluateOne }
}
