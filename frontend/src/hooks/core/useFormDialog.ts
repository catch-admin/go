import { computed, onDeactivated, onScopeDispose, shallowRef } from 'vue'
import { isHttpError } from '@/utils/http/error'

type FormSource<T> = T | ((signal: AbortSignal) => Promise<T>)

/** 新增可以携带父节点等初始数据，编辑模式由打开方式决定。 */
export function useFormDialog<T extends object>() {
  const current = shallowRef<{ data: T | null; isEdit: boolean }>()
  const active = shallowRef<AbortController>()

  function cancelLoad() {
    active.value?.abort()
    active.value = undefined
  }

  function close() {
    cancelLoad()
    current.value = undefined
  }

  async function open(isEdit: boolean, source: FormSource<T> | null) {
    close()
    if (typeof source !== 'function') {
      current.value = { data: source, isEdit }
      return
    }

    const controller = new AbortController()
    active.value = controller
    try {
      const data = await source(controller.signal)
      if (!controller.signal.aborted) current.value = { data, isEdit }
    } catch (error) {
      if (!controller.signal.aborted && !isHttpError(error)) throw error
    } finally {
      if (active.value === controller) active.value = undefined
    }
  }

  onDeactivated(cancelLoad)
  onScopeDispose(close)

  return {
    visible: computed(() => current.value !== undefined),
    data: computed(() => current.value?.data ?? null),
    isEdit: computed(() => current.value?.isEdit ?? false),
    loading: computed(() => !!active.value),
    openCreate: (source: FormSource<T> | null = null) => open(false, source),
    openEdit: (source: FormSource<T>) => open(true, source),
    close
  }
}
