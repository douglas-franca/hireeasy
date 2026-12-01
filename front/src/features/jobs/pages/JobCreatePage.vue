<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import JobBriefingCard from '@/features/jobs/components/JobBriefingCard.vue'
import JobForm from '@/features/jobs/components/JobForm.vue'
import JobsBreadcrumb from '@/features/jobs/components/JobsBreadcrumb.vue'
import SuggestedCriteriaSection from '@/features/jobs/components/SuggestedCriteriaSection.vue'
import SuggestionNotes from '@/features/jobs/components/SuggestionNotes.vue'
import { useJobCreate } from '@/features/jobs/composables/useJobCreate'
import { useJobSuggestion } from '@/features/jobs/composables/useJobSuggestion'
import { type CreateJobFormValues } from '@/features/jobs/model/jobValidation'
import PageHeader from '@/shared/components/PageHeader.vue'
import { Card, CardContent } from '@/shared/ui/card'

const router = useRouter()
const jobCreate = useJobCreate()
const suggestion = useJobSuggestion()
const { errorMessage, isSubmitting } = jobCreate
const initialValues = computed(() => suggestion.draftJob.value ?? undefined)

async function createJob(values: CreateJobFormValues) {
  const result = await jobCreate.submit(values, suggestion.criterionPayloads.value)

  if (!result) return

  await router.push({ name: 'job-detail', params: { jobId: result.job.id } })
}

function cancel() {
  router.push({ name: 'jobs' })
}
</script>

<template>
  <div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
    <JobsBreadcrumb :current-label="$t('jobs.create.title')" />

    <PageHeader :title="$t('jobs.create.title')" :description="$t('jobs.create.subtitle')" />

    <JobBriefingCard
      :error-message="suggestion.errorMessage.value"
      :has-draft="suggestion.hasDraft.value"
      :is-suggesting="suggestion.isSuggesting.value"
      @suggest="suggestion.suggest"
    />

    <SuggestionNotes :assumptions="suggestion.assumptions.value" :warnings="suggestion.warnings.value" />

    <Card>
      <CardContent>
        <JobForm
          :key="suggestion.draftVersion.value"
          :initial-values="initialValues"
          :error-message="errorMessage"
          :is-submitting="isSubmitting"
          @submit="createJob"
          @cancel="cancel"
        >
          <SuggestedCriteriaSection
            v-if="suggestion.hasDraft.value"
            :criteria="suggestion.draftCriteria.value"
            :editing-criterion="suggestion.editingCriterion.value"
            :is-dialog-open="suggestion.isCriterionDialogOpen.value"
            @add="suggestion.openAddCriterion"
            @edit="suggestion.openEditCriterion"
            @remove="suggestion.removeCriterion"
            @save-criterion="suggestion.saveCriterion"
            @close-dialog="suggestion.closeCriterionDialog"
          />
        </JobForm>
      </CardContent>
    </Card>
  </div>
</template>
