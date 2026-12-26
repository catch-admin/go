import { $t } from '@/locales'
/**
 * 组件加载器
 *
 * 负责动态加载 Vue 组件
 *
 * @module router/core/ComponentLoader
 */

import { h } from 'vue'

const modules = import.meta.glob('./**/*.vue', { base: '../../views' })
const pluginPages = import.meta.glob('@plugins/*/web/pages/**/*.vue')
for (const [file, load] of Object.entries(pluginPages)) {
  const key = file.replace(/^.*?\/([^/]+)\/web\/pages\//, './plugins/$1/')
  modules[key] = load
}

const pages = new Map<string, (typeof modules)[string]>()
const pagePaths: string[] = []
for (const [file, load] of Object.entries(modules)) {
  const path = file.slice(1, -4).replace(/\/index$/, '')
  if (pages.has(path)) throw new Error(`组件路径重复: ${path}`)
  pages.set(path, load)

  if (/\/(modules|components)\//.test(file)) continue
  if (file.endsWith('/index.vue') || !modules[file.replace(/[^/]+$/, 'index.vue')]) {
    pagePaths.push(path)
  }
}
pagePaths.sort()

export class ComponentLoader {
  static has(path: string): boolean {
    return pages.has(path)
  }

  static suggest(query: string) {
    const keyword = query.trim().toLowerCase()
    return pagePaths
      .filter((path) => path.toLowerCase().includes(keyword))
      .map((value) => ({ value }))
  }

  /**
   * 加载组件
   */
  load(componentPath: string): () => Promise<any> {
    if (!componentPath) {
      return this.createEmptyComponent()
    }

    const module = pages.get(componentPath)
    if (!module) {
      console.error(`[ComponentLoader] 未找到组件: ${componentPath}`)
      return this.createErrorComponent(componentPath)
    }

    return module
  }

  /**
   * 加载布局组件
   */
  loadLayout(): () => Promise<any> {
    return () => import('@/views/index/index.vue')
  }

  /**
   * 加载 iframe 组件
   */
  loadIframe(): () => Promise<any> {
    return () => import('@/views/outside/Iframe.vue')
  }

  /**
   * 创建空组件
   */
  private createEmptyComponent(): () => Promise<any> {
    return () =>
      Promise.resolve({
        render() {
          return h('div', {})
        }
      })
  }

  /**
   * 创建错误提示组件
   */
  private createErrorComponent(componentPath: string): () => Promise<any> {
    return () =>
      Promise.resolve({
        render() {
          return h(
            'div',
            { class: 'route-error' },
            $t('common.componentMissing', { path: componentPath })
          )
        }
      })
  }
}
