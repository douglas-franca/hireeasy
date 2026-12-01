<script setup lang="ts">
import { PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'

const items = defineModel<string[]>({ required: true })

function updateItem(index: number, value: string | number) {
  items.value = items.value.map((item, itemIndex) => (itemIndex === index ? String(value) : item))
}

function addItem() {
  items.value = [...items.value, '']
}

function removeItem(index: number) {
  items.value = items.value.filter((_, itemIndex) => itemIndex !== index)
}
</script>

<template>
  <div class="flex flex-col gap-2">
    <div v-for="(item, index) in items" :key="index" class="flex items-center gap-2">
      <Input
        :data-testid="`responsibility-${index}`"
        :model-value="item"
        :placeholder="$t('jobs.form.responsibilityPlaceholder')"
        @update:model-value="updateItem(index, $event)"
      />

      <Button
        type="button"
        variant="ghost"
        size="icon"
        :data-testid="`remove-responsibility-${index}`"
        :aria-label="$t('jobs.form.removeResponsibility')"
        @click="removeItem(index)"
      >
        <XIcon />
      </Button>
    </div>

    <Button
      type="button"
      variant="outline"
      size="sm"
      class="self-start"
      data-testid="add-responsibility"
      @click="addItem"
    >
      <PlusIcon data-icon="inline-start" />
      {{ $t('jobs.form.addResponsibility') }}
    </Button>
  </div>
</template>
