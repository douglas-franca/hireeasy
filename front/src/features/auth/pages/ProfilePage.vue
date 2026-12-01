<script setup lang="ts">
import DeleteAccountCard from '@/features/auth/components/DeleteAccountCard.vue'
import ProfileForm from '@/features/auth/components/ProfileForm.vue'
import { useProfileSettings } from '@/features/auth/composables/useProfileSettings'
import { useAuthStore } from '@/features/auth/stores/auth'
import PageHeader from '@/shared/components/PageHeader.vue'

const authStore = useAuthStore()
const settings = useProfileSettings()
const { isSaving, saveError, isDeleting, deleteError } = settings
</script>

<template>
  <div v-if="authStore.user" class="mx-auto flex w-full max-w-2xl flex-col gap-6">
    <PageHeader :title="$t('profile.title')" :description="$t('profile.subtitle')" />

    <ProfileForm
      :email="authStore.user.email"
      :initial-name="authStore.user.name"
      :error-message="saveError"
      :is-saving="isSaving"
      @submit="settings.saveName"
    />

    <DeleteAccountCard
      :error-message="deleteError"
      :is-deleting="isDeleting"
      @confirm="settings.deleteAccount"
    />
  </div>
</template>
