<script setup lang="ts">
import JobStatusBadge from '@/features/jobs/components/JobStatusBadge.vue'
import { seniorityLabelKey } from '@/features/jobs/model/jobPresentation'
import { type Job } from '@/features/jobs/services/api/jobs.types'
import { formatDate } from '@/shared/lib/formatDate'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

const props = defineProps<{ jobs: Job[] }>()
</script>

<template>
  <div class="rounded-xl border bg-card">
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{{ $t('jobs.list.columns.name') }}</TableHead>
          <TableHead>{{ $t('jobs.list.columns.seniority') }}</TableHead>
          <TableHead>{{ $t('jobs.list.columns.status') }}</TableHead>
          <TableHead class="text-right">{{ $t('jobs.list.columns.createdAt') }}</TableHead>
        </TableRow>
      </TableHeader>

      <TableBody>
        <TableRow v-for="job in props.jobs" :key="job.id">
          <TableCell class="font-medium">
            <RouterLink
              class="hover:underline"
              :to="{ name: 'job-detail', params: { jobId: job.id } }"
              >{{
                job.name
              }}</RouterLink
            >
          </TableCell>

          <TableCell class="text-muted-foreground">{{ $t(seniorityLabelKey(job.seniority)) }}</TableCell>

          <TableCell>
            <JobStatusBadge :status="job.status" />
          </TableCell>

          <TableCell class="text-right text-muted-foreground">{{
            formatDate(job.created_at)
          }}</TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </div>
</template>
