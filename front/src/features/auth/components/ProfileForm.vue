<script setup lang="ts">
import { reactive, shallowRef } from 'vue'

import { type ProfileFormValues, profileSchema } from '@/features/auth/model/profileValidation'
import { type FieldErrors, collectFieldErrors } from '@/shared/lib/formErrors'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/shared/ui/card'
import { Field, FieldError, FieldGroup, FieldLabel } from '@/shared/ui/field'
import { Input } from '@/shared/ui/input'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{
  email: string
  errorMessage: string | null
  initialName: string
  isSaving: boolean
}>()

const emit = defineEmits<{ submit: [values: ProfileFormValues] }>()

const values = reactive({ name: props.initialName })
const errors = shallowRef<FieldErrors>({})

function submit() {
  const result = profileSchema.safeParse(values)

  if (!result.success) {
    errors.value = collectFieldErrors(result.error)
    return
  }

  errors.value = {}
  emit('submit', result.data)
}
</script>

<template>
  <Card>
    <form @submit.prevent="submit">
      <CardHeader>
        <CardTitle>{{ $t('profile.account.title') }}</CardTitle>
        <CardDescription>{{ $t('profile.account.description') }}</CardDescription>
      </CardHeader>

      <CardContent class="flex flex-col gap-4 py-4">
        <FieldGroup>
          <Field :data-invalid="Boolean(errors.name)">
            <FieldLabel for="profile-name">{{ $t('profile.account.name') }}</FieldLabel>
            <Input
              id="profile-name"
              v-model="values.name"
              autocomplete="name"
              :aria-invalid="Boolean(errors.name)"
            />
            <FieldError v-if="errors.name">{{ $t(errors.name) }}</FieldError>
          </Field>

          <Field>
            <FieldLabel for="profile-email">{{ $t('profile.account.email') }}</FieldLabel>
            <Input id="profile-email" :model-value="props.email" readonly disabled />
          </Field>
        </FieldGroup>

        <Alert v-if="props.errorMessage" variant="destructive">
          <AlertDescription>{{ props.errorMessage }}</AlertDescription>
        </Alert>
      </CardContent>

      <CardFooter class="justify-end">
        <Button type="submit" :disabled="props.isSaving">
          <Spinner v-if="props.isSaving" data-icon="inline-start" />
          {{ $t('profile.account.save') }}
        </Button>
      </CardFooter>
    </form>
  </Card>
</template>
