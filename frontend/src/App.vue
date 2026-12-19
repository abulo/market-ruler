<template>
  <vxe-layout-container class="flex flex-col!" :size="size" :use-scrollbar="scrollbar">
    <RouterView />
    <vxe-loading :model-value="loading"></vxe-loading>
  </vxe-layout-container>
</template>
<script lang="ts" setup>
import { computed } from 'vue'
import { useGlobalStore } from '@/stores/modules'
const globalStore = useGlobalStore()
const size = computed(() => globalStore.size)
const scrollbar = computed(() => globalStore.scrollbar)
const loading = computed(() => globalStore.loading)
</script>
