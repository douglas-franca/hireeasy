<script setup lang="ts">
import { PlusIcon } from '@lucide/vue'
import { computed } from 'vue'

import AddCriterionDialog from '@/features/jobs/components/AddCriterionDialog.vue'
import CriteriaList from '@/features/jobs/components/CriteriaList.vue'
import { canAddCriterion } from '@/features/jobs/model/jobPresentation'
import { type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import { type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { Button } from '@/shared/ui/button'

const props = defineProps<{
  errorMessage: string | null
  isDialogOpen: boolean
  isSubmitting: boolean
  job: JobDetail
}>()

const emit = defineEmits<{
  addCriterion: [values: CriterionFormValues]
  closeDialog: []
  openDialog: []
}>()

const isEditable = computed(() => canAddCriterion(props.job))
const hasCriteria = computed(() => props.job.criteria.length > 0)
</script>

<template>
  <section class="flex flex-col gap-4">
    <div class="flex items-start justify-between gap-4">
      <div class="flex flex-col gap-1">
        <h2 class="text-base font-semibold">{{ $t('jobs.criteria.title') }}</h2>
        <p class="text-sm text-muted-foreground">{{ $t('jobs.criteria.subtitle') }}</p>
      </div>

      <Button v-if="isEditable" size="sm" @click="emit('openDialog')">
        <PlusIcon data-icon="inline-start" />
        {{ $t('jobs.criteria.add') }}
      </Button>
    </div>

    <CriteriaList v-if="hasCriteria" :criteria="props.job.criteria" />

    <p
      v-else
      class="rounded-xl border border-dashed bg-card px-4 py-8 text-center text-sm text-muted-foreground"
    >
      {{ $t('jobs.criteria.empty') }}
    </p>

    <p v-if="!isEditable" class="text-xs text-muted-foreground">{{ $t('jobs.criteria.lockedHint') }}</p>

    <AddCriterionDialog
      :is-open="props.isDialogOpen"
      :is-submitting="props.isSubmitting"
      :error-message="props.errorMessage"
      @close="emit('closeDialog')"
      @submit="emit('addCriterion', $event)"
    />
  </section>
</template>
