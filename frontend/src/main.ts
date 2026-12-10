import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from '@/App.vue'
import router from '@/router'
import '@/assets/main.css'

import VxeUIBase from 'vxe-pc-ui'
import 'vxe-pc-ui/es/style.css'

import  VxeUITable, { VxeUI } from 'vxe-table'
import 'vxe-table/es/style.css'

VxeUI.setTheme('dark')
VxeUI.setLanguage('zh-CN')

createApp(App).use(VxeUIBase).use(VxeUITable).use(createPinia()).use(router).mount('#app')
