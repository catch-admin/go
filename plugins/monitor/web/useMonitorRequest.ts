import { computed, onScopeDispose, shallowRef } from 'vue'
import { isAccessError } from './api'

// 详情、历史和预览只在用户操作时请求，关闭或修改草稿时立即作废。
export function useMonitorRequest<T, Args extends unknown[]>(
  request: (signal: AbortSignal, ...args: Args) => Promise<T>,
  onAccessError?: () => void
) {
  const data = shallowRef<T | null>(null)
  const active = shallowRef<AbortController>()
  const loading = computed(() => !!active.value)

  function clear() {
    active.value?.abort()
    active.value = undefined
    data.value = null
  }

  async function load(...args: Args) {
    clear()
    const controller = new AbortController()
    active.value = controller
    try {
      const result = await request(controller.signal, ...args)
      if (controller.signal.aborted) return
      data.value = result
      return result
    } catch (error) {
      if (!controller.signal.aborted && isAccessError(error)) {
        onAccessError?.()
      }
    } finally {
      if (active.value === controller) active.value = undefined
    }
  }

  onScopeDispose(clear)
  return { data, loading, load, clear }
}
