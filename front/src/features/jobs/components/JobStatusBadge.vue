<script setup lang="ts">
import { computed } from 'vue'

import { statusLabelKey } from '@/features/jobs/model/jobPresentation'
import { type JobStatus } from '@/features/jobs/services/api/jobs.types'
import { Badge } from '@/shared/ui/badge'

const props = defineProps<{ status: JobStatus }>()

const isPublished = computed(() => props.status === 'published')
const variant = computed(() => (isPublished.value ? 'secondary' : 'outline'))
const publishedClass = 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300'
</script>

<template>
  <Badge :variant="variant" :class="isPublished ? publishedClass : ''">
    {{ $t(statusLabelKey(props.status)) }}
  </Badge>
</template>
