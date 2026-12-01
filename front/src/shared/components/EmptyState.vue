<script setup lang="ts">
const props = defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div
    class="flex flex-col items-center gap-3 rounded-xl border border-dashed bg-card px-6 py-14 text-center"
  >
    <div
      v-if="$slots.icon"
      class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground"
    >
      <slot name="icon" />
    </div>

    <div class="flex flex-col gap-1">
      <h2 class="text-base font-medium">{{ props.title }}</h2>

      <p v-if="props.description" class="max-w-sm text-sm text-muted-foreground">
        {{ props.description }}
      </p>
    </div>

    <div v-if="$slots.actions" class="mt-2 flex items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
