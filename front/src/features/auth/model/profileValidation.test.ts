import { describe, expect, it } from 'vitest'

import { profileSchema } from '@/features/auth/model/profileValidation'

describe('profileSchema', () => {
  it('trims and accepts a valid name', () => {
    expect(profileSchema.parse({ name: '  Ana Souza ' })).toEqual({ name: 'Ana Souza' })
  })

  it('requires a name', () => {
    expect(profileSchema.safeParse({ name: '   ' }).error?.issues[0]?.message).toBe(
      'profile.validation.nameRequired',
    )
  })

  it('limits the name to 255 characters', () => {
    expect(profileSchema.safeParse({ name: 'a'.repeat(256) }).error?.issues[0]?.message).toBe(
      'profile.validation.nameTooLong',
    )
  })
})
