<script setup lang="ts">
import { computed } from 'vue'

import { groupCriteriaByClassification } from '@/features/jobs/model/jobPresentation'
import { type JobDetail } from '@/features/jobs/services/api/jobs.types'

const props = defineProps<{ job: JobDetail }>()

const criteria = computed(() => groupCriteriaByClassification(props.job.criteria))
</script>

<template>
  <div class="flex flex-col gap-8">
    <section class="flex flex-col gap-3">
      <h2 class="text-lg font-semibold">{{ $t('publicJobs.details.about') }}</h2>
      <p class="whitespace-pre-line text-sm leading-relaxed text-foreground/90">
        {{ props.job.description }}
      </p>
    </section>

    <section v-if="props.job.responsibilities.length > 0" class="flex flex-col gap-3">
      <h2 class="text-lg font-semibold">{{ $t('publicJobs.details.responsibilities') }}</h2>

      <ul class="ml-4 flex list-disc flex-col gap-1.5 text-sm text-foreground/90">
        <li v-for="responsibility in props.job.responsibilities" :key="responsibility">
          {{ responsibility }}
        </li>
      </ul>
    </section>

    <section v-if="props.job.criteria.length > 0" class="flex flex-col gap-4">
      <h2 class="text-lg font-semibold">{{ $t('publicJobs.details.requirements') }}</h2>

      <div v-if="criteria.mandatory.length > 0" class="flex flex-col gap-2">
        <h3 class="text-sm font-medium text-muted-foreground">
          {{ $t('publicJobs.details.mandatory') }}
        </h3>

        <ul class="flex flex-col gap-2">
          <li
            v-for="criterion in criteria.mandatory"
            :key="criterion.id"
            class="rounded-lg border bg-card p-3"
          >
            <p class="text-sm font-medium">{{ criterion.name }}</p>
            <p class="text-sm text-muted-foreground">{{ criterion.description }}</p>
          </li>
        </ul>
      </div>

      <div v-if="criteria.desirable.length > 0" class="flex flex-col gap-2">
        <h3 class="text-sm font-medium text-muted-foreground">
          {{ $t('publicJobs.details.desirable') }}
        </h3>

        <ul class="flex flex-col gap-2">
          <li
            v-for="criterion in criteria.desirable"
            :key="criterion.id"
            class="rounded-lg border bg-card p-3"
          >
            <p class="text-sm font-medium">{{ criterion.name }}</p>
            <p class="text-sm text-muted-foreground">{{ criterion.description }}</p>
          </li>
        </ul>
      </div>
    </section>
  </div>
</template>
