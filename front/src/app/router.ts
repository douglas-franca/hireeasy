import { createRouter, createWebHistory } from 'vue-router'

import AppLayout from '@/app/layouts/App/AppLayout.vue'
import PublicLayout from '@/app/layouts/Public/PublicLayout.vue'
import LoginPage from '@/features/auth/pages/LoginPage.vue'
import ProfilePage from '@/features/auth/pages/ProfilePage.vue'
import RegisterPage from '@/features/auth/pages/RegisterPage.vue'
import VerifyEmailPage from '@/features/auth/pages/VerifyEmailPage.vue'
import { useAuthStore } from '@/features/auth/stores/auth'
import JobCreatePage from '@/features/jobs/pages/JobCreatePage.vue'
import JobDetailPage from '@/features/jobs/pages/JobDetailPage.vue'
import JobListPage from '@/features/jobs/pages/JobListPage.vue'
import NotFoundPage from '@/features/not-found/pages/NotFoundPage.vue'
import PublicJobPage from '@/features/public-jobs/pages/PublicJobPage.vue'

declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean
    guestOnly?: boolean
    isPublic?: boolean
    navigationRouteName?: string
  }
}

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: AppLayout,
      meta: { requiresAuth: true },
      children: [
        { path: '', name: 'home', redirect: { name: 'jobs' } },
        { path: 'jobs', name: 'jobs', component: JobListPage },
        {
          path: 'jobs/new',
          name: 'job-create',
          component: JobCreatePage,
          meta: { navigationRouteName: 'jobs' },
        },
        {
          path: 'jobs/:jobId',
          name: 'job-detail',
          component: JobDetailPage,
          meta: { navigationRouteName: 'jobs' },
        },
        { path: 'settings/profile', name: 'profile', component: ProfilePage },
      ],
    },
    {
      path: '/vagas',
      component: PublicLayout,
      meta: { isPublic: true },
      children: [{ path: ':jobId', name: 'public-job', component: PublicJobPage }],
    },
    { path: '/login', name: 'login', component: LoginPage, meta: { guestOnly: true } },
    { path: '/register', name: 'register', component: RegisterPage, meta: { guestOnly: true } },
    { path: '/verify-email', name: 'verify-email', component: VerifyEmailPage },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: NotFoundPage },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.isPublic) return true

  const authStore = useAuthStore()
  await authStore.initialize()

  if (to.meta.requiresAuth && !authStore.isAuthenticated) return { name: 'login' }

  if (to.meta.requiresAuth && !authStore.isEmailVerified) return { name: 'verify-email' }

  if (to.meta.guestOnly && authStore.isAuthenticated) {
    if (!authStore.isEmailVerified) return { name: 'verify-email' }

    return { name: 'home' }
  }

  return true
})

export default router
