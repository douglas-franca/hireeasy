import { shallowRef } from 'vue'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { useCompanyStore } from '@/features/company/stores/company'
import { toCreateJobPayload } from '@/features/jobs/model/jobPayload'
import { type CreateJobFormValues } from '@/features/jobs/model/jobValidation'
import {
  type CreateCriterionPayload,
  type CreateJobPayload,
} from '@/features/jobs/services/api/jobs.types'
import {
  type CreateJobWithCriteriaResult,
  createJobWithCriteria,
} from '@/features/jobs/services/use-cases/createJobWithCriteria'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

function announceCreation({ addedCount, failedCount }: CreateJobWithCriteriaResult) {
  const { t } = i18n.global

  if (failedCount > 0) {
    toast.warning(t('jobs.create.partial', { count: failedCount }, failedCount))
    return
  }

  if (addedCount > 0) {
    toast.success(t('jobs.create.createdWithCriteria', { count: addedCount }, addedCount))
    return
  }

  toast.success(t('jobs.create.created'))
}

export function useJobCreate() {
  const companyStore = useCompanyStore()
  const isSubmitting = shallowRef(false)
  const errorMessage = shallowRef<string | null>(null)

  async function submit(
    values: CreateJobFormValues,
    criteria: CreateCriterionPayload[] = [],
  ): Promise<CreateJobWithCriteriaResult | null> {
    const companyId = companyStore.selectedCompany?.id

    if (!companyId || isSubmitting.value) return null

    errorMessage.value = null
    isSubmitting.value = true

    try {
      const payload: CreateJobPayload = toCreateJobPayload(values)
      const result = await createJobWithCriteria(companyId, payload, criteria)
      announceCreation(result)
      return result
    } catch (error) {
      errorMessage.value = getApiErrorMessage(error)
      return null
    } finally {
      isSubmitting.value = false
    }
  }

  return { isSubmitting, errorMessage, submit }
}
