import { AxiosError, type AxiosResponse } from 'axios'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useProfileSettings } from '@/features/auth/composables/useProfileSettings'
import { authApi } from '@/features/auth/services/api/auth.api'
import { useAuthStore } from '@/features/auth/stores/auth'
import { useCompanyStore } from '@/features/company/stores/company'
import { makeCompany, makeUser } from '@/test-utils/factories'

const replace = vi.fn()

vi.mock('vue-router', () => ({ useRouter: () => ({ replace }) }))
vi.mock('@/features/auth/services/api/auth.api', () => ({
  authApi: { updateProfile: vi.fn(), getCurrentUser: vi.fn(), deleteAccount: vi.fn() },
}))

function makeApiError(status: number, code: string) {
  const response = { status, data: { error: { code, message: 'x' } } } as AxiosResponse
  return new AxiosError('failed', undefined, undefined, undefined, response)
}

describe('useProfileSettings', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    replace.mockReset()
    vi.mocked(authApi.updateProfile).mockReset()
    vi.mocked(authApi.getCurrentUser).mockReset()
    vi.mocked(authApi.deleteAccount).mockReset()
    useAuthStore().setUser(makeUser({ name: 'Ana Silva' }))
    useCompanyStore().add(makeCompany())
  })

  it('saves the name and refreshes the current user', async () => {
    vi.mocked(authApi.updateProfile).mockResolvedValue(undefined)
    vi.mocked(authApi.getCurrentUser).mockResolvedValue(makeUser({ name: 'Ana Souza' }))

    const settings = useProfileSettings()
    const saved = await settings.saveName({ name: 'Ana Souza' })

    expect(saved).toBe(true)
    expect(authApi.updateProfile).toHaveBeenCalledWith({ name: 'Ana Souza' })
    expect(useAuthStore().user?.name).toBe('Ana Souza')
  })

  it('keeps the old name and reports the error when saving fails', async () => {
    vi.mocked(authApi.updateProfile).mockRejectedValue(makeApiError(400, 'VALIDATION_ERROR'))

    const settings = useProfileSettings()
    const saved = await settings.saveName({ name: 'Ana Souza' })

    expect(saved).toBe(false)
    expect(settings.saveError.value).toBe(
      'Os dados enviados são inválidos. Revise os campos e tente novamente.',
    )
    expect(useAuthStore().user?.name).toBe('Ana Silva')
  })

  it('deletes the account, clears local state and leaves for the login page', async () => {
    vi.mocked(authApi.deleteAccount).mockResolvedValue(undefined)

    const settings = useProfileSettings()
    const deleted = await settings.deleteAccount()

    expect(deleted).toBe(true)
    expect(useAuthStore().user).toBeNull()
    expect(useCompanyStore().companies).toEqual([])
    expect(replace).toHaveBeenCalledWith({ name: 'login' })
  })

  it('explains that owned companies block the deletion', async () => {
    vi.mocked(authApi.deleteAccount).mockRejectedValue(makeApiError(409, 'USER_OWNS_COMPANY'))

    const settings = useProfileSettings()
    const deleted = await settings.deleteAccount()

    expect(deleted).toBe(false)
    expect(settings.deleteError.value).toBe(
      'Transfira ou exclua as empresas das quais você é proprietário antes de excluir a conta.',
    )
    expect(useAuthStore().isAuthenticated).toBe(true)
    expect(replace).not.toHaveBeenCalled()
  })
})
