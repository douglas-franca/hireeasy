import { shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'

import i18n from '@/app/i18n'
import { type ProfileFormValues } from '@/features/auth/model/profileValidation'
import { authApi } from '@/features/auth/services/api/auth.api'
import { type UpdateProfilePayload } from '@/features/auth/services/api/auth.types'
import { useAuthStore } from '@/features/auth/stores/auth'
import { useCompanyStore } from '@/features/company/stores/company'
import { getApiErrorMessage } from '@/shared/lib/apiErrorMessage'

export function useProfileSettings() {
  const router = useRouter()
  const authStore = useAuthStore()
  const companyStore = useCompanyStore()
  const isSaving = shallowRef(false)
  const saveError = shallowRef<string | null>(null)
  const isDeleting = shallowRef(false)
  const deleteError = shallowRef<string | null>(null)

  async function saveName(values: ProfileFormValues) {
    if (isSaving.value) return false

    saveError.value = null
    isSaving.value = true

    try {
      const payload: UpdateProfilePayload = { name: values.name }
      await authApi.updateProfile(payload)
      await authStore.refresh()
      toast.success(i18n.global.t('profile.account.saved'))
      return true
    } catch (error) {
      saveError.value = getApiErrorMessage(error)
      return false
    } finally {
      isSaving.value = false
    }
  }

  async function deleteAccount() {
    if (isDeleting.value) return false

    deleteError.value = null
    isDeleting.value = true

    try {
      await authApi.deleteAccount()
    } catch (error) {
      deleteError.value = getApiErrorMessage(error)
      isDeleting.value = false
      return false
    }

    authStore.clearUser()
    companyStore.reset()
    isDeleting.value = false
    await router.replace({ name: 'login' })
    return true
  }

  return { isSaving, saveError, isDeleting, deleteError, saveName, deleteAccount }
}
