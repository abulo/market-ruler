import { defineStore } from 'pinia'
import { GlobalState } from '@/stores/interface'
import {
  VxeUI,
  VxeGlobalI18nLocale,
  VxeComponentSizeType,
  VxeComponentIsVScrollbar,
} from 'vxe-pc-ui'

const currTheme = (localStorage.getItem('VXE_THEME') || 'light') as 'dark' | 'light'
const currComponentsSize = (localStorage.getItem('VXE_COMPONENTS_SIZE') ||
  '') as VxeComponentSizeType
const componentsVScrollbar = (localStorage.getItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR') !==
  'false') as VxeComponentIsVScrollbar
const currLanguage = (localStorage.getItem('VXE_LANGUAGE') || 'zh-CN') as VxeGlobalI18nLocale

VxeUI.setLanguage(currLanguage)
setTimeout(() => {
  VxeUI.setTheme(currTheme)
})

export const useGlobalStore = defineStore<'global', GlobalState>('global', {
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
  }),
  actions: {
    setTheme(name: 'dark' | 'light') {
      this.theme = name || 'light'
      VxeUI.setTheme(name)
      localStorage.setItem('VXE_THEME', name)
    },
    setComponentsSize(size: VxeComponentSizeType) {
      this.size = size
      localStorage.setItem('VXE_COMPONENTS_SIZE', size || '')
    },
    setComponentsVScrollbar(isScrollbar: VxeComponentIsVScrollbar) {
      this.scrollbar = isScrollbar
      localStorage.setItem('VXE_COMPONENTS_VIRTUAL_SCROLLBAR', isScrollbar ? 'true' : 'false')
      location.reload()
    },
    setLanguage(language: VxeGlobalI18nLocale) {
      this.language = language || 'zh-CN'
      VxeUI.setLanguage(language)
      localStorage.setItem('VXE_LANGUAGE', language)
    },
  }
})
