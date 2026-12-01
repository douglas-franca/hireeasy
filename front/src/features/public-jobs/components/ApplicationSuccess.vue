<script setup lang="ts">
import { CheckCircle2Icon } from '@lucide/vue'
</script>

<template>
  <div class="flex flex-col items-center gap-3 py-6 text-center">
    <div class="flex size-12 items-center justify-center rounded-full bg-emerald-100 text-emerald-700">
      <CheckCircle2Icon class="size-6" />
    </div>

    <h2 class="text-lg font-semibold">{{ $t('publicJobs.success.title') }}</h2>

    <p class="text-sm text-muted-foreground">{{ $t('publicJobs.success.description') }}</p>
  </div>
</template>
