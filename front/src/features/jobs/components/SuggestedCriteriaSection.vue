<script setup lang="ts">
import { PencilIcon, PlusIcon, Trash2Icon } from '@lucide/vue'
import { computed } from 'vue'

import AddCriterionDialog from '@/features/jobs/components/AddCriterionDialog.vue'
import CriteriaList from '@/features/jobs/components/CriteriaList.vue'
import { type CriterionFormValues } from '@/features/jobs/model/jobValidation'
import { type Criterion } from '@/features/jobs/services/api/jobs.types'
import { Button } from '@/shared/ui/button'

const props = defineProps<{
  criteria: Criterion[]
  editingCriterion: Criterion | null
  isDialogOpen: boolean
}>()

const emit = defineEmits<{
  add: []
  closeDialog: []
  edit: [criterion: Criterion]
  remove: [id: string]
  saveCriterion: [values: CriterionFormValues]
}>()

const hasCriteria = computed(() => props.criteria.length > 0)
const dialogMode = computed(() => (props.editingCriterion ? 'edit' : 'add'))
const dialogValues = computed<CriterionFormValues | undefined>(() => {
  const editing = props.editingCriterion

  if (!editing) return

  return {
    name: editing.name,
    description: editing.description,
    classification: editing.classification,
    importance: editing.importance,
  }
})
</script>

<template>
  <section class="flex flex-col gap-3">
    <div class="flex items-start justify-between gap-4">
      <div class="flex flex-col gap-0.5">
        <h3 class="text-sm font-semibold">{{ $t('jobs.suggest.criteria.title') }}</h3>
        <p class="text-xs text-muted-foreground">{{ $t('jobs.suggest.criteria.description') }}</p>
      </div>

      <Button type="button" variant="outline" size="sm" data-testid="add-criterion" @click="emit('add')">
        <PlusIcon data-icon="inline-start" />
        {{ $t('jobs.suggest.criteria.add') }}
      </Button>
    </div>

    <CriteriaList v-if="hasCriteria" :criteria="props.criteria">
      <template #actions="{ criterion }">
        <div class="flex gap-1">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            data-testid="edit-criterion"
            :aria-label="$t('jobs.suggest.criteria.edit')"
            :title="$t('jobs.suggest.criteria.edit')"
            @click="emit('edit', criterion)"
          >
            <PencilIcon />
          </Button>

          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            data-testid="remove-criterion"
            :aria-label="$t('jobs.suggest.criteria.remove')"
            :title="$t('jobs.suggest.criteria.remove')"
            @click="emit('remove', criterion.id)"
          >
            <Trash2Icon />
          </Button>
        </div>
      </template>
    </CriteriaList>

    <p
      v-else
      class="rounded-xl border border-dashed bg-card px-4 py-6 text-center text-sm text-muted-foreground"
    >
      {{ $t('jobs.suggest.criteria.empty') }}
    </p>

    <AddCriterionDialog
      :is-open="props.isDialogOpen"
      :is-submitting="false"
      :error-message="null"
      :mode="dialogMode"
      :initial-values="dialogValues"
      @close="emit('closeDialog')"
      @submit="emit('saveCriterion', $event)"
    />
  </section>
</template>
