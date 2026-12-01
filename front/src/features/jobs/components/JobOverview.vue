<script setup lang="ts">
import { type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { formatDate } from '@/shared/lib/formatDate'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'

const props = defineProps<{ job: JobDetail }>()
</script>

<template>
  <div class="flex flex-col gap-6">
    <Card>
      <CardHeader>
        <CardTitle>{{ $t('jobs.detail.overview.description') }}</CardTitle>
      </CardHeader>

      <CardContent>
        <p class="whitespace-pre-line text-sm leading-relaxed">{{ props.job.description }}</p>
      </CardContent>
    </Card>

    <Card>
      <CardHeader>
        <CardTitle>{{ $t('jobs.detail.overview.responsibilities') }}</CardTitle>
      </CardHeader>

      <CardContent>
        <ul
          v-if="props.job.responsibilities.length > 0"
          class="ml-4 flex list-disc flex-col gap-1.5 text-sm"
        >
          <li v-for="responsibility in props.job.responsibilities" :key="responsibility">
            {{ responsibility }}
          </li>
        </ul>

        <p v-else class="text-sm text-muted-foreground">
          {{ $t('jobs.detail.overview.noResponsibilities') }}
        </p>
      </CardContent>
    </Card>

    <dl class="flex flex-wrap gap-x-8 gap-y-2 text-sm text-muted-foreground">
      <div class="flex gap-2">
        <dt>{{ $t('jobs.detail.overview.createdAt') }}</dt>
        <dd class="text-foreground">{{ formatDate(props.job.created_at) }}</dd>
      </div>

      <div v-if="props.job.published_at" class="flex gap-2">
        <dt>{{ $t('jobs.detail.overview.publishedAt') }}</dt>
        <dd class="text-foreground">{{ formatDate(props.job.published_at) }}</dd>
      </div>
    </dl>
  </div>
</template>
