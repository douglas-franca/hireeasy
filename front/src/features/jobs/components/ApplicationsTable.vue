<script setup lang="ts">
import { DownloadIcon, SparklesIcon } from '@lucide/vue'

import EvaluationStatusBadge from '@/features/jobs/components/EvaluationStatusBadge.vue'
import MandatoryBadge from '@/features/jobs/components/MandatoryBadge.vue'
import ScoreBar from '@/features/jobs/components/ScoreBar.vue'
import {
  canEvaluateApplication,
  evaluateActionLabelKey,
  rankingPosition,
} from '@/features/jobs/model/applicationRanking'
import { type Application } from '@/features/jobs/services/api/jobs.types'
import { Button } from '@/shared/ui/button'
import { Spinner } from '@/shared/ui/spinner'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

const props = defineProps<{
  applications: Application[]
  canEvaluate: boolean
  downloadingId: string | null
  evaluatingId: string | null
}>()

const emit = defineEmits<{
  downloadResume: [application: Application]
  evaluate: [application: Application]
  viewAnalysis: [application: Application]
}>()

function positionLabel(application: Application, index: number) {
  return rankingPosition(application, index) ?? '—'
}

function isEvaluateDisabled(application: Application) {
  return !props.canEvaluate || props.evaluatingId !== null || !canEvaluateApplication(application)
}
</script>

<template>
  <div class="rounded-xl border bg-card">
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead class="w-12">{{ $t('jobs.applications.ranking.columns.position') }}</TableHead>
          <TableHead>{{ $t('jobs.applications.ranking.columns.candidate') }}</TableHead>
          <TableHead>{{ $t('jobs.applications.ranking.columns.score') }}</TableHead>
          <TableHead>{{ $t('jobs.applications.ranking.columns.mandatory') }}</TableHead>
          <TableHead>{{ $t('jobs.applications.ranking.columns.analysis') }}</TableHead>
          <TableHead class="text-right">{{ $t('jobs.applications.ranking.columns.actions') }}</TableHead>
        </TableRow>
      </TableHeader>

      <TableBody>
        <TableRow v-for="(application, index) in props.applications" :key="application.id">
          <TableCell class="text-sm font-semibold tabular-nums text-muted-foreground">{{
            positionLabel(application, index)
          }}</TableCell>

          <TableCell>
            <div class="flex flex-col">
              <span class="font-medium">{{ application.name }}</span>
              <span class="text-xs text-muted-foreground">{{ application.email }}</span>
            </div>
          </TableCell>

          <TableCell>
            <ScoreBar
              :score="application.evaluation.overall_score"
              :is-outdated="application.evaluation.status !== 'evaluated'"
            />
          </TableCell>

          <TableCell>
            <MandatoryBadge :meets-mandatory="application.evaluation.meets_mandatory" />
          </TableCell>

          <TableCell>
            <EvaluationStatusBadge
              :status="application.evaluation.status"
              :error-code="application.evaluation.error_code"
            />
          </TableCell>

          <TableCell>
            <div class="flex items-center justify-end gap-1">
              <Button
                variant="outline"
                size="sm"
                data-testid="view-analysis"
                @click="emit('viewAnalysis', application)"
              >
                {{ $t('jobs.applications.ranking.viewAnalysis') }}
              </Button>

              <Button
                variant="ghost"
                size="sm"
                data-testid="evaluate"
                :disabled="isEvaluateDisabled(application)"
                @click="emit('evaluate', application)"
              >
                <Spinner v-if="props.evaluatingId === application.id" data-icon="inline-start" />
                <SparklesIcon v-else data-icon="inline-start" />
                {{ $t(evaluateActionLabelKey(application)) }}
              </Button>

              <Button
                variant="ghost"
                size="icon-sm"
                data-testid="download-resume"
                :disabled="props.downloadingId !== null"
                :aria-label="$t('jobs.applications.downloadResume')"
                :title="$t('jobs.applications.downloadResume')"
                @click="emit('downloadResume', application)"
              >
                <Spinner v-if="props.downloadingId === application.id" />
                <DownloadIcon v-else />
              </Button>
            </div>
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
