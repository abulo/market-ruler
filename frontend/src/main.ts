import { createApp } from 'vue'

import App from '@/App.vue'
import router from '@/router'
import '@/assets/theme/light.css';
import '@/assets/theme/dark.css';
import '@/assets/main.css'

import VxeUIBase, { VxeUI } from 'vxe-pc-ui'
import 'vxe-pc-ui/es/style.css'

import VxeUITable from 'vxe-table'
import 'vxe-table/es/style.css'
import pinia from '@/stores'

import zhCN from 'vxe-pc-ui/lib/language/zh-CN' // 简体中文
// import enUS from 'vxe-pc-ui/lib/language/en-US' // 英语(美国)
VxeUI.setI18n('zh-CN', zhCN)
// VxeUI.setI18n('en-US', enUS)
VxeUI.setLanguage('zh-CN')
createApp(App).use(VxeUIBase).use(VxeUITable).use(router).use(pinia).mount('#app')
