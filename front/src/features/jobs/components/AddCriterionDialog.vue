<script setup lang="ts">
import { computed } from 'vue'

import CriterionForm from '@/features/jobs/components/CriterionForm.vue'
import { type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/shared/ui/dialog'

const props = withDefaults(
  defineProps<{
    errorMessage: string | null
    initialValues?: CriterionFormValues
    isOpen: boolean
    isSubmitting: boolean
    mode?: 'add' | 'edit'
  }>(),
  { mode: 'add' },
)
const emit = defineEmits<{ close: []; submit: [values: CriterionFormValues] }>()

const titleKey = computed(() => {
  if (props.mode === 'edit') return 'jobs.criteria.dialog.editTitle'

  return 'jobs.criteria.dialog.title'
})

function updateOpen(isOpen: boolean) {
  if (!isOpen) emit('close')
}
</script>

<template>
  <Dialog :open="props.isOpen" @update:open="updateOpen">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ $t(titleKey) }}</DialogTitle>
        <DialogDescription>{{ $t('jobs.criteria.dialog.description') }}</DialogDescription>
      </DialogHeader>

      <CriterionForm
        :mode="props.mode"
        :initial-values="props.initialValues"
        :error-message="props.errorMessage"
        :is-submitting="props.isSubmitting"
        @submit="emit('submit', $event)"
        @cancel="emit('close')"
      />
    </DialogContent>
  </Dialog>
</template>
