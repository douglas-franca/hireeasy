<script setup lang="ts">
import { computed, reactive, shallowRef } from 'vue'

import ResponsibilitiesInput from '@/features/jobs/components/ResponsibilitiesInput.vue'
import {
  isJobSeniority,
  seniorityLabelKey,
  seniorityOptions,
} from '@/features/jobs/model/jobPresentation'
import {
  type CreateJobFormInput,
  type CreateJobFormValues,
  createJobSchema,
} from '@/features/jobs/model/jobValidation'
import { type FieldErrors, collectFieldErrors } from '@/shared/lib/formErrors'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/shared/ui/field'
import { Input } from '@/shared/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/shared/ui/select'
import { Spinner } from '@/shared/ui/spinner'
import { Textarea } from '@/shared/ui/textarea'

const props = defineProps<{
  errorMessage: string | null
  initialValues?: CreateJobFormInput
  isSubmitting: boolean
}>()
const emit = defineEmits<{ submit: [values: CreateJobFormValues]; cancel: [] }>()

const NO_SENIORITY = 'none'

const values = reactive<CreateJobFormInput>({
  name: props.initialValues?.name ?? '',
  description: props.initialValues?.description ?? '',
  seniority: props.initialValues?.seniority ?? '',
  responsibilities: [...(props.initialValues?.responsibilities ?? [''])],
})
const errors = shallowRef<FieldErrors>({})
const seniorityValue = computed(() => values.seniority || NO_SENIORITY)

function updateSeniority(value: unknown) {
  values.seniority = isJobSeniority(value) ? value : ''
}

function submit() {
  const result = createJobSchema.safeParse(values)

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
        <FieldLabel for="job-name">{{ $t('jobs.form.name') }}</FieldLabel>
        <Input
          id="job-name"
          v-model="values.name"
          :placeholder="$t('jobs.form.namePlaceholder')"
          :aria-invalid="Boolean(errors.name)"
        />
        <FieldError v-if="errors.name">{{ $t(errors.name) }}</FieldError>
      </Field>

      <Field :data-invalid="Boolean(errors.description)">
        <FieldLabel for="job-description">{{ $t('jobs.form.description') }}</FieldLabel>
        <Textarea
          id="job-description"
          v-model="values.description"
          rows="6"
          :placeholder="$t('jobs.form.descriptionPlaceholder')"
          :aria-invalid="Boolean(errors.description)"
        />
        <FieldError v-if="errors.description">{{ $t(errors.description) }}</FieldError>
      </Field>

      <Field>
        <FieldLabel for="job-seniority">{{ $t('jobs.form.seniority') }}</FieldLabel>
        <Select :model-value="seniorityValue" @update:model-value="updateSeniority">
          <SelectTrigger id="job-seniority" class="w-full sm:w-64">
            <SelectValue :placeholder="$t('jobs.form.seniorityPlaceholder')" />
          </SelectTrigger>

          <SelectContent>
            <SelectItem :value="NO_SENIORITY">{{ $t('jobs.form.senioritySkip') }}</SelectItem>

            <SelectItem v-for="option in seniorityOptions" :key="option" :value="option">
              {{ $t(seniorityLabelKey(option)) }}
            </SelectItem>
          </SelectContent>
        </Select>
      </Field>

      <Field>
        <FieldLabel>{{ $t('jobs.form.responsibilities') }}</FieldLabel>
        <FieldDescription>{{ $t('jobs.form.responsibilitiesHint') }}</FieldDescription>
        <ResponsibilitiesInput v-model="values.responsibilities" />
      </Field>
    </FieldGroup>

    <slot />

    <Alert v-if="props.errorMessage" variant="destructive">
      <AlertDescription>{{ props.errorMessage }}</AlertDescription>
    </Alert>

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" data-testid="cancel" @click="emit('cancel')">
        {{ $t('jobs.form.cancel') }}
      </Button>

      <Button type="submit" :disabled="props.isSubmitting">
        <Spinner v-if="props.isSubmitting" data-icon="inline-start" />
        {{ $t('jobs.form.submit') }}
      </Button>
    </div>
  </form>
</template>
