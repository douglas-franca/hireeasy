<script setup lang="ts">
import { useI18n } from 'vue-i18n'

import LevelMeter from '@/features/jobs/components/LevelMeter.vue'
import { MAXIMUM_RATING_LEVEL, ratingLabelKey } from '@/features/jobs/model/applicationRanking'
import { formatEvidenceDuration } from '@/features/jobs/model/evidenceDuration'
import { classificationLabelKey } from '@/features/jobs/model/jobPresentation'
import { type CriterionScore } from '@/features/jobs/services/api/jobs.types'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Badge } from '@/shared/ui/badge'
import { Skeleton } from '@/shared/ui/skeleton'

const props = defineProps<{
  criteria: CriterionScore[]
  errorMessage: string | null
  isLoading: boolean
}>()

const { t } = useI18n()

function levelLabel(criterion: CriterionScore) {
  return t('jobs.evaluation.detail.scoreLabel', { level: t(ratingLabelKey(criterion.rating)) })
}

function evidenceDuration(criterion: CriterionScore) {
  const duration = formatEvidenceDuration(criterion.evidence_months, (key, named, plural) =>
    t(key, named, plural),
  )

  if (!duration) return ''

  return t('jobs.evaluation.detail.evidenceMonths', { duration })
}
</script>

<template>
  <div class="flex flex-col gap-3">
    <Alert v-if="props.errorMessage" variant="destructive">
      <AlertDescription>{{ props.errorMessage }}</AlertDescription>
    </Alert>

    <div v-else-if="props.isLoading" class="flex flex-col gap-3">
      <Skeleton class="h-20 w-full" />
      <Skeleton class="h-20 w-full" />
    </div>

    <p v-else-if="props.criteria.length === 0" class="text-sm text-muted-foreground">
      {{ $t('jobs.evaluation.detail.criteriaEmpty') }}
    </p>

    <ul v-else class="flex flex-col gap-3">
      <li
        v-for="criterion in props.criteria"
        :key="criterion.criterion_id"
        class="flex flex-col gap-2 rounded-lg border p-3"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex min-w-0 flex-wrap items-center gap-2">
            <h4 class="text-sm font-medium">{{ criterion.name }}</h4>

            <Badge :variant="criterion.classification === 'mandatory' ? 'default' : 'outline'">
              {{ $t(classificationLabelKey(criterion.classification)) }}
            </Badge>

            <span class="text-xs text-muted-foreground">
              {{ $t('jobs.importance.value', { value: criterion.importance }) }}
            </span>
          </div>

          <div class="flex shrink-0 flex-col items-end gap-1 pt-0.5">
            <LevelMeter
              :level="criterion.score"
              :max="MAXIMUM_RATING_LEVEL"
              :label="levelLabel(criterion)"
            />

            <span class="text-xs font-medium">{{ $t(ratingLabelKey(criterion.rating)) }}</span>
          </div>
        </div>

        <div v-if="criterion.inferred" class="flex">
          <Badge
            variant="outline"
            data-testid="inferred-badge"
            :title="$t('jobs.evaluation.detail.inferredHint')"
          >
            {{ $t('jobs.evaluation.detail.inferred') }}
          </Badge>
        </div>

        <div v-if="criterion.evidence" class="flex flex-col gap-0.5" data-testid="evidence">
          <p class="text-xs font-medium text-muted-foreground">
            {{ $t('jobs.evaluation.detail.evidence') }}
          </p>

          <p class="text-sm">{{ criterion.evidence }}</p>
        </div>

        <p
          v-if="evidenceDuration(criterion)"
          class="text-xs text-muted-foreground"
          data-testid="evidence-months"
        >
          {{ evidenceDuration(criterion) }}
        </p>

        <p class="text-sm text-muted-foreground">{{ criterion.reasoning }}</p>
      </li>
    </ul>
  </div>
</template>
