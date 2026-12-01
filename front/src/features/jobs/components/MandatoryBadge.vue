<script setup lang="ts">
import { CheckIcon, XIcon } from '@lucide/vue'

import { Badge } from '@/shared/ui/badge'

const props = defineProps<{ meetsMandatory: boolean | null }>()
</script>

<template>
  <Badge
    v-if="props.meetsMandatory === true"
    variant="secondary"
    class="bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300"
  >
    <CheckIcon />
    {{ $t('jobs.evaluation.mandatory.meets') }}
  </Badge>

  <Badge v-else-if="props.meetsMandatory === false" variant="destructive">
    <XIcon />
    {{ $t('jobs.evaluation.mandatory.notMeets') }}
  </Badge>

  <span v-else class="text-sm text-muted-foreground">{{ $t('jobs.evaluation.mandatory.unknown') }}</span>
</template>
