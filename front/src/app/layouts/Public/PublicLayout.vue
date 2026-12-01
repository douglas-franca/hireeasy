<template>
  <div class="min-h-svh bg-muted/30">
    <header class="border-b bg-background">
      <div class="mx-auto flex w-full max-w-6xl items-center px-4 py-4 sm:px-6">
        <span class="text-base font-semibold tracking-tight">{{ $t('publicJobs.brand') }}</span>
      </div>
    </header>

    <main class="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6 sm:py-10">
      <RouterView />
    </main>
  </div>
</template>
