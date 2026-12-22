<template>
  <div class="page-aside">
    <div v-if="showLeft" class="nav-top"></div>
    <vxe-scrollbar
      class="nav-menu"
      view-inner-class-name="nav-menu-inner"
      :y-config="yConfig"
      :x-config="xConfig"
    >
      <vxe-menu v-model="selectNavId" v-bind="menuOptions" accordion collapse-fixed :options="menuTreeList"></vxe-menu>
    </vxe-scrollbar>
  </div>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutAside',
})
import { ref, PropType, reactive } from 'vue'
import {
  VxeMenuProps,
  VxeScrollbarPropTypes,
} from 'vxe-pc-ui'
import { Menu } from '@/interface/menu'
import XEUtils from 'xe-utils'
const props = defineProps({
  navConfigList: {
    type: Array as PropType<Menu[]>,
    default: () => [],
  },
  showLeft: {
    type: Boolean,
    default: false,
  },
})
const selectNavId = ref('index')
const xConfig = reactive<VxeScrollbarPropTypes.XConfig>({
  visible: false,
})
const yConfig = reactive<VxeScrollbarPropTypes.YConfig>({
  autoHide: true,
})

const menuTreeList = ref<Menu[]>([])
menuTreeList.value = XEUtils.clone(props.navConfigList, true)
const menuOptions = reactive<VxeMenuProps>({
  collapseFixed: true,
  expandKeys: [],
  optionProps: {
    name: 'name',
    title: 'title',
    icon: 'icon',
    linkUrl: 'linkUrl',
    linkTarget: 'linkTarget',
    routerLink: 'routerLink'
  }
})
</script>

<style lang="scss">
.layout-aside-inner {
  height: 100%;
  overflow: hidden;
}
.page-aside {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  .nav-top {
    flex-shrink: 0;
    padding: 8px 0;
    text-align: center;
    background-color: var(--vxe-ui-market-layout-background-color);
    box-shadow: inset 0px 12px 8px -8px rgba(0,0,0,.12);
  }
  .nav-menu {
    flex-grow: 1;
    // border-top: 1px solid var(--vxe-ui-market-layout-border-color);
    overflow-x: hidden;
    overflow-y: auto;
  }
  .nav-menu-inner {
    min-height: 100%;
  }
}

.vxe-menu--item-link-title {
  position: relative;
  height: 100%;
  line-height: var(--vxe-ui-menu-current-item-height);
}
</style>
