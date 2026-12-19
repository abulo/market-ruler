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
  '') as VxeComponentSizeType
const componentsVScrollbar = (localStorage.getItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR') !==
  'false') as VxeComponentIsVScrollbar
const currLanguage = (localStorage.getItem('VXE_LANGUAGE') || 'zh-CN') as VxeGlobalI18nLocale
const currPrimaryColor = localStorage.getItem('VXE_PRIMARY_COLOR') || ''
const currAsideEnable = localStorage.getItem('VXE_ASIDE_ENABLE') || true as boolean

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
      this.size = size || ''
      // VxeComponentSizeType 含 null，localStorage 只收 string，必须兜底
      localStorage.setItem('VXE_COMPONENTS_SIZE', size || '')
    },
    setScrollbar(isScrollbar: VxeComponentIsVScrollbar) {
      this.scrollbar = isScrollbar
      localStorage.setItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR', isScrollbar ? 'true' : 'false')
      location.reload()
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
      localStorage.setItem('VXE_ASIDE_ENABLE', enable)
    },
  },
})
