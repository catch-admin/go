import { onMounted, onScopeDispose, shallowRef } from 'vue'

export function useAsyncList<T>(
  fetchList: (signal: AbortSignal) => Promise<T>,
  initial: NoInfer<T>,
  { clearOnError = false } = {}
) {
  const data = shallowRef<T>(initial)
  const loading = shallowRef(true)
  const failed = shallowRef(false)
  let active: AbortController | undefined

  async function load() {
    active?.abort()
    const controller = new AbortController()
    active = controller
    loading.value = true
    failed.value = false
    try {
      const result = await fetchList(controller.signal)
      if (!controller.signal.aborted) data.value = result
    } catch {
      if (!controller.signal.aborted) {
        if (clearOnError) data.value = initial
        failed.value = true
      }
    } finally {
      if (active === controller) {
        active = undefined
        loading.value = false
      }
    }
  }

  onMounted(load)
  onScopeDispose(() => {
    active?.abort()
    active = undefined
  })

  return { data, loading, failed, load }
}
