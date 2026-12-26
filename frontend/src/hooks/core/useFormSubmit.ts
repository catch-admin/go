import { shallowRef, type Ref } from 'vue'
import { isHttpError } from '@/utils/http/error'

type Form = { validate: () => Promise<boolean> | undefined }

export function useFormSubmit<Args extends unknown[]>(
  form: Readonly<Ref<Form | null>>,
  save: (...args: Args) => Promise<void>
) {
  const saving = shallowRef(false)

  async function submit(...args: Args) {
    if (saving.value || !form.value) return
    saving.value = true
    try {
      if (!(await form.value.validate()?.catch(() => false))) return
      await save(...args)
    } catch (error) {
      // 请求层已提示 HTTP 错误，其余异常交给应用的错误处理器。
      if (!isHttpError(error)) throw error
    } finally {
      saving.value = false
    }
  }

  return { saving, submit }
}
