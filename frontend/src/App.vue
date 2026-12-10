<script setup lang="ts">
import { RouterView } from 'vue-router'
</script>

<template>
  <nav class="relative z-10 flex justify-center gap-2">
    <RouterLink
      to="/"
      class="rounded-full px-4.5 py-1.5 text-[13px] text-fg no-underline opacity-65 transition hover:opacity-90"
      active-class="bg-white/10 opacity-100"
      >首页</RouterLink
    >
    <RouterLink
      to="/about"
      class="rounded-full px-4.5 py-1.5 text-[13px] text-fg no-underline opacity-65 transition hover:opacity-90"
      active-class="bg-white/10 opacity-100"
      >关于</RouterLink
    >
  </nav>

  <main class="relative z-1 flex flex-1 flex-col">
    <RouterView />
  </main>
</template>