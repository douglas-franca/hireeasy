import { computed, shallowRef, watch } from 'vue'

import { useCompanyStore } from '@/features/company/stores/company'
import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import { type Job } from '@/features/jobs/services/api/jobs.types'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useJobList() {
  const companyStore = useCompanyStore()
  const jobs = shallowRef<Job[]>([])
  const isLoading = shallowRef(true)
  const errorMessage = shallowRef<string | null>(null)
  const companyId = computed(() => companyStore.selectedCompany?.id ?? null)

  async function load() {
    const requestedCompanyId = companyId.value

    if (!requestedCompanyId) return

    isLoading.value = true
    errorMessage.value = null

    try {
      const loadedJobs = await jobsApi.list(requestedCompanyId)

      if (companyId.value !== requestedCompanyId) return

      jobs.value = loadedJobs
      isLoading.value = false
    } catch (error) {
      if (companyId.value !== requestedCompanyId) return

      errorMessage.value = getApiErrorMessage(error)
      isLoading.value = false
    }
  }

  watch(companyId, load, { immediate: true })

  return { jobs, isLoading, errorMessage, load }
}
