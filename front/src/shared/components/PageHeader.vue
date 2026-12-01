<script setup lang="ts">
const props = defineProps<{ title: string; description?: string }>()
</script>

<template>
  <header class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
    <div class="flex min-w-0 flex-col gap-1">
      <h1 class="truncate text-2xl font-semibold tracking-tight">{{ props.title }}</h1>

      <p v-if="props.description" class="text-sm text-muted-foreground">{{ props.description }}</p>
    </div>

    <div v-if="$slots.actions" class="flex shrink-0 items-center gap-2">
      <slot name="actions" />
    </div>
  </header>
</template>
