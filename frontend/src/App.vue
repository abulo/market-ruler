<script setup lang="ts">
import { RouterView } from 'vue-router'
</script>

<template>
  <!-- 背景层：桌面/移动两套渐变，固定铺满视口 -->
  <div
    aria-hidden="true"
    class="pointer-events-none fixed inset-0 -z-10 bg-[url(/bg-desktop.jpg)] bg-cover bg-center max-sm:bg-[url(/bg-mobile.jpg)]"
  >
    <div
      class="absolute inset-0 bg-[linear-gradient(90deg,rgba(6,7,15,0.94)_0%,rgba(6,7,15,0.78)_32%,rgba(6,7,15,0.42)_64%,rgba(6,7,15,0.3)_100%)] max-sm:hidden"
    ></div>
    <div
      class="absolute inset-0 bg-[linear-gradient(0deg,rgba(6,7,15,0.7)_0%,rgba(6,7,15,0.1)_45%)] max-sm:hidden"
    ></div>
    <div
      class="absolute inset-0 hidden bg-[linear-gradient(0deg,rgba(6,7,15,0.92)_0%,rgba(6,7,15,0.55)_40%,rgba(6,7,15,0.45)_100%)] max-sm:block"
    ></div>
  </div>

  <nav class="relative z-10 flex justify-center gap-2 py-2.5">
    <RouterLink
      to="/"
      class="rounded-full px-[18px] py-1.5 text-[13px] text-fg no-underline opacity-65 transition hover:opacity-90"
      active-class="bg-white/10 opacity-100"
      >首页</RouterLink
    >
    <RouterLink
      to="/about"
      class="rounded-full px-[18px] py-1.5 text-[13px] text-fg no-underline opacity-65 transition hover:opacity-90"
      active-class="bg-white/10 opacity-100"
      >关于</RouterLink
    >
  </nav>

  <main class="relative z-[1] flex flex-1 flex-col">
    <RouterView />
  </main>
</template>
