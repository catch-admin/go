/**
 * 导航跳转工具模块
 *
 * 提供统一的页面跳转和导航功能
 *
 * ## 主要功能
 *
 * - 外部链接打开（新窗口）
 * - 菜单项跳转处理（支持内部路由和外部链接）
 * - iframe 页面跳转支持
 * - 查找并跳转到第一个可见的子菜单
 * - 智能判断跳转目标类型（外部链接/内部路由）
 *
 * @module utils/navigation/jump
 */
import type { AppRouteRecord } from '@/types/router'
import { router } from '@/router'
import { isHttpLink, isNavigableMenuItem } from './route'

// 打开外部链接
export const openExternalLink = (link: string) => {
  if (isHttpLink(link)) window.open(link, '_blank', 'noopener,noreferrer')
}

// 新标签页打开时，保留当前页面的菜单选中状态。
export function handleNewTabClick(
  event: unknown,
  item: AppRouteRecord,
  goPage: (item: AppRouteRecord) => void
) {
  const { isIframe, link, openNewTab } = item.meta
  if (event instanceof Event && !isIframe && (link || openNewTab)) {
    event.stopImmediatePropagation()
    goPage(item)
  }
}

/**
 * 菜单跳转
 * @param item 菜单项
 * @param jumpToFirst 是否跳转到第一个子菜单
 * @returns
 */
export const handleMenuJump = (item: AppRouteRecord, jumpToFirst: boolean = false) => {
  let target = item
  let openNewTab = item.meta.openNewTab
  while ((jumpToFirst || openNewTab) && target.children?.length) {
    const child = target.children.find(isNavigableMenuItem)
    if (!child) break
    target = child
    openNewTab ||= child.meta.openNewTab
  }

  const { link, isIframe } = target.meta
  if (isIframe) {
    if (isHttpLink(link)) return router.push(target.path)
    return
  }
  if (link) return openExternalLink(link)
  if (openNewTab) {
    window.open(router.resolve(target.path).href, '_blank', 'noopener,noreferrer')
    return
  }
  return router.push(target.path)
}
