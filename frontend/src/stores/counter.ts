import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

// 示例状态仓库：后续业务 store 按同样方式拆分到 src/stores 下。
export const useCounterStore = defineStore('counter', () => {
  const count = ref(0)
  const doubleCount = computed(() => count.value * 2)

  function increment() {
    count.value++
  }

  function decrement() {
    count.value--
  }

  function reset() {
    count.value = 0
  }

  return { count, doubleCount, increment, decrement, reset }
})
