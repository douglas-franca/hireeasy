<script setup lang="ts">
import { DownloadIcon, SparklesIcon } from '@lucide/vue'
import { computed } from 'vue'

import CriterionScoreList from '@/features/jobs/components/CriterionScoreList.vue'
import EvaluationStatusBadge from '@/features/jobs/components/EvaluationStatusBadge.vue'
import MandatoryBadge from '@/features/jobs/components/MandatoryBadge.vue'
import {
  canEvaluateApplication,
  evaluateActionLabelKey,
  evaluationErrorLabelKey,
  formatScore,
} from '@/features/jobs/model/applicationRanking'
import { type Application, type CriterionScore } from '@/features/jobs/services/api/jobs.types'
import { formatDate } from '@/shared/lib/formatDate'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Separator } from '@/shared/ui/separator'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from '@/shared/ui/sheet'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{
  application: Application | null
  canEvaluate: boolean
  criteria: CriterionScore[]
  downloadingId: string | null
  errorMessage: string | null
  evaluatingId: string | null
  isLoading: boolean
  isOpen: boolean
}>()

const emit = defineEmits<{
  close: []
  downloadResume: [application: Application]
  evaluate: [application: Application]
}>()

const evaluation = computed(() => props.application?.evaluation ?? null)
const score = computed(() => evaluation.value?.overall_score ?? null)
const hasOutdatedScore = computed(() => score.value !== null && evaluation.value?.status !== 'evaluated')
const hasFailed = computed(() => evaluation.value?.status === 'failed')
const isEvaluateDisabled = computed(() => {
  if (!props.application) return true

  return !props.canEvaluate || props.evaluatingId !== null || !canEvaluateApplication(props.application)
})

function updateOpen(isOpen: boolean) {
  if (!isOpen) emit('close')
}
</script>

<template>
  <Sheet :open="props.isOpen" @update:open="updateOpen">
    <SheetContent class="flex w-full flex-col gap-0 sm:max-w-xl">
      <template v-if="props.application && evaluation">
        <SheetHeader>
          <SheetTitle>{{ props.application.name }}</SheetTitle>

          <SheetDescription>
            {{ props.application.email
            }}<template v-if="props.application.phone"> · {{ props.application.phone }}</template>
            ·
            {{
              $t('jobs.evaluation.detail.appliedAt', { date: formatDate(props.application.created_at) })
            }}
          </SheetDescription>
        </SheetHeader>

        <div class="flex flex-1 flex-col gap-6 overflow-y-auto px-4 pb-4">
          <div class="flex items-end justify-between gap-4 rounded-xl border bg-card p-4">
            <div class="flex flex-col gap-1">
              <p class="text-xs text-muted-foreground">
                {{ $t('jobs.evaluation.detail.overallScore') }}
              </p>

              <p v-if="score !== null" class="text-4xl font-semibold tabular-nums">
                {{ formatScore(score) }}
                <span class="text-sm font-normal text-muted-foreground">{{
                  $t('jobs.evaluation.detail.outOf')
                }}</span>
              </p>

              <p v-else class="text-sm text-muted-foreground">
                {{ $t('jobs.evaluation.detail.notEvaluated') }}
              </p>

              <p v-if="hasOutdatedScore" class="text-xs text-muted-foreground">
                {{ $t('jobs.evaluation.detail.previousScore') }}
              </p>
            </div>

            <div class="flex flex-col items-end gap-2">
              <MandatoryBadge :meets-mandatory="evaluation.meets_mandatory" />
              <EvaluationStatusBadge :status="evaluation.status" :error-code="evaluation.error_code" />
            </div>
          </div>

          <Alert v-if="hasFailed" variant="destructive">
            <AlertDescription>{{ $t(evaluationErrorLabelKey(evaluation.error_code)) }}</AlertDescription>
          </Alert>

          <section v-if="evaluation.summary" class="flex flex-col gap-2">
            <h3 class="text-sm font-semibold">{{ $t('jobs.evaluation.detail.summary') }}</h3>
            <p class="text-sm leading-relaxed">{{ evaluation.summary }}</p>
          </section>

          <div
            v-if="evaluation.strengths.length > 0 || evaluation.gaps.length > 0"
            class="grid gap-4 sm:grid-cols-2"
          >
            <section v-if="evaluation.strengths.length > 0" class="flex flex-col gap-2">
              <h3 class="text-sm font-semibold">{{ $t('jobs.evaluation.detail.strengths') }}</h3>

              <ul class="ml-4 flex list-disc flex-col gap-1 text-sm">
                <li v-for="strength in evaluation.strengths" :key="strength">{{ strength }}</li>
              </ul>
            </section>

            <section v-if="evaluation.gaps.length > 0" class="flex flex-col gap-2">
              <h3 class="text-sm font-semibold">{{ $t('jobs.evaluation.detail.gaps') }}</h3>

              <ul class="ml-4 flex list-disc flex-col gap-1 text-sm">
                <li v-for="gap in evaluation.gaps" :key="gap">{{ gap }}</li>
              </ul>
            </section>
          </div>

          <Separator />

          <section class="flex flex-col gap-3">
            <h3 class="text-sm font-semibold">{{ $t('jobs.evaluation.detail.criteria') }}</h3>

            <CriterionScoreList
              :criteria="props.criteria"
              :is-loading="props.isLoading"
              :error-message="props.errorMessage"
            />
          </section>

          <p v-if="evaluation.model && evaluation.evaluated_at" class="text-xs text-muted-foreground">
            {{
              $t('jobs.evaluation.detail.evaluatedBy', {
                model: evaluation.model,
                date: formatDate(evaluation.evaluated_at),
              })
            }}
          </p>
        </div>

        <SheetFooter class="flex-row justify-end border-t">
          <Button
            variant="outline"
            data-testid="sheet-download"
            :disabled="props.downloadingId !== null"
            @click="emit('downloadResume', props.application)"
          >
            <Spinner v-if="props.downloadingId === props.application.id" data-icon="inline-start" />
            <DownloadIcon v-else data-icon="inline-start" />
            {{ $t('jobs.applications.downloadResume') }}
          </Button>

          <Button
            data-testid="sheet-evaluate"
            :disabled="isEvaluateDisabled"
            @click="emit('evaluate', props.application)"
          >
            <Spinner v-if="props.evaluatingId === props.application.id" data-icon="inline-start" />
            <SparklesIcon v-else data-icon="inline-start" />
            {{ $t(evaluateActionLabelKey(props.application)) }}
          </Button>
        </SheetFooter>
      </template>
    </SheetContent>
  </Sheet>
</template>
