import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import router from '@/app/router'
import { authApi } from '@/features/auth/services/api/auth.api'
import { useAuthStore } from '@/features/auth/stores/auth'
import { makeUser } from '@/test-utils/factories'

vi.mock('@/features/auth/services/api/auth.api', () => ({
  authApi: { getCurrentUser: vi.fn() },
}))

describe('router guards', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.mocked(authApi.getCurrentUser).mockReset()
  })

  it('opens the public job page without checking the session', async () => {
    await router.push('/vagas/job-1')

    expect(router.currentRoute.value.name).toBe('public-job')
    expect(router.currentRoute.value.params.jobId).toBe('job-1')
    expect(authApi.getCurrentUser).not.toHaveBeenCalled()
  })

  it('sends anonymous visitors of the jobs area to the login page', async () => {
    vi.mocked(authApi.getCurrentUser).mockRejectedValue(new Error('unauthenticated'))

    await router.push('/jobs/new')

    expect(router.currentRoute.value.name).toBe('login')
  })

  it('lets verified users into the jobs area and keeps the job detail under Jobs in the menu', async () => {
    vi.mocked(authApi.getCurrentUser).mockResolvedValue(makeUser())

    await router.push('/jobs/job-9')

    expect(router.currentRoute.value.name).toBe('job-detail')
    expect(router.currentRoute.value.meta.navigationRouteName).toBe('jobs')
  })

  it('redirects the root to the jobs list', async () => {
    useAuthStore().setUser(makeUser())

    await router.push('/')

    expect(router.currentRoute.value.name).toBe('jobs')
  })

  it('opens the profile page for authenticated users', async () => {
    useAuthStore().setUser(makeUser())

    await router.push('/settings/profile')

    expect(router.currentRoute.value.name).toBe('profile')
  })
})
