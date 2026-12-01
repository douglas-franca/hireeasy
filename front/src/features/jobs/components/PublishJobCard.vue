<script setup lang="ts">
import { CheckCircle2Icon, CircleIcon, RocketIcon } from '@lucide/vue'
import { computed, shallowRef } from 'vue'

import { canPublishJob } from '@/features/jobs/model/jobPresentation'
import { type JobDetail } from '@/features/jobs/services/api/jobs.types'
import { Alert, AlertDescription } from '@/shared/ui/alert'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/shared/ui/dialog'
import { Spinner } from '@/shared/ui/spinner'

const props = defineProps<{ errorMessage: string | null; isPublishing: boolean; job: JobDetail }>()
const emit = defineEmits<{ publish: [] }>()

const isConfirmOpen = shallowRef(false)
const canPublish = computed(() => canPublishJob(props.job))
const hasCriteria = computed(() => props.job.criteria.length > 0)

function confirmPublish() {
  isConfirmOpen.value = false
  emit('publish')
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ $t('jobs.publish.title') }}</CardTitle>
      <CardDescription>{{ $t('jobs.publish.description') }}</CardDescription>
    </CardHeader>

    <CardContent class="flex flex-col gap-4">
      <div class="flex flex-col gap-2">
        <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">
          {{ $t('jobs.publish.checklistTitle') }}
        </p>

        <div class="flex items-center gap-2 text-sm">
          <CheckCircle2Icon v-if="hasCriteria" class="size-4 text-emerald-600" />
          <CircleIcon v-else class="size-4 text-muted-foreground" />
          <span>{{ $t('jobs.publish.checklistCriteria') }}</span>
        </div>
      </div>

      <Alert v-if="props.errorMessage" variant="destructive">
        <AlertDescription>{{ props.errorMessage }}</AlertDescription>
      </Alert>

      <Button :disabled="!canPublish || props.isPublishing" @click="isConfirmOpen = true">
        <Spinner v-if="props.isPublishing" data-icon="inline-start" />
        <RocketIcon v-else data-icon="inline-start" />
        {{ $t('jobs.publish.action') }}
      </Button>
    </CardContent>
  </Card>

  <Dialog v-model:open="isConfirmOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ $t('jobs.publish.confirmTitle') }}</DialogTitle>
        <DialogDescription>{{ $t('jobs.publish.confirmDescription') }}</DialogDescription>
      </DialogHeader>

      <DialogFooter>
        <Button variant="outline" @click="isConfirmOpen = false">{{ $t('jobs.publish.cancel') }}</Button>
        <Button @click="confirmPublish">{{ $t('jobs.publish.confirm') }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
