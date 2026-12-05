<script setup lang="ts">
const items = [
  { name: 'Vue 3', desc: '组合式 API + <script setup>' },
  { name: 'Vue Router', desc: 'Hash 模式路由，适配 Wails 桌面端' },
  { name: 'Pinia', desc: '组合式 Store，类型推导完整' },
  { name: 'Vite', desc: '开发热更新与生产打包' },
  { name: 'Wails3', desc: 'Go 后端与前端 bindings 通信' },
]
</script>

<template>
  <div class="flex w-full flex-1 flex-col items-center px-6 py-16 text-fg">
    <h1 class="m-0 text-[28px] font-semibold">关于本项目</h1>
    <p class="mt-2 mb-8 text-sm opacity-70">Wails3 + Vue3 + TypeScript 桌面应用骨架</p>

    <ul class="m-0 flex w-full max-w-[560px] list-none flex-col gap-2.5 p-0">
      <li
        v-for="item in items"
        :key="item.name"
        class="flex items-baseline gap-3 rounded-[10px] border border-white/10 bg-white/4 px-4 py-3"
      >
        <span class="min-w-24 text-sm font-semibold">{{ item.name }}</span>
        <span class="text-[13px] opacity-75">{{ item.desc }}</span>
      </li>
    </ul>
  </div>
</template>
