<script setup lang="ts">
import LevelMeter from '@/features/jobs/components/LevelMeter.vue'
import { classificationLabelKey } from '@/features/jobs/model/jobPresentation'
import { type Criterion, type CriterionClassification } from '@/features/jobs/services/api/jobs.types'
import { Badge } from '@/shared/ui/badge'

const props = defineProps<{ criteria: Criterion[] }>()

function badgeVariant(classification: CriterionClassification) {
  if (classification === 'mandatory') return 'default'

  return 'outline'
}
</script>

<template>
  <ul class="flex flex-col gap-3">
    <li
      v-for="criterion in props.criteria"
      :key="criterion.id"
      class="flex flex-col gap-3 rounded-xl border bg-card p-4 sm:flex-row sm:items-start sm:justify-between"
    >
      <div class="flex min-w-0 flex-col gap-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <h3 class="text-sm font-medium">{{ criterion.name }}</h3>

          <Badge :variant="badgeVariant(criterion.classification)">
            {{ $t(classificationLabelKey(criterion.classification)) }}
          </Badge>
        </div>

        <p class="text-sm text-muted-foreground">{{ criterion.description }}</p>
      </div>

      <div class="flex shrink-0 flex-col gap-2 sm:items-end sm:pt-1">
        <LevelMeter
          :level="criterion.importance"
          :label="$t('jobs.importance.value', { value: criterion.importance })"
        />

        <slot name="actions" :criterion="criterion" />
      </div>
    </li>
  </ul>
</template>
