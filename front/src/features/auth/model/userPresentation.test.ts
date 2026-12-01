import { describe, expect, it } from 'vitest'

import { initialsFromName } from '@/features/auth/model/userPresentation'

describe('initialsFromName', () => {
  it('uses the first letters of the first and last names', () => {
    expect(initialsFromName('Ana Silva')).toBe('AS')
    expect(initialsFromName('maria clara de souza')).toBe('MS')
  })

  it('uses a single letter for single names', () => {
    expect(initialsFromName('Ana')).toBe('A')
  })

  it('ignores extra whitespace and falls back for empty names', () => {
    expect(initialsFromName('  Ana   Silva  ')).toBe('AS')
    expect(initialsFromName('   ')).toBe('?')
  })
})
