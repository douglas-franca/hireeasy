<script setup lang="ts">
import { SparklesIcon } from '@lucide/vue'
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

import { MAXIMUM_BRIEFING_LENGTH, briefingSchema } from '@/features/jobs/model/briefingValidation'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Field, FieldError, FieldLabel } from '@/shared/ui/field'
import { Spinner } from '@/shared/ui/spinner'
import { Textarea } from '@/shared/ui/textarea'

const props = defineProps<{ errorMessage: string | null; hasDraft: boolean; isSuggesting: boolean }>()
const emit = defineEmits<{ suggest: [briefing: string] }>()

const { t } = useI18n()
const briefing = shallowRef('')
const fieldError = shallowRef<string | null>(null)

const buttonLabel = computed(() => {
  if (props.isSuggesting) return t('jobs.suggest.generating')

  if (props.hasDraft) return t('jobs.suggest.regenerate')

  return t('jobs.suggest.submit')
})

const hintKey = computed(() => {
  if (props.isSuggesting) return 'jobs.suggest.slowHint'

  if (props.hasDraft) return 'jobs.suggest.replaceHint'

  return null
})

function submit() {
  const result = briefingSchema.safeParse({ briefing: briefing.value })

  if (!result.success) {
    fieldError.value = result.error.issues[0]?.message ?? null
    return
  }

  fieldError.value = null
  emit('suggest', result.data.briefing)
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle class="flex items-center gap-2">
        <SparklesIcon class="size-4" />
        {{ $t('jobs.suggest.title') }}
      </CardTitle>

      <CardDescription>{{ $t('jobs.suggest.description') }}</CardDescription>
    </CardHeader>

    <CardContent>
      <form class="flex flex-col gap-4" @submit.prevent="submit">
        <Field :data-invalid="Boolean(fieldError)">
          <FieldLabel for="job-briefing">{{ $t('jobs.suggest.briefingLabel') }}</FieldLabel>

          <Textarea
            id="job-briefing"
            v-model="briefing"
            rows="5"
            :disabled="props.isSuggesting"
            :placeholder="$t('jobs.suggest.briefingPlaceholder')"
            :aria-invalid="Boolean(fieldError)"
          />

          <div class="flex items-start justify-between gap-4">
            <FieldError v-if="fieldError">{{ $t(fieldError) }}</FieldError>
            <span v-else />

            <span class="text-xs tabular-nums text-muted-foreground">
              {{ $t('jobs.suggest.counter', { count: briefing.length, max: MAXIMUM_BRIEFING_LENGTH }) }}
            </span>
          </div>
        </Field>

        <Alert v-if="props.errorMessage" variant="destructive">
          <AlertDescription>{{ props.errorMessage }}</AlertDescription>
        </Alert>

        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <p class="text-xs text-muted-foreground">
            <template v-if="hintKey">{{ $t(hintKey) }}</template>
          </p>

          <Button type="submit" data-testid="suggest-submit" :disabled="props.isSuggesting">
            <Spinner v-if="props.isSuggesting" data-icon="inline-start" />
            <SparklesIcon v-else data-icon="inline-start" />
            {{ buttonLabel }}
          </Button>
        </div>
      </form>
    </CardContent>
  </Card>
</template>
