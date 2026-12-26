import { $t } from '@/locales'
import { computed, shallowRef } from 'vue'
import { ElMessage } from 'element-plus'
import { isHttpError, type HttpError } from '@/utils/http/error'
import { confirmAction } from '@/utils/ui/confirm'

interface RowAction<Id, T> {
  /** 同一行有多个操作时，区分各自的加载提示。 */
  name?: string
  confirm?: string | { message: string; title: string; action: string }
  request: (id: Id) => Promise<T>
  success?: string
  onSuccess?: (result: T) => void | Promise<void>
  onError?: (error: HttpError) => void | Promise<void>
}

/** 同一实例的行操作互斥，确认、提交和刷新期间都防止重复触发。 */
export function useRowAction<Id extends string | number = string | number>() {
  const current = shallowRef<{ id: Id; name?: string }>()

  function isPending(id: Id, name?: string) {
    return current.value?.id === id && (name === undefined || current.value.name === name)
  }

  async function run<T>(id: Id, options: RowAction<Id, T>) {
    if (current.value) return
    current.value = { id, name: options.name }
    try {
      const { confirm, request, success, onSuccess } = options
      if (confirm !== undefined) {
        const { message, title, action } =
          typeof confirm === 'string'
            ? { message: confirm, title: $t('common.confirmAction'), action: $t('common.confirm') }
            : confirm
        if (!(await confirmAction(message, title, action))) return
      }
      const result = await request(id)
      if (success) ElMessage.success(success)
      await onSuccess?.(result)
    } catch (error) {
      if (!isHttpError(error)) throw error
      await options.onError?.(error)
    } finally {
      current.value = undefined
    }
  }

  return {
    run,
    pending: computed(() => !!current.value),
    pendingId: computed(() => current.value?.id ?? null),
    isPending
  }
}
