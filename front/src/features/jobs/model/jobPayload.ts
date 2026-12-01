import { type CreateJobFormValues } from '@/features/jobs/model/jobValidation'
import { type CreateJobPayload } from '@/features/jobs/services/api/jobs.types'

export function toCreateJobPayload(values: CreateJobFormValues): CreateJobPayload {
  const payload: CreateJobPayload = {
    name: values.name,
    description: values.description,
    responsibilities: values.responsibilities,
  }

  if (values.seniority !== '') payload.seniority = values.seniority

  return payload
}
