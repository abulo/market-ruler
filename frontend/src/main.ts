/**
 * 前端入口：创建 Vue 应用实例并挂载到 `#app`。
 *
 * 挂载点定义在 `frontend/index.html`，Wails 窗口加载根路径时由内嵌静态服务返回该页面。
 * 这里刻意不引入路由与状态管理等额外引导逻辑，保持启动链路最短。
 */
import { createApp } from 'vue'
import App from '@/App.vue'

createApp(App).mount('#app')
