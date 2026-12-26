import { MenuType, type NavigationMenu } from '@/types/menu'
import type { AppRouteRecord, RouteMeta } from '@/types/router'
import { getFirstMenuPath, isHttpLink } from '@/utils/navigation/route'
import { pluginRoutes } from '../routes/pluginRoutes'
import { RoutesAlias } from '../routesAlias'

const authenticatedRoutes = pluginRoutes.filter((route) => route.meta.isPublic !== true)

export class MenuProcessor {
  constructor(private readonly warn: (message: string) => void = console.warn) {}

  getMenuList(menus: NavigationMenu[]): AppRouteRecord[] {
    const routes = this.convert(menus ?? [], true)
    if (menus?.length && !routes.length) {
      this.warn('导航菜单转换失败，请检查前后端菜单数据结构')
    }
    return [...authenticatedRoutes, ...routes]
  }

  private convert(
    menus: NavigationMenu[],
    topLevel: boolean,
    parentOpenNewTab = false
  ): AppRouteRecord[] {
    const routes: AppRouteRecord[] = []

    for (const menu of menus) {
      const { id, type, name, path } = menu
      const meta: RouteMeta = { ...menu.meta, isIframe: type === MenuType.Iframe }
      delete meta.isPublic
      const route: AppRouteRecord = { id, type, name, path, meta }

      if (type !== MenuType.Page) route.name ||= `Menu:${id}`
      if (type === MenuType.Directory || type === MenuType.External) route.path ||= `/_menu-${id}`

      if (type === MenuType.Iframe || type === MenuType.External) {
        if (isHttpLink(meta.link)) routes.push(route)
        continue
      }

      if (type !== MenuType.Directory && type !== MenuType.Page) continue
      delete meta.link
      if (parentOpenNewTab) meta.openNewTab = true
      if (menu.children?.length) {
        const children = this.convert(menu.children, false, meta.openNewTab)
        if (children.length) {
          route.children = children
          route.redirect = getFirstMenuPath(children) || undefined
        }
      }

      if (type === MenuType.Directory) {
        if (!route.children) continue
        if (topLevel) route.component = RoutesAlias.Layout
        if (route.children.every((child) => child.meta.isHide)) meta.isHide = true
      } else {
        route.component = menu.component
      }
      routes.push(route)
    }

    return routes
  }
}
