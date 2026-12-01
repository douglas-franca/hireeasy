<script setup lang="ts">
import { SparklesIcon } from '@lucide/vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import { Button } from '@/shared/ui/button'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{
  evaluatedCount: number
  hasEvaluationInProgress: boolean
  isEvaluatingAll: boolean
  isJobPublished: boolean
  pendingCount: number
  totalCount: number
}>()

const emit = defineEmits<{ evaluateAll: [] }>()

const { t } = useI18n()
const isRunning = computed(() => props.hasEvaluationInProgress || props.isEvaluatingAll)
const canStart = computed(() => props.isJobPublished && props.pendingCount > 0 && !isRunning.value)
const hasEvaluations = computed(() => props.evaluatedCount > 0)

const hintKey = computed(() => {
  if (!props.isJobPublished) return 'jobs.applications.ranking.draftHint'

  if (props.hasEvaluationInProgress) return 'jobs.applications.ranking.inProgressHint'

  if (props.pendingCount === 0 && props.totalCount > 0)
    return 'jobs.applications.ranking.allEvaluatedHint'

  return null
})

const buttonLabel = computed(() => {
  if (isRunning.value) return t('jobs.applications.ranking.evaluatingAll')

  if (props.isJobPublished && props.pendingCount > 0)
    return t('jobs.applications.ranking.evaluateAllCount', { count: props.pendingCount })

  return t('jobs.applications.ranking.evaluateAll')
})
</script>

<template>
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="flex flex-col gap-1">
      <p class="text-sm font-medium">
        {{
          $t('jobs.applications.ranking.summary', {
            evaluated: props.evaluatedCount,
            total: props.totalCount,
          })
        }}
      </p>

      <p v-if="hintKey" class="text-xs text-muted-foreground">{{ $t(hintKey) }}</p>

      <p v-if="hasEvaluations" class="text-xs text-muted-foreground">
        {{ $t('jobs.applications.ranking.orderHint') }}
      </p>
    </div>

    <Button
      class="shrink-0"
      data-testid="evaluate-all"
      :disabled="!canStart"
      @click="emit('evaluateAll')"
    >
      <Spinner v-if="isRunning" data-icon="inline-start" />
      <SparklesIcon v-else data-icon="inline-start" />
      {{ buttonLabel }}
    </Button>
  </div>
</template>
