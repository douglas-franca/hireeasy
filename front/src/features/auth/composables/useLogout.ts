import { shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { authApi } from '@/features/auth/services/api/auth.api'
import { useAuthStore } from '@/features/auth/stores/auth'
import { useCompanyStore } from '@/features/company/stores/company'

export function useLogout() {
  const router = useRouter()
  const authStore = useAuthStore()
  const companyStore = useCompanyStore()
  const isSigningOut = shallowRef(false)

  async function signOut() {
    if (isSigningOut.value) return false

    isSigningOut.value = true

    try {
      await authApi.logout()
    } catch {
      toast.error(i18n.global.t('app.user.signOutFailed'))
      isSigningOut.value = false
      return false
    }

    authStore.clearUser()
    companyStore.reset()
    isSigningOut.value = false
    await router.replace({ name: 'login' })
    return true
  }

  return { isSigningOut, signOut }
}
