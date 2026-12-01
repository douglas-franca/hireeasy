<script setup lang="ts">
import { SearchXIcon } from '@lucide/vue'
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import { seniorityLabelKey } from '@/features/jobs/model/jobPresentation'
import ApplicationForm from '@/features/public-jobs/components/ApplicationForm.vue'
import ApplicationSuccess from '@/features/public-jobs/components/ApplicationSuccess.vue'
import PublicJobDetails from '@/features/public-jobs/components/PublicJobDetails.vue'
import { usePublicJobApplication } from '@/features/public-jobs/composables/usePublicJobApplication'
import EmptyState from '@/shared/components/EmptyState.vue'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Badge } from '@/shared/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Skeleton } from '@/shared/ui/skeleton'

const route = useRoute()
const jobId = computed(() => String(route.params.jobId))
const application = usePublicJobApplication(jobId)
const { job, isLoading, isNotFound, loadError, isSubmitting, isSubmitted, submitError } = application
</script>

<template>
  <div v-if="isLoading" class="flex flex-col gap-4">
    <Skeleton class="h-9 w-80" />
    <Skeleton class="h-72 w-full" />
  </div>

  <EmptyState
    v-else-if="isNotFound"
    :title="$t('publicJobs.notFound.title')"
    :description="$t('publicJobs.notFound.description')"
  >
    <template #icon>
      <SearchXIcon class="size-5" />
    </template>
  </EmptyState>

  <Alert v-else-if="loadError" variant="destructive">
    <AlertDescription>{{ loadError }}</AlertDescription>
  </Alert>

  <div v-else-if="job" class="grid items-start gap-8 lg:grid-cols-[minmax(0,1fr)_24rem]">
    <article class="flex flex-col gap-8">
      <header class="flex flex-col gap-3">
        <Badge v-if="job.seniority" variant="secondary" class="self-start">
          {{ $t(seniorityLabelKey(job.seniority)) }}
        </Badge>

        <h1 class="text-3xl font-semibold tracking-tight">{{ job.name }}</h1>
      </header>

      <PublicJobDetails :job="job" />
    </article>

    <aside class="lg:sticky lg:top-8">
      <Card>
        <CardContent v-if="isSubmitted">
          <ApplicationSuccess />
        </CardContent>

        <template v-else>
          <CardHeader>
            <CardTitle>{{ $t('publicJobs.form.title') }}</CardTitle>
            <CardDescription>{{ $t('publicJobs.form.description') }}</CardDescription>
          </CardHeader>

          <CardContent>
            <ApplicationForm
              :error-message="submitError"
              :is-submitting="isSubmitting"
              @submit="application.submit"
            />
          </CardContent>
        </template>
      </Card>
    </aside>
  </div>
</template>
