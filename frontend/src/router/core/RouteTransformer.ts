/**
 * 路由转换器
 *
 * 负责将菜单数据转换为 Vue Router 路由配置
 *
 * @module router/core/RouteTransformer
 */

import type { RouteRecordRaw } from 'vue-router'
import type { AppRouteRecord } from '@/types/router'
import { ComponentLoader } from './ComponentLoader'
import { IframeRouteManager } from './IframeRouteManager'

interface ConvertedRoute extends Omit<RouteRecordRaw, 'children'> {
  id?: number
  children?: ConvertedRoute[]
  component?: RouteRecordRaw['component'] | (() => Promise<any>)
}

export class RouteTransformer {
  private componentLoader: ComponentLoader
  private iframeManager: IframeRouteManager

  constructor(componentLoader: ComponentLoader) {
    this.componentLoader = componentLoader
    this.iframeManager = IframeRouteManager.getInstance()
  }

  /**
   * 转换路由配置
   */
  transform(route: AppRouteRecord, depth = 0): ConvertedRoute {
    const { component, children, ...routeConfig } = route
    const converted: ConvertedRoute = routeConfig

    if (route.meta.isIframe) {
      converted.component = this.componentLoader.loadIframe()
      this.iframeManager.add(route)
    } else if (component) {
      converted.component = this.componentLoader.load(component)
    }

    if (children?.length) {
      converted.children = children.map((child) => this.transform(child, depth + 1))
    } else if (depth === 0 && route.meta.isPublic !== true) {
      // 一级页面用自身完整路径挂载布局，避免占用同前缀的目录路由。
      return {
        path: route.path,
        component: this.componentLoader.loadLayout(),
        meta: { ...route.meta, isFirstLevel: true },
        children: [{ ...converted, path: '' }]
      }
    }

    return converted
  }
}
