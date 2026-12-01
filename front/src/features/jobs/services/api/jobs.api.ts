import {
  type Application,
  type ApplicationDetail,
  type CreateCriterionPayload,
  type CreateJobPayload,
  type Criterion,
  type EvaluationQueued,
  type Job,
  type JobDetail,
  type JobSuggestion,
  type SuggestJobPayload,
} from '@/features/jobs/services/api/jobs.types'
import { companyPath } from '@/shared/lib/companyPath'
import { http } from '@/shared/lib/http'

const SUGGESTION_TIMEOUT_MS = 70_000

export const jobsApi = {
  async list(companyId: string) {
    const response = await http.get<Job[]>(companyPath(companyId, 'jobs'))
    return response.data
  },

  async create(companyId: string, payload: CreateJobPayload) {
    const response = await http.post<Job>(companyPath(companyId, 'jobs'), payload)
    return response.data
  },

  async get(companyId: string, jobId: string) {
    const response = await http.get<JobDetail>(companyPath(companyId, 'jobs', jobId))
    return response.data
  },

  async addCriterion(companyId: string, jobId: string, payload: CreateCriterionPayload) {
    const response = await http.post<Criterion>(
      companyPath(companyId, 'jobs', jobId, 'criteria'),
      payload,
    )
    return response.data
  },

  async publish(companyId: string, jobId: string) {
    const response = await http.post<Job>(companyPath(companyId, 'jobs', jobId, 'publish'))
    return response.data
  },

  async listApplications(companyId: string, jobId: string) {
    const response = await http.get<Application[]>(companyPath(companyId, 'jobs', jobId, 'applications'))
    return response.data
  },

  async downloadResume(companyId: string, jobId: string, applicationId: string) {
    const path = companyPath(companyId, 'jobs', jobId, 'applications', applicationId, 'resume')
    const response = await http.get<Blob>(path, { responseType: 'blob' })
    return response.data
  },

  async evaluateApplications(companyId: string, jobId: string) {
    const path = companyPath(companyId, 'jobs', jobId, 'applications', 'evaluate')
    const response = await http.post<EvaluationQueued>(path)
    return response.data
  },

  async evaluateApplication(companyId: string, jobId: string, applicationId: string) {
    const path = companyPath(companyId, 'jobs', jobId, 'applications', applicationId, 'evaluate')
    const response = await http.post<EvaluationQueued>(path)
    return response.data
  },

  async getApplication(companyId: string, jobId: string, applicationId: string) {
    const path = companyPath(companyId, 'jobs', jobId, 'applications', applicationId)
    const response = await http.get<ApplicationDetail>(path)
    return response.data
  },

  async suggest(companyId: string, payload: SuggestJobPayload) {
    const path = companyPath(companyId, 'jobs', 'suggest')
    const response = await http.post<JobSuggestion>(path, payload, { timeout: SUGGESTION_TIMEOUT_MS })
    return response.data
  },
}
