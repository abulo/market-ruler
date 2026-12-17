import { createRouter, createWebHashHistory, RouteRecordRaw } from 'vue-router'

import IndexLayout from '@/layout/index.vue'
import HomeView from '@/views/HomeView.vue'

/**
 * 路由约定
 * 1. 业务页面一律挂在 IndexLayout 下做子路由：布局（菜单/头部/底部/拖拽条）只写一次，
 *    App.vue 只负责最外层主题容器。
 * 2. 子路由用相对路径（'' / 'about'），最终地址由父级拼接，不会出现双斜杠。
 * 3. 非首屏页面用函数式 import 做路由级分包，首屏只加载布局 + 首页。
 * 4. Wails 桌面端从本地资源加载页面，必须用 hash 模式，否则刷新/深链接会 404。
 */
const routes: Array<RouteRecordRaw> = [
  {
    path: '/',
    name: 'indexLayout',
    component: IndexLayout,
    children: [
      {
        // 空路径表示父级本身，即 '/'
        path: '',
        name: 'index',
        component: HomeView,
        meta: { title: '首页' },
      },
      {
        path: 'about',
        name: 'about',
        component: () => import('@/views/AboutView.vue'),
        meta: { title: '关于' },
      },
    ],
  },
  // 未匹配地址回首页，避免桌面端出现空白页
  { path: '/:pathMatch(.*)*', redirect: { name: 'index' } },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
  // 切页回到顶部，长列表页面必需
  scrollBehavior: () => ({ top: 0 }),
})

// document.title 跟随 meta.title（Wails 窗口标题由 Go 侧决定，这里只影响 DevTools / 多窗口辨识）
// router.afterEach((to) => {
//   const title = to.meta?.title
//   if (typeof title === 'string' && title) {
//     document.title = `${title} · Market Ruler`
//   }
// })

export default router
