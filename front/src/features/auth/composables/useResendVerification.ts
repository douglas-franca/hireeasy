import { shallowRef } from 'vue'

import { authApi } from '@/features/auth/services/api/auth.api'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useResendVerification() {
  const isSending = shallowRef(false)
  const wasSent = shallowRef(false)
  const errorMessage = shallowRef<string | null>(null)

  async function resend() {
    if (isSending.value) return false

    errorMessage.value = null
    wasSent.value = false
    isSending.value = true

    try {
      await authApi.resendVerification()
      wasSent.value = true
      return true
    } catch (error) {
      errorMessage.value = getApiErrorMessage(error)
      return false
    } finally {
      isSending.value = false
    }
  }

  return { isSending, wasSent, errorMessage, resend }
}
