import { beforeEach, describe, expect, it, vi } from 'vitest'

import { authApi } from '@/features/auth/services/api/auth.api'
import { type UpdateProfilePayload } from '@/features/auth/services/api/auth.types'
import { http } from '@/shared/lib/http'

vi.mock('@/shared/lib/http', () => ({
  http: { get: vi.fn(), post: vi.fn(), patch: vi.fn(), delete: vi.fn() },
}))

describe('authApi account actions', () => {
  beforeEach(() => {
    vi.mocked(http.post).mockReset()
    vi.mocked(http.patch).mockReset()
    vi.mocked(http.delete).mockReset()
  })

  it('ends the current session', async () => {
    await authApi.logout()

    expect(http.delete).toHaveBeenCalledWith('/sessions/current')
  })

  it('updates the profile name', async () => {
    const payload: UpdateProfilePayload = { name: 'Ana Souza' }

    await authApi.updateProfile(payload)

    expect(http.patch).toHaveBeenCalledWith('/users/me', payload)
  })

  it('requests a new verification email', async () => {
    await authApi.resendVerification()

    expect(http.post).toHaveBeenCalledWith('/users/me/verification')
  })

  it('deletes the account', async () => {
    await authApi.deleteAccount()

    expect(http.delete).toHaveBeenCalledWith('/users/me')
  })
})
