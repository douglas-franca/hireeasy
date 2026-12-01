import { type MaybeRefOrGetter, shallowRef, toValue, watch } from 'vue'

import { type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { publicJobsApi } from '@/features/public-jobs/services/api/publicJobs.api'
import { type ApplyToJobPayload } from '@/features/public-jobs/services/api/publicJobs.types'
import { toApiError } from '@/shared/lib/apiError'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function usePublicJobApplication(jobId: MaybeRefOrGetter<string>) {
  const job = shallowRef<JobDetail | null>(null)
  const isLoading = shallowRef(true)
  const isNotFound = shallowRef(false)
  const loadError = shallowRef<string | null>(null)
  const isSubmitting = shallowRef(false)
  const isSubmitted = shallowRef(false)
  const submitError = shallowRef<string | null>(null)

  async function load() {
    isLoading.value = true
    isNotFound.value = false
    loadError.value = null

    try {
      job.value = await publicJobsApi.get(toValue(jobId))
    } catch (error) {
      job.value = null
      isNotFound.value = toApiError(error).status === 404
      loadError.value = getApiErrorMessage(error)
    } finally {
      isLoading.value = false
    }
  }

  async function submit(values: ApplyToJobPayload) {
    if (isSubmitting.value || isSubmitted.value) return false

    submitError.value = null
    isSubmitting.value = true

    try {
      const payload: ApplyToJobPayload = {
        name: values.name,
        email: values.email,
        phone: values.phone,
        resume: values.resume,
      }
      await publicJobsApi.apply(toValue(jobId), payload)
      isSubmitted.value = true
      return true
    } catch (error) {
      submitError.value = getApiErrorMessage(error)
      return false
    } finally {
      isSubmitting.value = false
    }
  }

  watch(() => toValue(jobId), load, { immediate: true })

  return { job, isLoading, isNotFound, loadError, isSubmitting, isSubmitted, submitError, load, submit }
}
