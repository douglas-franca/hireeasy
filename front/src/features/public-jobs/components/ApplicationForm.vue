<script setup lang="ts">
import { FileTextIcon } from '@lucide/vue'
import { computed, reactive, shallowRef, useTemplateRef } from 'vue'

import {
  type ApplicationFormValues,
  applicationSchema,
} from '@/features/public-jobs/model/applicationValidation'
import { type FieldErrors, collectFieldErrors } from '@/shared/lib/formErrors'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/shared/ui/field'
import { Input } from '@/shared/ui/input'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{ errorMessage: string | null; isSubmitting: boolean }>()
const emit = defineEmits<{ submit: [values: ApplicationFormValues] }>()

const resumeInput = useTemplateRef<HTMLInputElement>('resumeInput')
const values = reactive<{ name: string; email: string; phone: string; resume: File | null }>({
  name: '',
  email: '',
  phone: '',
  resume: null,
})
const errors = shallowRef<FieldErrors>({})
const resumeName = computed(() => values.resume?.name ?? null)

function chooseResume() {
  resumeInput.value?.click()
}

function selectResume(event: Event) {
  const input = event.target as HTMLInputElement

  values.resume = input.files?.[0] ?? null
}

function submit() {
  const result = applicationSchema.safeParse(values)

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
        <FieldLabel for="application-name">{{ $t('publicJobs.form.name') }}</FieldLabel>
        <Input
          id="application-name"
          v-model="values.name"
          autocomplete="name"
          :aria-invalid="Boolean(errors.name)"
        />
        <FieldError v-if="errors.name">{{ $t(errors.name) }}</FieldError>
      </Field>

      <Field :data-invalid="Boolean(errors.email)">
        <FieldLabel for="application-email">{{ $t('publicJobs.form.email') }}</FieldLabel>
        <Input
          id="application-email"
          v-model="values.email"
          type="email"
          autocomplete="email"
          :aria-invalid="Boolean(errors.email)"
        />
        <FieldError v-if="errors.email">{{ $t(errors.email) }}</FieldError>
      </Field>

      <Field :data-invalid="Boolean(errors.phone)">
        <FieldLabel for="application-phone">{{ $t('publicJobs.form.phone') }}</FieldLabel>
        <Input
          id="application-phone"
          v-model="values.phone"
          type="tel"
          autocomplete="tel"
          :aria-invalid="Boolean(errors.phone)"
        />
        <FieldError v-if="errors.phone">{{ $t(errors.phone) }}</FieldError>
      </Field>

      <Field :data-invalid="Boolean(errors.resume)">
        <FieldLabel for="application-resume">{{ $t('publicJobs.form.resume') }}</FieldLabel>

        <div class="flex items-center gap-3 rounded-lg border border-dashed p-3">
          <FileTextIcon class="size-5 shrink-0 text-muted-foreground" />

          <span
            class="min-w-0 flex-1 truncate text-sm"
            :class="{ 'text-muted-foreground': !resumeName }"
          >
            {{ resumeName ?? $t('publicJobs.form.resumeHint') }}
          </span>

          <Button type="button" variant="outline" size="sm" @click="chooseResume">
            {{ resumeName ? $t('publicJobs.form.resumeChange') : $t('publicJobs.form.resumeChoose') }}
          </Button>
        </div>

        <input
          id="application-resume"
          ref="resumeInput"
          class="sr-only"
          type="file"
          accept="application/pdf,.pdf"
          @change="selectResume"
        >

        <FieldDescription v-if="resumeName">{{ $t('publicJobs.form.resumeHint') }}</FieldDescription>
        <FieldError v-if="errors.resume">{{ $t(errors.resume) }}</FieldError>
      </Field>
    </FieldGroup>

    <Alert v-if="props.errorMessage" variant="destructive">
      <AlertDescription>{{ props.errorMessage }}</AlertDescription>
    </Alert>

    <Button type="submit" :disabled="props.isSubmitting">
      <Spinner v-if="props.isSubmitting" data-icon="inline-start" />
      {{ $t('publicJobs.form.submit') }}
    </Button>
  </form>
</template>
