<script setup lang="ts">
import { computed } from 'vue'

import { warningLabelKey } from '@/features/jobs/model/jobDraft'
import { type SuggestionWarning } from '@/features/jobs/services/api/jobs.types'
import { Badge } from '@/shared/ui/badge'

const props = defineProps<{ assumptions: string[]; warnings: SuggestionWarning[] }>()

const hasAssumptions = computed(() => props.assumptions.length > 0)
const hasWarnings = computed(() => props.warnings.length > 0)
</script>

<template>
  <div v-if="hasAssumptions || hasWarnings" class="flex flex-col gap-4">
    <section v-if="hasAssumptions" class="flex flex-col gap-2 rounded-xl border bg-card p-4">
      <div class="flex flex-col gap-0.5">
        <h3 class="text-sm font-semibold">{{ $t('jobs.suggest.assumptions.title') }}</h3>
        <p class="text-xs text-muted-foreground">{{ $t('jobs.suggest.assumptions.description') }}</p>
      </div>

      <ul class="ml-4 flex list-disc flex-col gap-1 text-sm">
        <li v-for="assumption in props.assumptions" :key="assumption">{{ assumption }}</li>
      </ul>
    </section>

    <section
      v-if="hasWarnings"
      class="flex flex-col gap-3 rounded-xl border border-amber-200 bg-amber-50 p-4 dark:border-amber-900 dark:bg-amber-950/30"
    >
      <h3 class="text-sm font-semibold">{{ $t('jobs.suggest.warnings.title') }}</h3>

      <ul class="flex flex-col gap-2">
        <li
          v-for="warning in props.warnings"
          :key="`${warning.type}-${warning.message}`"
          class="flex flex-col gap-1"
        >
          <Badge variant="outline" class="bg-background">{{ $t(warningLabelKey(warning.type)) }}</Badge>
          <p class="text-sm">{{ warning.message }}</p>
        </li>
      </ul>
    </section>
  </div>
</template>
