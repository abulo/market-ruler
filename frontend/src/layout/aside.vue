<template>
  <div class="page-aside">
    <div v-if="showLeft" class="nav-top"></div>
    <vxe-scrollbar
      class="nav-menu"
      view-inner-class-name="nav-menu-inner"
      :y-config="yConfig"
      :x-config="xConfig"
    >
      <vxe-menu
        v-model="selectNavId"
        v-bind="menuOptions"
        collapse-fixed
        :collapsed="!showLeft"
        :options="menuTreeList"
      ></vxe-menu>
    </vxe-scrollbar>
  </div>
</template>

<script setup lang="ts">
defineOptions({
  name: 'LayoutAside',
})
import { ref, watch, PropType, reactive } from 'vue'
import { useRoute } from 'vue-router'
import { VxeMenuProps, VxeScrollbarPropTypes } from 'vxe-pc-ui'
import { Menu } from '@/interface/menu'
import XEUtils from 'xe-utils'
const route = useRoute()
// const router = useRouter()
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
const selectNavId = ref()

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
    routerLink: 'routerLink',
  },
})

const updateExpand = () => {
  const routeName = route.name
  const rest = XEUtils.findTree(
    menuTreeList.value,
    (item) => {
      const { routerLink } = item
      if (!routerLink) {
        return false
      }
      if (routerLink.name === routeName) {
        return true
      }
      return false
    },
    { children: 'children' },
  )
  if (rest) {
    selectNavId.value = rest.item.name
  }
}

watch(route, () => {
  updateExpand()
})

updateExpand()
</script>

<style lang="scss">
/* collapse-fixed 的悬浮浮层有两处高度问题：
   1. vxe 用「菜单父元素的 clientHeight」当浮层高度；菜单在 vxe-scrollbar 里时，
      父元素是滚动内容层，高度等于内容高度（实测 2344px），浮层就跟着撑高，
      永远没有可滚动区。这里改成 top 由 vxe 算好、高度由 top~视口底部决定。
   2. 浮层里放滚动容器的是 column flex 子项，vxe 只给了 flex-grow:1 没给
      min-height:0，子项默认 min-height:auto 会被内容撑开，同样滚不动。 */
.vxe-menu--collapse-wrapper {
  height: auto !important;
  bottom: 0;
  & > .vxe-menu--scrollbar-body,
  & > .vxe-menu--body {
    min-height: 0;
  }
}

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
    box-shadow: inset 0px 12px 8px -8px rgba(0, 0, 0, 0.12);
  }
  .nav-menu {
    flex-grow: 1;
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
