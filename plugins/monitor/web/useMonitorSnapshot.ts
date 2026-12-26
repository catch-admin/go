import { shallowRef, toValue, type MaybeRefOrGetter } from 'vue'
import { useAsyncList } from '@/hooks/core/useAsyncList'
import { useUserStore } from '@/store/modules/user'
import { adminRequest } from '@/utils/http'
import { isAccessError } from './api'

export function useMonitorSnapshot<T>(
  url: string,
  {
    enabled = true,
    params,
    clearOnError
  }: {
    enabled?: MaybeRefOrGetter<boolean>
    params?: Record<string, unknown>
    clearOnError?: boolean
  } = {}
) {
  const user = useUserStore()
  const error = shallowRef<unknown>()
  const state = useAsyncList<T | null>(
    async (signal) => {
      error.value = undefined
      if (!user.accessToken || !toValue(enabled)) return null
      try {
        return await adminRequest.get<T>({ url, params, signal })
      } catch (cause) {
        if (!signal.aborted) {
          error.value = cause
          if (isAccessError(cause)) state.data.value = null
        }
        throw cause
      }
    },
    null,
    { clearOnError }
  )

  function reset() {
    state.data.value = null
    return state.load()
  }

  return { ...state, error, reset }
}
