import { z } from 'zod'

const MAXIMUM_NAME_LENGTH = 255
const MAXIMUM_PHONE_LENGTH = 30
const BYTES_PER_KILOBYTE = 1024
const BYTES_PER_MEGABYTE = BYTES_PER_KILOBYTE * BYTES_PER_KILOBYTE
const MAXIMUM_RESUME_MEGABYTES = 5
const MAXIMUM_RESUME_BYTES = MAXIMUM_RESUME_MEGABYTES * BYTES_PER_MEGABYTE

function isPdfFile(file: File) {
  return file.type === 'application/pdf' || file.name.toLowerCase().endsWith('.pdf')
}

export const applicationSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'publicJobs.validation.nameRequired')
    .max(MAXIMUM_NAME_LENGTH, 'publicJobs.validation.nameTooLong'),
  email: z.string().trim().pipe(z.email('publicJobs.validation.emailInvalid')),
  phone: z.string().trim().max(MAXIMUM_PHONE_LENGTH, 'publicJobs.validation.phoneTooLong'),
  resume: z.custom<File>().superRefine((file, context) => {
    if (!(file instanceof File)) {
      context.addIssue({ code: 'custom', message: 'publicJobs.validation.resumeRequired' })
      return
    }

    if (!isPdfFile(file)) {
      context.addIssue({ code: 'custom', message: 'publicJobs.validation.resumeNotPdf' })
      return
    }

    if (file.size > MAXIMUM_RESUME_BYTES)
      context.addIssue({ code: 'custom', message: 'publicJobs.validation.resumeTooLarge' })
  }),
})

export type ApplicationFormValues = z.output<typeof applicationSchema>
