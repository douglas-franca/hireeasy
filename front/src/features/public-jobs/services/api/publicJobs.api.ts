import { type Application, type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { type ApplyToJobPayload } from '@/features/public-jobs/services/api/publicJobs.types'
import { http } from '@/shared/lib/http'

export const publicJobsApi = {
  async get(jobId: string) {
    const response = await http.get<JobDetail>(`/jobs/${jobId}`)
    return response.data
  },

  async apply(jobId: string, payload: ApplyToJobPayload) {
    const body = new FormData()

    body.append('name', payload.name)
    body.append('email', payload.email)
    if (payload.phone) body.append('phone', payload.phone)
    body.append('resume', payload.resume)

    const response = await http.post<Application>(`/jobs/${jobId}/applications`, body)
    return response.data
  },
}
