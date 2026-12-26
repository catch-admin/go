import type { AppRouteRecord } from '@/types/router'
import { RoutesAlias } from '@/router/routesAlias'

const consolePath = '/dashboard/console'

export default [
  {
    path: RoutesAlias.Login,
    name: 'Login',
    component: '/plugins/admin/login',
    meta: { title: 'menus.login.title', isHideTab: true, isPublic: true }
  },
  {
    name: 'Dashboard',
    path: '/dashboard',
    component: RoutesAlias.Layout,
    redirect: consolePath,
    meta: { title: 'menus.dashboard.title', icon: 'ri:pie-chart-line' },
    children: [
      {
        path: consolePath,
        name: 'Console',
        component: '/plugins/admin/dashboard',
        meta: { title: 'menus.dashboard.console', keepAlive: false, fixedTab: true }
      }
    ]
  },
  {
    path: '/system/user-center',
    name: 'UserCenter',
    component: '/plugins/admin/user-center',
    meta: {
      title: 'menus.system.userCenter',
      isHide: true,
      keepAlive: true,
      isHideTab: true
    }
  }
] satisfies AppRouteRecord[]
