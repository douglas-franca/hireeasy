import { useIntervalFn } from '@vueuse/core'
import { type MaybeRefOrGetter, computed, shallowRef, toValue, watch } from 'vue'

import i18n from '@/app/i18n'
import { useCompanyStore } from '@/features/company/stores/company'
import { hasEvaluationInProgress } from '@/features/jobs/model/applicationRanking'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type Application } from '@/features/jobs/services/api/jobs.types'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'
import { saveBlobAsFile } from '@/shared/lib/saveBlobAsFile'

const POLLING_INTERVAL_MS = 3000

export function useJobApplications(jobId: MaybeRefOrGetter<string>) {
  const companyStore = useCompanyStore()
  const applications = shallowRef<Application[]>([])
  const isLoading = shallowRef(true)
  const errorMessage = shallowRef<string | null>(null)
  const downloadingId = shallowRef<string | null>(null)
  const downloadError = shallowRef<string | null>(null)
  const companyId = computed(() => companyStore.selectedCompany?.id ?? null)
  const isEvaluationInProgress = computed(() => hasEvaluationInProgress(applications.value))
  let isRefreshing = false

  async function load() {
    const requestedCompanyId = companyId.value

    if (!requestedCompanyId) return

    isLoading.value = true
    errorMessage.value = null

    try {
      applications.value = await jobsApi.listApplications(requestedCompanyId, toValue(jobId))
    } catch (error) {
      applications.value = []
      errorMessage.value = getApiErrorMessage(error)
    } finally {
      isLoading.value = false
    }
  }

  async function refresh() {
    const requestedCompanyId = companyId.value
    const requestedJobId = toValue(jobId)

    if (!requestedCompanyId || isRefreshing) return

    isRefreshing = true

    try {
      const loadedApplications = await jobsApi.listApplications(requestedCompanyId, requestedJobId)
      const isStillCurrent = companyId.value === requestedCompanyId && toValue(jobId) === requestedJobId

      if (isStillCurrent) applications.value = loadedApplications
    } catch {
      // A failed background refresh keeps the list on screen; the next poll tries again.
    } finally {
      isRefreshing = false
    }
  }

  async function downloadResume(application: Application) {
    if (!companyId.value || downloadingId.value) return false

    downloadError.value = null
    downloadingId.value = application.id

    try {
      const resume = await jobsApi.downloadResume(companyId.value, toValue(jobId), application.id)
      saveBlobAsFile(resume, application.resume_filename)
      return true
    } catch {
      downloadError.value = i18n.global.t('jobs.applications.downloadFailed')
      return false
    } finally {
      downloadingId.value = null
    }
  }

  const poller = useIntervalFn(refresh, POLLING_INTERVAL_MS, { immediate: false })

  watch(
    isEvaluationInProgress,
    (isInProgress) => {
      if (isInProgress) poller.resume()
      else poller.pause()
    },
    { immediate: true },
  )

  watch([companyId, () => toValue(jobId)], load, { immediate: true })

  return {
    applications,
    isLoading,
    errorMessage,
    downloadingId,
    downloadError,
    hasEvaluationInProgress: isEvaluationInProgress,
    load,
    refresh,
    downloadResume,
  }
}
