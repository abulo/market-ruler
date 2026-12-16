<template>
  <vxe-layout-container :size="size" :use-scrollbar="scrollbar">
    <RouterView />
    <vxe-loading :model-value="loading"></vxe-loading>
  </vxe-layout-container>
  <!-- <vxe-layout-container class="h-screen w-screen">
    <div class="h-screen w-screen flex flex-col">
      <div v-if="isMac" class="draggable h-8 w-screen"></div>
      <div class="w-screen pl-2 pr-2 pb-2" :class="isMac ? 'h-[calc(100vh-32px)]' : 'h-screen'">
        <vxe-layout-container vertical>
          <vxe-layout-header>
            <div style="height: 50px">头部</div>
          </vxe-layout-header>

          <vxe-layout-container>
            <vxe-layout-aside :collapsed="!showLeftAside">
              <div style="height: 400px">菜单</div>
              <div style="height: 400px">菜单</div>
            </vxe-layout-aside>

            <vxe-layout-container vertical>
              <vxe-layout-body
                class="bg3"
                show-backtop
                :backtop-config="backtopConfig"
                :loading="loading"
              >
                <vxe-button mode="text" status="error" @click="openLoading">点击加载中</vxe-button>
                <vxe-button mode="text" status="error" @click="toggleLeftAside"
                  >点击展开/收起左侧</vxe-button
                >
                <div style="height: 400px; width: 3000px">内容</div>
                <div style="height: 400px; width: 3000px">内容</div>
              </vxe-layout-body>
            </vxe-layout-container>
          </vxe-layout-container>

          <vxe-layout-footer class="bg4">
            <div style="height: 30px">底部</div>
          </vxe-layout-footer>
        </vxe-layout-container>
      </div>
    </div>
  </vxe-layout-container> -->
</template>
<script lang="ts" setup>
import { computed } from 'vue'
import { useGlobalStore } from '@/stores/modules'
const globalStore = useGlobalStore()
// const language = computed(() => globalStore.language)
const size = computed(() => globalStore.size)
const scrollbar = computed(() => globalStore.scrollbar)
const loading = computed(() => globalStore.loading)

// VxeUI.setLanguage(language.value)
// VxeUI.setTheme(theme.value)
// import { usePlatform } from '@/utils/platform'
// const { isMac } = usePlatform()
// import { reactive, ref } from 'vue'
// import { VxeLayoutBodyPropTypes } from 'vxe-pc-ui'

// const loading = ref(false)
// const showLeftAside = ref(true)

// const backtopConfig = reactive<VxeLayoutBodyPropTypes.BacktopConfig>({
//   circle: true,
//   status: 'primary',
// })

// const toggleLeftAside = () => {
//   showLeftAside.value = !showLeftAside.value
// }

// const openLoading = () => {
//   loading.value = true
//   setTimeout(() => {
//     loading.value = false
//   }, 3000)
// }
</script>
