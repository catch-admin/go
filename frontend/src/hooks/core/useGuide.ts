import { shallowRef, watchPostEffect } from 'vue'
import { useRoute } from 'vue-router'
import { useMenuStore } from '@/store/modules/menu'
import { useUserStore } from '@/store/modules/user'

const targets = {
  menu: '[data-guide="menu"]',
  search: '[data-guide="search"]',
  tabs: '[data-guide="tabs"]',
  settings: '[data-guide="settings"]',
  user: '.avatar-trigger'
}

export function useGuide() {
  const user = useUserStore()
  const route = useRoute()
  const menu = useMenuStore()
  const steps = shallowRef<{ key: string; target: HTMLElement }[]>([])

  function close() {
    steps.value = []
  }

  watchPostEffect(() => {
    close()
    if (!user.isLogin || user.isLock || !user.info.id || route.path !== menu.getHomePath()) return

    const storageKey = `sys-guide-${user.info.id}`
    try {
      if (localStorage.getItem(storageKey)) return
      const visible = Object.entries(targets).flatMap(([key, selector]) => {
        const target = document.querySelector<HTMLElement>(`#app-header ${selector}`)
        return target?.getClientRects().length ? [{ key, target }] : []
      })
      if (!visible.length) return
      localStorage.setItem(storageKey, '1')
      steps.value = visible
    } catch {
      // 浏览器禁用存储时跳过引导，避免每次登录都弹出。
    }
  })

  return { steps, close }
}
