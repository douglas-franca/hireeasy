import { jobsApi } from '@/features/jobs/services/api/jobs.api'
import {
  type CreateCriterionPayload,
  type CreateJobPayload,
  type Job,
} from '@/features/jobs/services/api/jobs.types'

export interface CreateJobWithCriteriaResult {
  job: Job
  addedCount: number
  failedCount: number
}

export async function createJobWithCriteria(
  companyId: string,
  jobPayload: CreateJobPayload,
  criteria: CreateCriterionPayload[],
): Promise<CreateJobWithCriteriaResult> {
  const job = await jobsApi.create(companyId, jobPayload)
  let addedCount = 0
  let failedCount = 0

  for (const criterion of criteria) {
    try {
      // biome-ignore lint/performance/noAwaitInLoops: the API sets each criterion position by insertion order.
      await jobsApi.addCriterion(companyId, job.id, criterion)
      addedCount += 1
    } catch {
      failedCount += 1
    }
  }

  return { job, addedCount, failedCount }
}
