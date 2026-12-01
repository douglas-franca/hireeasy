import { describe, expect, it } from 'vitest'

import { formatDate } from '@/shared/lib/formatDate'

describe('formatDate', () => {
  it('formats an ISO timestamp as a Brazilian date', () => {
    expect(formatDate('2026-11-01T12:00:00Z')).toBe('01/11/2026')
  })

  it('returns an empty string for missing values', () => {
    expect(formatDate(null)).toBe('')
  })
})
