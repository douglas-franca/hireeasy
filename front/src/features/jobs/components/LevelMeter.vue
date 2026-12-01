<script setup lang="ts">
const props = withDefaults(defineProps<{ label: string; level: number; max?: number }>(), { max: 5 })

function stepClass(step: number) {
  if (step <= props.level) return 'bg-primary'

  return 'bg-muted'
}
</script>

<template>
  <div class="flex items-center gap-1" role="img" :aria-label="props.label">
    <span
      v-for="step in props.max"
      :key="step"
      class="h-1.5 w-5 rounded-full"
      :class="stepClass(step)"
    />
  </div>
</template>
