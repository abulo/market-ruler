export interface Menu {
  name?: string
  title?: string
  icon?: string
  routerLink?: {
    name: string
    params?: Record<string, string | number>
    query?: Record<string, string | number>
  }
  linkUrl?: string
  linkTarget?: '_self' | '_blank'
  children?: Menu[]
}

export const navConfigList: Menu[] = [
  { name: 'index', title: '开发指南', icon: 'vxe-icon-home', routerLink: { name: 'index' } },
  { name: 'about', title: '关于我们', icon: 'vxe-icon-github-fill', routerLink: { name: 'about' } },
]
