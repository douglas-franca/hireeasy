<script setup lang="ts">
import { computed, reactive, shallowRef } from 'vue'

import {
  classificationLabelKey,
  classificationOptions,
  importanceOptions,
  isCriterionClassification,
} from '@/features/jobs/model/jobPresentation'
import { type CriterionFormValues, criterionSchema } from '@/features/jobs/model/jobValidation'
import { type FieldErrors, collectFieldErrors } from '@/shared/lib/formErrors'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Field, FieldError, FieldGroup, FieldLabel } from '@/shared/ui/field'
import { Input } from '@/shared/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/shared/ui/select'
import { Spinner } from '@/shared/ui/spinner'
import { Textarea } from '@/shared/ui/textarea'

const props = withDefaults(
  defineProps<{
    errorMessage: string | null
    initialValues?: CriterionFormValues
    isSubmitting: boolean
    mode?: 'add' | 'edit'
  }>(),
  { mode: 'add' },
)
const emit = defineEmits<{ submit: [values: CriterionFormValues]; cancel: [] }>()

const DEFAULT_IMPORTANCE = 3

const values = reactive({
  name: props.initialValues?.name ?? '',
  description: props.initialValues?.description ?? '',
  classification: props.initialValues?.classification ?? 'mandatory',
  importance: props.initialValues?.importance ?? DEFAULT_IMPORTANCE,
})
const submitLabelKey = computed(() => {
  if (props.mode === 'edit') return 'jobs.criteria.dialog.editSubmit'

  return 'jobs.criteria.dialog.submit'
})
const errors = shallowRef<FieldErrors>({})

function updateClassification(value: unknown) {
  if (isCriterionClassification(value)) values.classification = value
}

function updateImportance(value: unknown) {
  values.importance = Number(value)
}

function submit() {
  const result = criterionSchema.safeParse(values)

  if (!result.success) {
    errors.value = collectFieldErrors(result.error)
    return
  }

  errors.value = {}
  emit('submit', result.data)
}
</script>

<template>
  <form class="flex flex-col gap-6" @submit.prevent="submit">
    <FieldGroup>
      <Field :data-invalid="Boolean(errors.name)">
        <FieldLabel for="criterion-name">{{ $t('jobs.criteria.dialog.name') }}</FieldLabel>
        <Input
          id="criterion-name"
          v-model="values.name"
          :placeholder="$t('jobs.criteria.dialog.namePlaceholder')"
          :aria-invalid="Boolean(errors.name)"
        />
        <FieldError v-if="errors.name">{{ $t(errors.name) }}</FieldError>
      </Field>

      <Field :data-invalid="Boolean(errors.description)">
        <FieldLabel for="criterion-description">{{
          $t('jobs.criteria.dialog.descriptionLabel')
        }}</FieldLabel>
        <Textarea
          id="criterion-description"
          v-model="values.description"
          rows="4"
          :placeholder="$t('jobs.criteria.dialog.descriptionPlaceholder')"
          :aria-invalid="Boolean(errors.description)"
        />
        <FieldError v-if="errors.description">{{ $t(errors.description) }}</FieldError>
      </Field>

      <div class="grid gap-4 sm:grid-cols-2">
        <Field :data-invalid="Boolean(errors.classification)">
          <FieldLabel for="criterion-classification">{{
            $t('jobs.criteria.dialog.classification')
          }}</FieldLabel>
          <Select :model-value="values.classification" @update:model-value="updateClassification">
            <SelectTrigger id="criterion-classification" class="w-full">
              <SelectValue />
            </SelectTrigger>

            <SelectContent>
              <SelectItem v-for="option in classificationOptions" :key="option" :value="option">
                {{ $t(classificationLabelKey(option)) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FieldError v-if="errors.classification">{{ $t(errors.classification) }}</FieldError>
        </Field>

        <Field :data-invalid="Boolean(errors.importance)">
          <FieldLabel for="criterion-importance">{{ $t('jobs.criteria.dialog.importance') }}</FieldLabel>
          <Select :model-value="String(values.importance)" @update:model-value="updateImportance">
            <SelectTrigger id="criterion-importance" class="w-full">
              <SelectValue />
            </SelectTrigger>

            <SelectContent>
              <SelectItem v-for="option in importanceOptions" :key="option" :value="String(option)">
                {{ $t(`jobs.importance.options.${option}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
          <FieldError v-if="errors.importance">{{ $t(errors.importance) }}</FieldError>
        </Field>
      </div>
    </FieldGroup>

    <Alert v-if="props.errorMessage" variant="destructive">
      <AlertDescription>{{ props.errorMessage }}</AlertDescription>
    </Alert>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" data-testid="cancel" @click="emit('cancel')">
        {{ $t('jobs.criteria.dialog.cancel') }}
      </Button>

      <Button type="submit" :disabled="props.isSubmitting">
        <Spinner v-if="props.isSubmitting" data-icon="inline-start" />
        {{ $t(submitLabelKey) }}
      </Button>
    </div>
  </form>
</template>
