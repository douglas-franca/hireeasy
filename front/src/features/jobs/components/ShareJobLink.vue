<script setup lang="ts">
import { CheckIcon, CopyIcon, ExternalLinkIcon } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'

import { publicJobUrl } from '@/features/jobs/model/jobPresentation'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Input } from '@/shared/ui/input'

const props = defineProps<{ jobId: string }>()

const { t } = useI18n()
const { copy, copied } = useClipboard()
const url = computed(() => publicJobUrl(window.location.origin, props.jobId))

async function copyLink() {
  await copy(url.value)
  toast.success(t('jobs.share.copied'))
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ $t('jobs.share.title') }}</CardTitle>
      <CardDescription>{{ $t('jobs.share.description') }}</CardDescription>
    </CardHeader>

    <CardContent class="flex flex-col gap-3">
      <Input
        :model-value="url"
        readonly
        :aria-label="$t('jobs.share.title')"
        @focus="$event.target.select()"
      />

      <div class="flex gap-2">
        <Button class="flex-1" variant="outline" @click="copyLink">
          <CheckIcon v-if="copied" data-icon="inline-start" />
          <CopyIcon v-else data-icon="inline-start" />
          {{ $t('jobs.share.copy') }}
        </Button>

        <Button class="flex-1" as-child>
          <a :href="url" target="_blank" rel="noopener noreferrer">
            <ExternalLinkIcon data-icon="inline-start" />
            {{ $t('jobs.share.open') }}
          </a>
        </Button>
      </div>
    </CardContent>
  </Card>
</template>
