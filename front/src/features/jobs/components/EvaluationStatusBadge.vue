<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

import {
  evaluationErrorLabelKey,
  evaluationStatusLabelKey,
} from '@/features/jobs/model/applicationRanking'
import { type EvaluationStatus } from '@/features/jobs/services/api/jobs.types'
import { Badge } from '@/shared/ui/badge'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{ errorCode: string | null; status: EvaluationStatus }>()

const { t } = useI18n()
const variant = computed(() => {
  if (props.status === 'failed') return 'destructive'

  if (props.status === 'pending') return 'outline'

  return 'secondary'
})
const failureReason = computed(() => {
  if (props.status !== 'failed') return

  return t(evaluationErrorLabelKey(props.errorCode))
})
</script>

<template>
  <Badge :variant="variant" :title="failureReason">
    <Spinner v-if="props.status === 'evaluating'" class="size-3" />
    {{ $t(evaluationStatusLabelKey(props.status)) }}
  </Badge>
</template>
