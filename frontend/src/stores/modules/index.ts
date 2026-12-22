import { defineStore } from 'pinia'
import { GlobalState } from '@/stores/interface'
import {
  VxeUI,
  VxeGlobalThemeName,
  VxeGlobalI18nLocale,
  VxeComponentSizeType,
  VxeComponentIsVScrollbar,
} from 'vxe-pc-ui'

const currTheme = (localStorage.getItem('VXE_THEME') || 'light') as 'light' | 'dark'
const currComponentsSize = (localStorage.getItem('VXE_COMPONENTS_SIZE') ||
  'mini') as VxeComponentSizeType
const componentsVScrollbar = (localStorage.getItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR') !==
  'false') as VxeComponentIsVScrollbar
const currLanguage = (localStorage.getItem('VXE_LANGUAGE') || 'zh-CN') as VxeGlobalI18nLocale
const currPrimaryColor = localStorage.getItem('VXE_PRIMARY_COLOR') || ''
// localStorage 读出来永远 string | null，不能直接 `|| true as boolean`：
// 折叠后存的是字符串 'false'，它是 truthy，刷新后会被当成"展开"，看起来就像设置没保存。
const asideRaw = localStorage.getItem('VXE_ASIDE_ENABLE')
// 只有明确存过 'false' 才算折叠，其余（没存过 / 'true' / 脏数据）一律按展开处理
const currAsideEnable = asideRaw === null ? true : asideRaw !== 'false'

VxeUI.setLanguage(currLanguage)
setTimeout(() => {
  VxeUI.setTheme(currTheme)
})

const updatePrimaryColor = (color: string) => {
  if (color) {
    document.documentElement.style.setProperty('--vxe-ui-font-primary-color', color)
    document.documentElement.style.setProperty(
      '--vxe-ui-font-primary-tinge-color',
      VxeUI.color.lighten(color, 28),
    )
    document.documentElement.style.setProperty(
      '--vxe-ui-font-primary-lighten-color',
      VxeUI.color.lighten(color, 6),
    )
    document.documentElement.style.setProperty(
      '--vxe-ui-font-primary-darken-color',
      VxeUI.color.darken(color, 12),
    )
    document.documentElement.style.setProperty(
      '--vxe-ui-font-primary-disabled-color',
      VxeUI.color.lighten(color, 15),
    )
  } else {
    document.documentElement.style.removeProperty('--vxe-ui-font-primary-color')
    document.documentElement.style.removeProperty('--vxe-ui-font-primary-tinge-color')
    document.documentElement.style.removeProperty('--vxe-ui-font-primary-lighten-color')
    document.documentElement.style.removeProperty('--vxe-ui-font-primary-darken-color')
    document.documentElement.style.removeProperty('--vxe-ui-font-primary-disabled-color')
  }
}

if (currPrimaryColor) {
  updatePrimaryColor(currPrimaryColor)
}

/**
 * 不要写 defineStore<'global', GlobalState>：
 * 显式只给前两个类型参数时，后两个（Getters / Actions）会退回默认值 {}，
 * 得到的类型是 Store<'global', GlobalState, {}, {}>，store 上所有 action 都不可见
 * （表现为 globalStore.setPrimaryColor 报 “Property does not exist”）。
 * 交给推断即可：S 来自 state，G 来自 getters，A 来自 actions。
 */
export const useGlobalStore = defineStore('global', {
  // 修改默认值之后，需清除 localStorage 数据
  state: (): GlobalState => ({
    // 当前系统语言
    language: currLanguage,
    // 当前页面组件大小
    size: currComponentsSize,
    // 当前主题
    theme: currTheme,
    // 当前页面是否加载中
    loading: false,
    // 当前页面是否显示滚动条
    scrollbar: componentsVScrollbar,
    // 主题颜色
    primaryColor: currPrimaryColor,
    // asideEnable
    asideEnable: currAsideEnable,
  }),
  actions: {
    // vxe 的 VxeGlobalThemeName 是 null | '' | 'default' | 'light' | 'dark'，
    // 比本 store 的 'light' | 'dark' 宽；这里统一收敛再落库，保证 state / localStorage 里不出现空值
    setTheme(name: VxeGlobalThemeName) {
      const theme: 'light' | 'dark' = name === 'dark' ? 'dark' : 'light'
      this.theme = theme
      VxeUI.setTheme(theme)
      localStorage.setItem('VXE_THEME', theme)
    },
    setSize(size: VxeComponentSizeType) {
      this.size = size || 'mini'
      // VxeComponentSizeType 含 null，localStorage 只收 string，必须兜底
      localStorage.setItem('VXE_COMPONENTS_SIZE', size || 'mini')
    },
    setScrollbar(isScrollbar: VxeComponentIsVScrollbar) {
      this.scrollbar = isScrollbar
      localStorage.setItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR', isScrollbar ? 'true' : 'false')
      // 不再 location.reload()：layout/index.vue 把 store.scrollbar 绑到
      // <vxe-layout-aside/body :use-scrollbar>，vxe 内部走 computed + v-if 原地切换，
      // 整页刷新会把滚动位置、aside 折叠态、路由动画全部丢掉，体验很差
    },
    setLanguage(language: VxeGlobalI18nLocale) {
      this.language = language || 'zh-CN'
      VxeUI.setLanguage(language)
      localStorage.setItem('VXE_LANGUAGE', language)
    },
    setPrimaryColor(color: string) {
      updatePrimaryColor(color)
      this.primaryColor = color
      localStorage.setItem('VXE_PRIMARY_COLOR', color)
    },
    setAsideEnable(enable: boolean) {
      this.asideEnable = enable
      // 显式写成 'true' / 'false'，与上面的读取口径一一对应
      localStorage.setItem('VXE_ASIDE_ENABLE', String(enable))
    },
  },
})
