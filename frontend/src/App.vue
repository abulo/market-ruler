<template>
  <div class="draggable mac:h-8"></div>
  <div>
    <vxe-layout-container vertical>
      <vxe-layout-header class="draggable">
        <div>
          <nav class="relative z-10 flex justify-center gap-2 draggable">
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
        </div>
      </vxe-layout-header>
      <vxe-layout-container>
        <vxe-layout-aside :collapsed="!showLeftAside">
          <div>菜单</div>
        </vxe-layout-aside>
        <vxe-layout-container vertical>
          <vxe-layout-body show-backtop :backtop-config="backtopConfig">
            <vxe-button mode="text" status="error" @click="toggleLeftAside">点击展开/收起左侧</vxe-button>
            <RouterView />
          </vxe-layout-body>

        </vxe-layout-container>
      </vxe-layout-container>
      <vxe-layout-footer class="bg-red">
            <div>底部</div>
          </vxe-layout-footer>
    </vxe-layout-container>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive } from 'vue'
import { VxeLayoutBodyPropTypes } from 'vxe-pc-ui'
import { RouterView } from 'vue-router'
const showLeftAside = ref(true)

const backtopConfig = reactive<VxeLayoutBodyPropTypes.BacktopConfig>({
  circle: true,
  status: 'success'
})

const toggleLeftAside = () => {
  showLeftAside.value = !showLeftAside.value
}
</script>