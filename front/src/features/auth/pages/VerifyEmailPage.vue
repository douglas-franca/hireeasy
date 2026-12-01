<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useEmailVerification } from '@/features/auth/composables/useEmailVerification'
import { useResendVerification } from '@/features/auth/composables/useResendVerification'
import { useAuthStore } from '@/features/auth/stores/auth'
import { Alert, AlertDescription, AlertTitle } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Spinner } from '@/shared/ui/spinner'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const verification = useEmailVerification()
const resendVerification = useResendVerification()
const { errorMessage, isConfirming } = verification
const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : null))
const canResend = computed(() => authStore.isAuthenticated && !authStore.isEmailVerified)

onMounted(async () => {
  if (!token.value) return

  const isConfirmed = await verification.confirm(token.value)

  if (isConfirmed) await router.replace({ name: 'login', query: { verified: 'true' } })
})
</script>

<template>
  <main class="flex min-h-svh items-center justify-center bg-muted/40 p-4">
    <Card class="w-full max-w-md">
      <CardHeader>
        <CardTitle>{{ $t('verifyEmail.title') }}</CardTitle>
        <CardDescription>{{ $t('verifyEmail.description') }}</CardDescription>
      </CardHeader>

      <CardContent class="flex flex-col gap-6">
        <div v-if="token && isConfirming" class="flex items-center gap-3 text-sm text-muted-foreground">
          <Spinner />
          {{ $t('verifyEmail.confirming') }}
        </div>

        <Alert v-else-if="errorMessage" variant="destructive">
          <AlertTitle>{{ $t('verifyEmail.failedTitle') }}</AlertTitle>
          <AlertDescription>{{ errorMessage }}</AlertDescription>
        </Alert>

        <p v-else>{{ $t('verifyEmail.instructions') }}</p>

        <Alert v-if="resendVerification.wasSent.value">
          <AlertDescription>{{ $t('verifyEmail.resent') }}</AlertDescription>
        </Alert>

        <Alert v-if="resendVerification.errorMessage.value" variant="destructive">
          <AlertDescription>{{ resendVerification.errorMessage.value }}</AlertDescription>
        </Alert>

        <div class="flex flex-col gap-2">
          <Button
            v-if="canResend"
            :disabled="resendVerification.isSending.value"
            @click="resendVerification.resend"
          >
            <Spinner v-if="resendVerification.isSending.value" data-icon="inline-start" />
            {{ $t('verifyEmail.resend') }}
          </Button>

          <Button as-child :variant="canResend ? 'outline' : 'default'">
            <RouterLink :to="{ name: 'login' }">{{ $t('verifyEmail.goToLogin') }}</RouterLink>
          </Button>
        </div>
      </CardContent>
    </Card>
  </main>
</template>
