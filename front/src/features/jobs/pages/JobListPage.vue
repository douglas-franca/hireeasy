<script setup lang="ts">
import { BriefcaseBusinessIcon, PlusIcon } from '@lucide/vue'

import JobsTable from '@/features/jobs/components/JobsTable.vue'
import { useJobList } from '@/features/jobs/composables/useJobList'
import EmptyState from '@/shared/components/EmptyState.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Skeleton } from '@/shared/ui/skeleton'

const SKELETON_ROW_COUNT = 4

const { jobs, isLoading, errorMessage } = useJobList()
</script>

<template>
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
    <PageHeader :title="$t('jobs.list.title')" :description="$t('jobs.list.subtitle')">
      <template #actions>
        <Button as-child>
          <RouterLink :to="{ name: 'job-create' }">
            <PlusIcon data-icon="inline-start" />
            {{ $t('jobs.list.new') }}
          </RouterLink>
        </Button>
      </template>
    </PageHeader>

    <Alert v-if="errorMessage" variant="destructive">
      <AlertDescription>{{ errorMessage }}</AlertDescription>
    </Alert>

    <div v-else-if="isLoading" class="flex flex-col gap-3">
      <Skeleton v-for="row in SKELETON_ROW_COUNT" :key="row" class="h-12 w-full" />
    </div>

    <JobsTable v-else-if="jobs.length > 0" :jobs="jobs" />

    <EmptyState
      v-else
      :title="$t('jobs.list.empty.title')"
      :description="$t('jobs.list.empty.description')"
    >
      <template #icon>
        <BriefcaseBusinessIcon class="size-5" />
      </template>

      <template #actions>
        <Button as-child>
          <RouterLink :to="{ name: 'job-create' }">
            <PlusIcon data-icon="inline-start" />
            {{ $t('jobs.list.new') }}
          </RouterLink>
        </Button>
      </template>
    </EmptyState>
  </div>
</template>
