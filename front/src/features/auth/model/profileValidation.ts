import { z } from 'zod'

const MAXIMUM_NAME_LENGTH = 255

export const profileSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'profile.validation.nameRequired')
    .max(MAXIMUM_NAME_LENGTH, 'profile.validation.nameTooLong'),
})

export type ProfileFormValues = z.infer<typeof profileSchema>
