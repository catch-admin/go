/**
 * 路由注册核心类
 *
 * 负责动态路由的注册、验证和管理
 *
 * @module router/core/RouteRegistry
 */

import type { Router, RouteRecordRaw } from 'vue-router'
import type { AppRouteRecord } from '@/types/router'
import { isInternalMenu } from '@/utils/navigation/route'
import { ComponentLoader } from './ComponentLoader'
import { RouteValidator } from './RouteValidator'
import { IframeRouteManager } from './IframeRouteManager'
import { RouteTransformer } from './RouteTransformer'

export class RouteRegistry {
  private router: Router
  private componentLoader: ComponentLoader
  private validator: RouteValidator
  private transformer: RouteTransformer
  private removeRouteFns: (() => void)[] = []
  private registered = false

  constructor(router: Router) {
    this.router = router
    this.componentLoader = new ComponentLoader()
    this.validator = new RouteValidator()
    this.transformer = new RouteTransformer(this.componentLoader)
  }

  /**
   * 注册动态路由
   */
  register(menuList: AppRouteRecord[]): void {
    // 验证路由配置
    const routes = this.internalRoutes(menuList)
    const validationResult = this.validator.validate(routes)
    if (!validationResult.valid) {
      throw new Error(`路由配置验证失败: ${validationResult.errors.join(', ')}`)
    }

    // 先校验新菜单，校验失败时保留原路由。
    if (this.registered) this.unregister()

    const removeRouteFns: (() => void)[] = []

    routes.forEach((route) => {
      if (route.name && !this.router.hasRoute(route.name)) {
        const routeConfig = this.transformer.transform(route)
        const removeRouteFn = this.router.addRoute(routeConfig as RouteRecordRaw)
        removeRouteFns.push(removeRouteFn)
      }
    })

    this.removeRouteFns = removeRouteFns
    this.registered = true
  }

  private internalRoutes(items: AppRouteRecord[]): AppRouteRecord[] {
    return items
      .filter(isInternalMenu)
      .map((item) =>
        item.children?.length ? { ...item, children: this.internalRoutes(item.children) } : item
      )
  }

  /**
   * 移除所有动态路由
   */
  unregister(): void {
    this.removeRouteFns.forEach((fn) => fn())
    this.removeRouteFns = []
    IframeRouteManager.getInstance().clear()
    this.registered = false
  }

  /**
   * 检查是否已注册
   */
  isRegistered(): boolean {
    return this.registered
  }
}
