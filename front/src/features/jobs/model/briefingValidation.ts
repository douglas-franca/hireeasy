import { z } from 'zod'

export const MINIMUM_BRIEFING_LENGTH = 20
export const MAXIMUM_BRIEFING_LENGTH = 4000

export const briefingSchema = z.object({
  briefing: z
    .string()
    .trim()
    .min(MINIMUM_BRIEFING_LENGTH, 'jobs.suggest.validation.briefingTooShort')
    .max(MAXIMUM_BRIEFING_LENGTH, 'jobs.suggest.validation.briefingTooLong'),
})
