import { describe, expect, it } from 'vitest'
import { z } from 'zod'

import { collectFieldErrors } from '@/shared/lib/formErrors'

describe('collectFieldErrors', () => {
  const schema = z.object({
    name: z.string().min(1, 'name.required').max(3, 'name.tooLong'),
    email: z.email('email.invalid'),
  })

  it('returns the first message of each invalid field', () => {
    const result = schema.safeParse({ name: '', email: 'nope' })

    expect(result.success).toBe(false)
    if (result.success) return

    expect(collectFieldErrors(result.error)).toEqual({
      name: 'name.required',
      email: 'email.invalid',
    })
  })

  it('leaves valid fields out', () => {
    const result = schema.safeParse({ name: 'ab', email: 'nope' })

    expect(result.success).toBe(false)
    if (result.success) return

    expect(collectFieldErrors(result.error)).toEqual({ email: 'email.invalid' })
  })
})
