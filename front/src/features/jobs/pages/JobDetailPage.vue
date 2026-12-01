<script setup lang="ts">
import { SearchXIcon } from '@lucide/vue'
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import ApplicationDetailSheet from '@/features/jobs/components/ApplicationDetailSheet.vue'
import ApplicationsSection from '@/features/jobs/components/ApplicationsSection.vue'
import CriteriaSection from '@/features/jobs/components/CriteriaSection.vue'
import JobOverview from '@/features/jobs/components/JobOverview.vue'
import JobStatusBadge from '@/features/jobs/components/JobStatusBadge.vue'
import JobsBreadcrumb from '@/features/jobs/components/JobsBreadcrumb.vue'
import PublishJobCard from '@/features/jobs/components/PublishJobCard.vue'
import ShareJobLink from '@/features/jobs/components/ShareJobLink.vue'
import { useApplicationDetail } from '@/features/jobs/composables/useApplicationDetail'
import { useApplicationEvaluation } from '@/features/jobs/composables/useApplicationEvaluation'
import { useJobApplications } from '@/features/jobs/composables/useJobApplications'
import { useJobDetail } from '@/features/jobs/composables/useJobDetail'
import { seniorityLabelKey } from '@/features/jobs/model/jobPresentation'
import EmptyState from '@/shared/components/EmptyState.vue'
import PageHeader from '@/shared/components/PageHeader.vue'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Skeleton } from '@/shared/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/shared/ui/tabs'

const route = useRoute()
const jobId = computed(() => String(route.params.jobId))
const detail = useJobDetail(jobId)
const applications = useJobApplications(jobId)
const evaluation = useApplicationEvaluation(jobId, applications.refresh)
const analysis = useApplicationDetail(jobId, applications.applications)
const { job, isLoading, isNotFound, errorMessage } = detail
const isDraft = computed(() => job.value?.status === 'draft')
const isPublished = computed(() => job.value?.status === 'published')
const breadcrumbLabel = computed(() => job.value?.name ?? '')
</script>

<template>
  <div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
    <JobsBreadcrumb :current-label="breadcrumbLabel" />

    <div v-if="isLoading" class="flex flex-col gap-4">
      <Skeleton class="h-8 w-72" />
      <Skeleton class="h-64 w-full" />
    </div>

    <EmptyState
      v-else-if="isNotFound"
      :title="$t('jobs.detail.notFound')"
      :description="$t('jobs.detail.notFoundDescription')"
    >
      <template #icon>
        <SearchXIcon class="size-5" />
      </template>

      <template #actions>
        <Button as-child variant="outline">
          <RouterLink :to="{ name: 'jobs' }">{{ $t('jobs.detail.backToList') }}</RouterLink>
        </Button>
      </template>
    </EmptyState>

    <Alert v-else-if="errorMessage" variant="destructive">
      <AlertDescription>{{ errorMessage }}</AlertDescription>
    </Alert>

    <template v-else-if="job">
      <PageHeader :title="job.name" :description="$t(seniorityLabelKey(job.seniority))">
        <template #actions>
          <JobStatusBadge :status="job.status" />
        </template>
      </PageHeader>

      <div class="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <Tabs default-value="overview">
          <TabsList>
            <TabsTrigger value="overview">{{ $t('jobs.detail.tabs.overview') }}</TabsTrigger>

            <TabsTrigger value="criteria">
              {{ $t('jobs.detail.tabs.criteria') }}
              ({{ job.criteria.length }})
            </TabsTrigger>

            <TabsTrigger value="applications">
              {{ $t('jobs.detail.tabs.applications') }}
              ({{ applications.applications.value.length }})
            </TabsTrigger>
          </TabsList>

          <TabsContent value="overview" class="pt-4">
            <JobOverview :job="job" />
          </TabsContent>

          <TabsContent value="criteria" class="pt-4">
            <CriteriaSection
              :job="job"
              :is-dialog-open="detail.isCriterionDialogOpen.value"
              :is-submitting="detail.isAddingCriterion.value"
              :error-message="detail.criterionError.value"
              @open-dialog="detail.openCriterionDialog"
              @close-dialog="detail.closeCriterionDialog"
              @add-criterion="detail.addCriterion"
            />
          </TabsContent>

          <TabsContent value="applications" class="pt-4">
            <ApplicationsSection
              :applications="applications.applications.value"
              :is-loading="applications.isLoading.value"
              :error-message="applications.errorMessage.value"
              :download-error="applications.downloadError.value"
              :downloading-id="applications.downloadingId.value"
              :evaluating-id="evaluation.evaluatingId.value"
              :evaluation-error="evaluation.errorMessage.value"
              :is-evaluating-all="evaluation.isEvaluatingAll.value"
              :has-evaluation-in-progress="applications.hasEvaluationInProgress.value"
              :job-status="job.status"
              @download-resume="applications.downloadResume"
              @evaluate-all="evaluation.evaluateAll"
              @evaluate-one="evaluation.evaluateOne"
              @view-analysis="analysis.open"
            />
          </TabsContent>
        </Tabs>

        <aside class="flex flex-col gap-4 lg:sticky lg:top-20">
          <PublishJobCard
            v-if="isDraft"
            :job="job"
            :is-publishing="detail.isPublishing.value"
            :error-message="detail.publishError.value"
            @publish="detail.publish"
          />

          <ShareJobLink v-else :job-id="job.id" />
        </aside>
      </div>

      <ApplicationDetailSheet
        :is-open="analysis.isOpen.value"
        :application="analysis.application.value"
        :criteria="analysis.criteria.value"
        :is-loading="analysis.isLoading.value"
        :error-message="analysis.errorMessage.value"
        :can-evaluate="isPublished"
        :evaluating-id="evaluation.evaluatingId.value"
        :downloading-id="applications.downloadingId.value"
        @close="analysis.close"
        @evaluate="evaluation.evaluateOne"
        @download-resume="applications.downloadResume"
      />
    </template>
  </div>
</template>
