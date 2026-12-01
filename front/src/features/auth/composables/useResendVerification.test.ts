import { AxiosError, type AxiosResponse } from 'axios'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { useResendVerification } from '@/features/auth/composables/useResendVerification'
import { authApi } from '@/features/auth/services/api/auth.api'

vi.mock('@/features/auth/services/api/auth.api', () => ({
  authApi: { resendVerification: vi.fn() },
}))

describe('useResendVerification', () => {
  beforeEach(() => {
    vi.mocked(authApi.resendVerification).mockReset()
  })

  it('marks the email as sent', async () => {
    vi.mocked(authApi.resendVerification).mockResolvedValue(undefined)

    const resend = useResendVerification()
    const sent = await resend.resend()

    expect(sent).toBe(true)
    expect(resend.wasSent.value).toBe(true)
    expect(resend.errorMessage.value).toBeNull()
  })

  it('reports a failure to send', async () => {
    const response = {
      status: 500,
      data: { error: { code: 'INTERNAL_ERROR', message: 'x' } },
    } as AxiosResponse
    vi.mocked(authApi.resendVerification).mockRejectedValue(
      new AxiosError('failed', undefined, undefined, undefined, response),
    )

    const resend = useResendVerification()
    const sent = await resend.resend()

    expect(sent).toBe(false)
    expect(resend.wasSent.value).toBe(false)
    expect(resend.errorMessage.value).toBe('Ocorreu um erro inesperado. Tente novamente em instantes.')
    expect(resend.isSending.value).toBe(false)
  })
})
