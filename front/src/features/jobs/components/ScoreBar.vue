<script setup lang="ts">
import { computed } from 'vue'

import { formatScore, scoreTone } from '@/features/jobs/model/applicationRanking'

const props = defineProps<{ isOutdated?: boolean; score: number | null }>()

const barClass = computed(() => {
  if (props.score === null) return ''

  const tone = scoreTone(props.score)

  if (tone === 'strong') return 'bg-emerald-500'

  if (tone === 'medium') return 'bg-amber-500'

  return 'bg-rose-500'
})
</script>

<template>
  <span v-if="props.score === null" class="text-sm text-muted-foreground">—</span>

  <div v-else class="flex items-center gap-3" :class="{ 'opacity-50': props.isOutdated }">
    <span class="sr-only">{{ $t('jobs.evaluation.detail.overallScore') }}:</span>

    <span class="w-11 text-sm font-semibold tabular-nums">{{ formatScore(props.score) }}</span>

    <div class="h-1.5 w-24 overflow-hidden rounded-full bg-muted" aria-hidden="true">
      <div class="h-full rounded-full" :class="barClass" :style="{ width: `${props.score}%` }" />
    </div>
  </div>
</template>
