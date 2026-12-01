import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useLogout } from '@/features/auth/composables/useLogout'
import { authApi } from '@/features/auth/services/api/auth.api'
import { useAuthStore } from '@/features/auth/stores/auth'
import { useCompanyStore } from '@/features/company/stores/company'
import { makeCompany, makeUser } from '@/test-utils/factories'

const replace = vi.fn()

vi.mock('vue-router', () => ({ useRouter: () => ({ replace }) }))
vi.mock('@/features/auth/services/api/auth.api', () => ({
  authApi: { logout: vi.fn() },
}))

describe('useLogout', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    replace.mockReset()
    vi.mocked(authApi.logout).mockReset()
    useAuthStore().setUser(makeUser())
    useCompanyStore().add(makeCompany())
  })

  it('clears the session state and goes to the login page', async () => {
    vi.mocked(authApi.logout).mockResolvedValue(undefined)

    const logout = useLogout()
    const signedOut = await logout.signOut()

    expect(signedOut).toBe(true)
    expect(useAuthStore().user).toBeNull()
    expect(useCompanyStore().companies).toEqual([])
    expect(replace).toHaveBeenCalledWith({ name: 'login' })
  })

  it('keeps the user signed in when the server cannot be reached', async () => {
    vi.mocked(authApi.logout).mockRejectedValue(new Error('network'))

    const logout = useLogout()
    const signedOut = await logout.signOut()

    expect(signedOut).toBe(false)
    expect(useAuthStore().isAuthenticated).toBe(true)
    expect(replace).not.toHaveBeenCalled()
    expect(logout.isSigningOut.value).toBe(false)
  })
})
