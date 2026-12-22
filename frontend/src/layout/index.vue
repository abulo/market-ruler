<template>
  <div v-if="isMac" class="flex draggable h-9 w-screen app-top"></div>
  <vxe-layout-container :class="['app-container', pageName]" vertical>
    <vxe-layout-header class="draggable">
      <LayoutHeader />
    </vxe-layout-header>

    <vxe-layout-container>
      <vxe-layout-aside
        class="layout-aside"
        :width="asideWidth"
        :collapsed="!showLeft"
        :use-scrollbar="showScrollbar"
        :scrollbar-config="scrollbarConfig"
      >
        <LayoutAside :nav-config-list="navConfigList" :show-left="showLeft" />
      </vxe-layout-aside>

      <vxe-layout-container class="layout-content-container page-container" vertical>
        <vxe-layout-body
          class="layout-body"
          show-backtop
          :use-scrollbar="showScrollbar"
          :backtop-config="backtopConfig"
        >
          <div class="body-view">
            <router-view />
          </div>
        </vxe-layout-body>
        <div v-if="showOperBtn" class="oper-wrapper">
          <div class="oper-btn" @click="setAside(!showLeft)">
            <i :class="showLeft ? 'vxe-icon-arrow-left' : 'vxe-icon-arrow-right'"></i>
          </div>
        </div>

        <vxe-layout-footer class="layout-footer">
          <LayoutFooter />
        </vxe-layout-footer>
      </vxe-layout-container>
    </vxe-layout-container>
    <!-- <vxe-layout-footer class="layout-footer">
          <LayoutFooter />
        </vxe-layout-footer> -->
  </vxe-layout-container>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutIndex',
})
import { ref, computed, reactive, onMounted, onBeforeUnmount } from 'vue'
import { VxeLayoutBodyPropTypes } from 'vxe-pc-ui'
import { useRoute } from 'vue-router'
import XEUtils from 'xe-utils'
import LayoutHeader from './header.vue'
import LayoutAside from './aside.vue'
import LayoutFooter from './footer.vue'
import { usePlatform } from '@/utils/platform'
import { useGlobalStore } from '@/stores/modules'
import { navConfigList } from '@/interface/menu'
const globalStore = useGlobalStore()
const { isMac } = usePlatform()
// 侧栏宽度按窗口宽度分档：>2000→500，>1600→400，<1000→300，其余 360
const getAsideWidth = (width: number) => {
  if (width > 2000) return 250
  if (width > 1600) return 200
  if (width < 1000) return 150
  return 180
}
const asideWidth = ref(getAsideWidth(window.innerWidth))
const route = useRoute()
// const showLeft = ref(true)
const showLeft = computed(() => globalStore.asideEnable)
// 是否启用 vxe 自定义虚拟滚动条：直接绑定 store，切换时组件会原地重渲染，
// 不再需要 location.reload() 整页刷新
const showScrollbar = computed(() => !!globalStore.scrollbar)
const setAside = (enable: boolean) => {
  globalStore.setAsideEnable(enable)
}
// 窗口尺寸变化时重算侧栏宽度。拖拽窗口会连续触发 resize，
// 用 120ms 防抖避免每一帧都改 aside 宽度（aside 折叠动画会被打断）
let resizeTimer: number | undefined
const handleResize = () => {
  window.clearTimeout(resizeTimer)
  resizeTimer = window.setTimeout(() => {
    asideWidth.value = getAsideWidth(window.innerWidth)
  }, 120)
}
onMounted(() => {
  window.addEventListener('resize', handleResize)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  window.clearTimeout(resizeTimer)
})

const backtopConfig = reactive<VxeLayoutBodyPropTypes.BacktopConfig>({
  position: 'fixed',
  circle: true,
})

const scrollbarConfig = reactive<VxeLayoutBodyPropTypes.ScrollbarConfig>({
  viewInnerClassName: 'layout-aside-inner',
})

const pageName = computed(() => {
  return route ? XEUtils.kebabCase(`${String(route.name)}`) : ''
})

const showOperBtn = computed(() => {
  return true
})
</script>

<style lang="scss">
.app-top {
  border-bottom: 1px solid var(--vxe-ui-market-layout-border-color);
}
.app-container {
  .layout-content-container {
    position: relative;
    box-shadow: inset 0 4px 8px rgba(0, 0, 0, 0.12);
  }
  .layout-body {
    /* 占满右侧内容容器的剩余空间：vxe 只给了 flex-grow:1，
       一旦祖先拿不到确定高度，body 就会塌成内容高度（底部露出空白/异色块） */
    flex: 1 1 auto;
    width: 100%;
    height: 100%;
    min-height: 0;

    .vxe-layout-body--inner,
    .vxe-layout-body--scrollbar-inner {
      position: relative;
      /* 内容不足一屏时也让滚动区撑满，页面背景才铺到底 */
      min-height: 100%;
      padding: 16px;
    }
  }
  .oper-wrapper {
    position: absolute;
    top: 46vh;
    left: 0.2em;
    width: var(--vxe-ui-splitter-handle-bar-horizontal-action-btn-width);
    font-size: 14px;
    z-index: 33;
    .oper-btn {
      display: flex;
      flex-direction: row;
      align-items: center;
      justify-content: center;
      height: var(--vxe-ui-splitter-handle-bar-horizontal-action-btn-height);
      width: 100%;
      border-radius: 4px;
      background-color: var(--vxe-ui-splitter-handle-button-background-color);
      pointer-events: all;
      cursor: pointer;
      user-select: none;
      transition: all 0.1s ease-in-out;
      &:hover {
        color: #ffffff;
        background-color: var(--vxe-ui-font-primary-color);
      }
      &:active {
        transform: scale(0.9);
      }
      i {
        font-size: 0.5em;
      }
    }
  }
}
</style>
