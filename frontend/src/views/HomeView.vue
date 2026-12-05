<script setup lang="ts">
import HelloWorld from '@/components/HelloWorld.vue'
import { useCounterStore } from '@/stores/counter'

const counter = useCounterStore()
</script>

<template>
  <div class="flex flex-1 flex-col">
    <HelloWorld>
      <section
        class="mt-6 w-full self-start rounded-[14px] border border-white/10 bg-white/4 p-4 text-fg backdrop-blur-sm"
      >
        <h2 class="m-0 mb-2 text-[15px] font-semibold tracking-[0.02em]">Pinia 状态示例</h2>
        <p class="m-0 mb-2.5 text-[13.5px] opacity-85">
          count = <strong>{{ counter.count }}</strong> ｜ double =
          <strong>{{ counter.doubleCount }}</strong>
        </p>
        <div class="flex gap-2.5">
          <button
            type="button"
            class="cursor-pointer rounded-lg border border-white/20 bg-white/8 px-3.5 py-1 text-[13px] text-inherit transition-colors hover:bg-white/15"
            @click="counter.decrement()"
          >
            -1
          </button>
          <button
            type="button"
            class="cursor-pointer rounded-lg border border-white/20 bg-white/8 px-3.5 py-1 text-[13px] text-inherit transition-colors hover:bg-white/15"
            @click="counter.increment()"
          >
            +1
          </button>
          <button
            type="button"
            class="cursor-pointer rounded-lg border border-white/20 bg-white/8 px-3.5 py-1 text-[13px] text-inherit transition-colors hover:bg-white/15"
            @click="counter.reset()"
          >
            重置
          </button>
        </div>
      </section>
    </HelloWorld>
  </div>
</template>
