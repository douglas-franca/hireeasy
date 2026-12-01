import { z } from 'zod'

const MAXIMUM_NAME_LENGTH = 255
const MINIMUM_IMPORTANCE = 1
const MAXIMUM_IMPORTANCE = 5

export const createJobSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'jobs.validation.nameRequired')
    .max(MAXIMUM_NAME_LENGTH, 'jobs.validation.nameTooLong'),
  description: z.string().trim().min(1, 'jobs.validation.descriptionRequired'),
  seniority: z.enum(['', 'intern', 'junior', 'mid', 'senior']),
  responsibilities: z
    .array(z.string())
    .transform((items) => items.map((item) => item.trim()).filter((item) => item !== '')),
})

export const criterionSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'jobs.validation.criterionNameRequired')
    .max(MAXIMUM_NAME_LENGTH, 'jobs.validation.criterionNameTooLong'),
  description: z.string().trim().min(1, 'jobs.validation.criterionDescriptionRequired'),
  classification: z.enum(['mandatory', 'desirable'], 'jobs.validation.classificationRequired'),
  importance: z
    .number('jobs.validation.importanceInvalid')
    .int('jobs.validation.importanceInvalid')
    .min(MINIMUM_IMPORTANCE, 'jobs.validation.importanceInvalid')
    .max(MAXIMUM_IMPORTANCE, 'jobs.validation.importanceInvalid'),
})

export type CreateJobFormValues = z.output<typeof createJobSchema>
export type CreateJobFormInput = z.input<typeof createJobSchema>
export type CriterionFormValues = z.infer<typeof criterionSchema>
