import { describe, expect, it } from 'vitest'

import {
  MAXIMUM_BRIEFING_LENGTH,
  MINIMUM_BRIEFING_LENGTH,
  briefingSchema,
} from '@/features/jobs/model/briefingValidation'

describe('briefingSchema', () => {
  it('accepts a briefing with at least 20 characters and trims it', () => {
    const result = briefingSchema.parse({ briefing: `  ${'a'.repeat(MINIMUM_BRIEFING_LENGTH)}  ` })

    expect(result.briefing).toBe('a'.repeat(MINIMUM_BRIEFING_LENGTH))
  })

  it('rejects a briefing that is too short after trimming', () => {
    const result = briefingSchema.safeParse({
      briefing: `${'a'.repeat(MINIMUM_BRIEFING_LENGTH - 1)}   `,
    })

    expect(result.error?.issues[0]?.message).toBe('jobs.suggest.validation.briefingTooShort')
  })

  it('rejects a briefing longer than 4000 characters but accepts exactly 4000', () => {
    expect(briefingSchema.safeParse({ briefing: 'a'.repeat(MAXIMUM_BRIEFING_LENGTH) }).success).toBe(
      true,
    )
    expect(
      briefingSchema.safeParse({ briefing: 'a'.repeat(MAXIMUM_BRIEFING_LENGTH + 1) }).error?.issues[0]
        ?.message,
    ).toBe('jobs.suggest.validation.briefingTooLong')
  })
})
