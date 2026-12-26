import type { RouteRecordRaw } from 'vue-router'
import type { NavigationMenu, NavigationMeta } from '@/types/menu'

export interface RouteMeta extends NavigationMeta, Record<string | number | symbol, unknown> {
  /** 仅显式标记的路由允许游客访问。 */
  isPublic?: boolean
  isIframe?: boolean
  isFirstLevel?: boolean
}

/** 宿主与插件的菜单路由使用同一套组件路径。 */
export interface AppRouteRecord extends Omit<RouteRecordRaw, 'meta' | 'children' | 'component'> {
  id?: number
  type?: NavigationMenu['type']
  meta: RouteMeta
  children?: AppRouteRecord[]
  component?: string
}
