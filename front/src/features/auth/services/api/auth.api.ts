import {
  type ConfirmEmailVerificationPayload,
  type CurrentUser,
  type LoginPayload,
  type RegisterUserPayload,
  type RegisterUserResponse,
  type UpdateProfilePayload,
} from '@/features/auth/services/api/auth.types'
import { http } from '@/shared/lib/http'

export const authApi = {
  async register(payload: RegisterUserPayload) {
    const response = await http.post<RegisterUserResponse>('/users', payload)
    return response.data
  },

  async login(payload: LoginPayload) {
    await http.post<void>('/sessions', payload)
  },

  async getCurrentUser() {
    const response = await http.get<CurrentUser>('/users/me')
    return response.data
  },

  async confirmEmailVerification(payload: ConfirmEmailVerificationPayload) {
    await http.post<void>('/users/verification/confirm', payload)
  },

  async logout() {
    await http.delete<void>('/sessions/current')
  },

  async updateProfile(payload: UpdateProfilePayload) {
    await http.patch<void>('/users/me', payload)
  },

  async resendVerification() {
    await http.post<void>('/users/me/verification')
  },

  async deleteAccount() {
    await http.delete<void>('/users/me')
  },
}
