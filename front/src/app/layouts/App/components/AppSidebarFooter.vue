<script setup lang="ts">
import { ChevronsUpDownIcon, LogOutIcon, UserIcon } from '@lucide/vue'
import { computed } from 'vue'

import { useLogout } from '@/features/auth/composables/useLogout'
import { initialsFromName } from '@/features/auth/model/userPresentation'
import { useAuthStore } from '@/features/auth/stores/auth'
import { Avatar, AvatarFallback } from '@/shared/ui/avatar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/shared/ui/dropdown-menu'
import { SidebarFooter, SidebarMenu, SidebarMenuButton, SidebarMenuItem } from '@/shared/ui/sidebar'

const authStore = useAuthStore()
const logout = useLogout()
const user = computed(() => authStore.user)
const initials = computed(() => initialsFromName(user.value?.name ?? ''))
</script>

<template>
  <SidebarFooter>
    <SidebarMenu>
      <SidebarMenuItem v-if="user">
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <SidebarMenuButton size="lg">
              <Avatar class="size-8">
                <AvatarFallback>{{ initials }}</AvatarFallback>
              </Avatar>

              <div class="grid flex-1 text-left text-sm leading-tight">
                <span class="truncate font-medium">{{ user.name }}</span>
                <span class="truncate text-xs text-muted-foreground">{{ user.email }}</span>
              </div>

              <ChevronsUpDownIcon class="ml-auto" />
            </SidebarMenuButton>
          </DropdownMenuTrigger>

          <DropdownMenuContent side="right" align="end" class="w-60">
            <DropdownMenuLabel class="truncate">{{ user.email }}</DropdownMenuLabel>

            <DropdownMenuSeparator />

            <DropdownMenuGroup>
              <DropdownMenuItem as-child>
                <RouterLink :to="{ name: 'profile' }">
                  <UserIcon />
                  {{ $t('app.user.profile') }}
                </RouterLink>
              </DropdownMenuItem>

              <DropdownMenuItem :disabled="logout.isSigningOut.value" @select="logout.signOut">
                <LogOutIcon />
                {{ $t('app.user.signOut') }}
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </SidebarMenuItem>
    </SidebarMenu>
  </SidebarFooter>
</template>
