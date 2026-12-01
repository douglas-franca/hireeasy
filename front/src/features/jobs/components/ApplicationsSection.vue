<script setup lang="ts">
import { computed } from 'vue'

import ApplicationsTable from '@/features/jobs/components/ApplicationsTable.vue'
import ApplicationsToolbar from '@/features/jobs/components/ApplicationsToolbar.vue'
import { countEvaluated, countPendingEvaluation } from '@/features/jobs/model/applicationRanking'
import { type Application, type JobStatus } from '@/features/jobs/services/api/jobs.types'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Skeleton } from '@/shared/ui/skeleton'

const props = defineProps<{
  applications: Application[]
  downloadError: string | null
  downloadingId: string | null
  errorMessage: string | null
  evaluatingId: string | null
  evaluationError: string | null
  hasEvaluationInProgress: boolean
  isEvaluatingAll: boolean
  isLoading: boolean
  jobStatus: JobStatus
}>()

const emit = defineEmits<{
  downloadResume: [application: Application]
  evaluateAll: []
  evaluateOne: [application: Application]
  viewAnalysis: [application: Application]
}>()

const SKELETON_ROW_COUNT = 3

const isPublished = computed(() => props.jobStatus === 'published')
const hasApplications = computed(() => props.applications.length > 0)
const evaluatedCount = computed(() => countEvaluated(props.applications))
const pendingCount = computed(() => countPendingEvaluation(props.applications))

const emptyMessageKey = computed(() => {
  if (props.jobStatus === 'draft') return 'jobs.applications.emptyDraft'

  return 'jobs.applications.empty'
})
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex flex-col gap-1">
      <h2 class="text-base font-semibold">{{ $t('jobs.applications.title') }}</h2>
      <p class="text-sm text-muted-foreground">{{ $t('jobs.applications.subtitle') }}</p>
    </div>

    <Alert v-if="props.errorMessage" variant="destructive">
      <AlertDescription>{{ props.errorMessage }}</AlertDescription>
    </Alert>

    <Alert v-if="props.downloadError" variant="destructive">
      <AlertDescription>{{ props.downloadError }}</AlertDescription>
    </Alert>

    <Alert v-if="props.evaluationError" variant="destructive">
      <AlertDescription>{{ props.evaluationError }}</AlertDescription>
    </Alert>

    <div v-if="props.isLoading" class="flex flex-col gap-3">
      <Skeleton v-for="row in SKELETON_ROW_COUNT" :key="row" class="h-12 w-full" />
    </div>

    <template v-else-if="hasApplications">
      <ApplicationsToolbar
        :total-count="props.applications.length"
        :evaluated-count="evaluatedCount"
        :pending-count="pendingCount"
        :is-job-published="isPublished"
        :is-evaluating-all="props.isEvaluatingAll"
        :has-evaluation-in-progress="props.hasEvaluationInProgress"
        @evaluate-all="emit('evaluateAll')"
      />

      <ApplicationsTable
        :applications="props.applications"
        :can-evaluate="isPublished"
        :downloading-id="props.downloadingId"
        :evaluating-id="props.evaluatingId"
        @view-analysis="emit('viewAnalysis', $event)"
        @evaluate="emit('evaluateOne', $event)"
        @download-resume="emit('downloadResume', $event)"
      />
    </template>

    <p
      v-else-if="!props.errorMessage"
      class="rounded-xl border border-dashed bg-card px-4 py-8 text-center text-sm text-muted-foreground"
    >
      {{ $t(emptyMessageKey) }}
    </p>
  </section>
</template>
