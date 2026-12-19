import {
  VxeGlobalI18nLocale,
  VxeComponentSizeType,
  VxeGlobalThemeName,
  VxeComponentIsVScrollbar,
} from 'vxe-pc-ui'

/**
 * 必须用 type 而不是 interface：
 * pinia 的 defineStore 重载要求 S extends StateTree（Record<PropertyKey, any>），
 * interface 不具备隐式索引签名，匹配不上 overload 1，TS 会退回到 setup store 那个重载，
 * 于是报 “'state' does not exist in type '(helpers) => GlobalState'”。
 * type 别名有隐式索引签名，才能正常匹配。
 */
export type GlobalState = {
  language: VxeGlobalI18nLocale
  size: VxeComponentSizeType
  theme: VxeGlobalThemeName
  loading: boolean
  scrollbar: VxeComponentIsVScrollbar
  primaryColor: string | ''
  asideEnable: boolean
}
