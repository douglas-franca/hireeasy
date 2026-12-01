<script setup lang="ts">
import { shallowRef } from 'vue'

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

const props = defineProps<{ errorMessage: string | null; isDeleting: boolean }>()
const emit = defineEmits<{ confirm: [] }>()

const isConfirmOpen = shallowRef(false)

function confirmDeletion() {
  isConfirmOpen.value = false
  emit('confirm')
}
</script>

<template>
  <Card class="border-destructive/30">
    <CardHeader>
      <CardTitle>{{ $t('profile.danger.title') }}</CardTitle>
      <CardDescription>{{ $t('profile.danger.description') }}</CardDescription>
    </CardHeader>

    <CardContent class="flex flex-col gap-4">
      <Alert v-if="props.errorMessage" variant="destructive">
        <AlertDescription>{{ props.errorMessage }}</AlertDescription>
      </Alert>

      <Button
        variant="destructive"
        class="self-start"
        :disabled="props.isDeleting"
        @click="isConfirmOpen = true"
      >
        <Spinner v-if="props.isDeleting" data-icon="inline-start" />
        {{ $t('profile.danger.action') }}
      </Button>
    </CardContent>
  </Card>

  <Dialog v-model:open="isConfirmOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>{{ $t('profile.danger.confirmTitle') }}</DialogTitle>
        <DialogDescription>{{ $t('profile.danger.confirmDescription') }}</DialogDescription>
      </DialogHeader>

      <DialogFooter>
        <Button variant="outline" @click="isConfirmOpen = false">{{
          $t('profile.danger.cancel')
        }}</Button>
        <Button variant="destructive" @click="confirmDeletion">{{
          $t('profile.danger.confirm')
        }}</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
