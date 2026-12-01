import { type MaybeRefOrGetter, computed, shallowRef, toValue, watch } from 'vue'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { useCompanyStore } from '@/features/company/stores/company'
import { type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type CreateCriterionPayload, type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { toApiError } from '@/shared/lib/apiError'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useJobDetail(jobId: MaybeRefOrGetter<string>) {
  const companyStore = useCompanyStore()
  const job = shallowRef<JobDetail | null>(null)
  const isLoading = shallowRef(true)
  const isNotFound = shallowRef(false)
  const errorMessage = shallowRef<string | null>(null)
  const isCriterionDialogOpen = shallowRef(false)
  const isAddingCriterion = shallowRef(false)
  const criterionError = shallowRef<string | null>(null)
  const isPublishing = shallowRef(false)
  const publishError = shallowRef<string | null>(null)
  const companyId = computed(() => companyStore.selectedCompany?.id ?? null)

  async function load() {
    const requestedCompanyId = companyId.value
    const requestedJobId = toValue(jobId)

    if (!requestedCompanyId) return

    isLoading.value = true
    isNotFound.value = false
    errorMessage.value = null

    try {
      job.value = await jobsApi.get(requestedCompanyId, requestedJobId)
    } catch (error) {
      job.value = null
      isNotFound.value = toApiError(error).status === 404
      errorMessage.value = getApiErrorMessage(error)
    } finally {
      isLoading.value = false
    }
  }

  async function addCriterion(values: CriterionFormValues) {
    const currentJob = job.value

    if (!(companyId.value && currentJob) || isAddingCriterion.value) return false

    criterionError.value = null
    isAddingCriterion.value = true

    try {
      const payload: CreateCriterionPayload = {
        name: values.name,
        description: values.description,
        classification: values.classification,
        importance: values.importance,
      }
      const criterion = await jobsApi.addCriterion(companyId.value, currentJob.id, payload)
      job.value = { ...currentJob, criteria: [...currentJob.criteria, criterion] }
      isCriterionDialogOpen.value = false
      toast.success(i18n.global.t('jobs.criteria.added'))
      return true
    } catch (error) {
      criterionError.value = getApiErrorMessage(error)
      return false
    } finally {
      isAddingCriterion.value = false
    }
  }

  async function publish() {
    const currentJob = job.value

    if (!(companyId.value && currentJob) || isPublishing.value) return false

    publishError.value = null
    isPublishing.value = true

    try {
      const publishedJob = await jobsApi.publish(companyId.value, currentJob.id)
      job.value = { ...currentJob, ...publishedJob, criteria: currentJob.criteria }
      toast.success(i18n.global.t('jobs.publish.published'))
      return true
    } catch (error) {
      publishError.value = getApiErrorMessage(error)
      return false
    } finally {
      isPublishing.value = false
    }
  }

  function openCriterionDialog() {
    criterionError.value = null
    isCriterionDialogOpen.value = true
  }

  function closeCriterionDialog() {
    if (isAddingCriterion.value) return

    isCriterionDialogOpen.value = false
  }

  watch([companyId, () => toValue(jobId)], load, { immediate: true })

  return {
    job,
    isLoading,
    isNotFound,
    errorMessage,
    isCriterionDialogOpen,
    isAddingCriterion,
    criterionError,
    isPublishing,
    publishError,
    load,
    addCriterion,
    publish,
    openCriterionDialog,
    closeCriterionDialog,
  }
}
