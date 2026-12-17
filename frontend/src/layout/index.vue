<template>
  <vxe-layout-container class="h-screen w-screen">
    <div class="h-screen w-screen flex flex-col">
      <div v-if="isMac" class="draggable h-8 w-screen"></div>
      <div class="w-screen pl-2 pr-2 pb-2" :class="isMac ? 'h-[calc(100vh-32px)]' : 'h-screen'">
        <vxe-layout-container vertical>
          <vxe-layout-header>
            <div style="">头部</div>
          </vxe-layout-header>

          <vxe-layout-container>
            <vxe-layout-aside :collapsed="!showLeftAside">
              <div style="">菜单</div>
            </vxe-layout-aside>

            <vxe-layout-container vertical>
              <vxe-layout-body show-backtop :backtop-config="backtopConfig" :loading="loading">
                <vxe-button mode="text" status="error" @click="openLoading">点击加载中</vxe-button>
                <vxe-button mode="text" status="error" @click="toggleLeftAside"
                  >点击展开/收起左侧</vxe-button
                >
                <RouterView />
              </vxe-layout-body>
            </vxe-layout-container>
          </vxe-layout-container>
          <vxe-layout-footer>
            <div style="">底部</div>
          </vxe-layout-footer>
        </vxe-layout-container>
      </div>
    </div>
  </vxe-layout-container>
</template>

<script setup lang="ts">
defineOptions({
  name: 'IndexLayout',
})
import { usePlatform } from '@/utils/platform'
import { reactive, ref } from 'vue'
import { VxeLayoutBodyPropTypes } from 'vxe-pc-ui'
const { isMac } = usePlatform()
const loading = ref(false)
const showLeftAside = ref(true)

const backtopConfig = reactive<VxeLayoutBodyPropTypes.BacktopConfig>({
  circle: true,
  status: 'primary',
})

const toggleLeftAside = () => {
  showLeftAside.value = !showLeftAside.value
}

const openLoading = () => {
  loading.value = true
  setTimeout(() => {
    loading.value = false
  }, 3000)
}
</script>

<style scoped></style>
