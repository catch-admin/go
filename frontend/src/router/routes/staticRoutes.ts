import type { AppRouteRecordRaw } from '@/utils/router'
import { ComponentLoader } from '../core/ComponentLoader'
import { RouteTransformer } from '../core/RouteTransformer'
import { pluginRoutes } from './pluginRoutes'

const transformer = new RouteTransformer(new ComponentLoader())
const publicRoutes = pluginRoutes
  .filter((route) => route.meta.isPublic === true)
  .map((route) => transformer.transform(route) as AppRouteRecordRaw)

export const staticRoutes: AppRouteRecordRaw[] = [
  ...publicRoutes,
  {
    path: '/auth/register',
    name: 'Register',
    component: () => import('@views/auth/register/index.vue'),
    meta: { title: 'menus.register.title', isHideTab: true }
  },
  {
    path: '/403',
    name: 'Exception403',
    component: () => import('@views/exception/403/index.vue'),
    meta: { title: '403', isPublic: true, isHideTab: true }
  },
  // 不能标为公开路由，登录后还要按动态菜单重新匹配。
  {
    path: '/:pathMatch(.*)*',
    name: 'Exception404',
    component: () => import('@views/exception/404/index.vue'),
    meta: { title: '404', isHideTab: true }
  },
  {
    path: '/500',
    name: 'Exception500',
    component: () => import('@views/exception/500/index.vue'),
    meta: { title: '500', isPublic: true, isHideTab: true }
  },
  {
    path: '/outside',
    component: () => import('@views/index/index.vue'),
    name: 'Outside',
    meta: { title: 'menus.outside.title' },
    children: [
      // iframe 内嵌页面
      {
        path: '/outside/iframe/:path',
        name: 'Iframe',
        component: () => import('@/views/outside/Iframe.vue'),
        meta: { title: 'iframe', isIframe: true }
      }
    ]
  }
]
