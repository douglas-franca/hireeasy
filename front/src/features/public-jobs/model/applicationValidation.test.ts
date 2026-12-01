import { describe, expect, it } from 'vitest'

import { applicationSchema } from '@/features/public-jobs/model/applicationValidation'

const MEGABYTE = 1024 * 1024

function makePdf(name = 'cv.pdf', size = 10) {
  return new File([new Uint8Array(size)], name, { type: 'application/pdf' })
}

function firstMessage(values: unknown) {
  return applicationSchema.safeParse(values).error?.issues[0]?.message
}

describe('applicationSchema', () => {
  const validValues = {
    name: 'Bruno Costa',
    email: 'bruno@example.com',
    phone: '11999999999',
    resume: makePdf(),
  }

  it('accepts a complete application', () => {
    expect(applicationSchema.safeParse(validValues).success).toBe(true)
  })

  it('requires a name and a valid email', () => {
    expect(firstMessage({ ...validValues, name: ' ' })).toBe('publicJobs.validation.nameRequired')
    expect(firstMessage({ ...validValues, email: 'bruno' })).toBe('publicJobs.validation.emailInvalid')
  })

  it('trims the email before validating it', () => {
    const result = applicationSchema.parse({ ...validValues, email: '  bruno@example.com ' })

    expect(result.email).toBe('bruno@example.com')
  })

  it('allows an empty phone but limits it to 30 characters', () => {
    expect(applicationSchema.safeParse({ ...validValues, phone: '' }).success).toBe(true)
    expect(firstMessage({ ...validValues, phone: '1'.repeat(31) })).toBe(
      'publicJobs.validation.phoneTooLong',
    )
  })

  it('requires a resume', () => {
    expect(firstMessage({ ...validValues, resume: null })).toBe('publicJobs.validation.resumeRequired')
  })

  it('only accepts PDF files', () => {
    const notPdf = new File(['hello'], 'cv.txt', { type: 'text/plain' })

    expect(firstMessage({ ...validValues, resume: notPdf })).toBe('publicJobs.validation.resumeNotPdf')
  })

  it('accepts a pdf extension even when the browser gives no mime type', () => {
    const resume = new File(['%PDF-'], 'cv.PDF', { type: '' })

    expect(applicationSchema.safeParse({ ...validValues, resume }).success).toBe(true)
  })

  it('rejects resumes larger than 5 MB and accepts exactly 5 MB', () => {
    expect(firstMessage({ ...validValues, resume: makePdf('big.pdf', 5 * MEGABYTE + 1) })).toBe(
      'publicJobs.validation.resumeTooLarge',
    )
    expect(
      applicationSchema.safeParse({ ...validValues, resume: makePdf('ok.pdf', 5 * MEGABYTE) }).success,
    ).toBe(true)
  })
})
