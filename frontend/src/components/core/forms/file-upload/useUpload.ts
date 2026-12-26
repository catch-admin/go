import { $t } from '@/locales'
import { inject, onScopeDispose, ref, watch, type InjectionKey, type Ref } from 'vue'
import { uploadFile, uploadImage, type UploadedFile } from '@/api/upload'
import type { SelectedAttachment } from '../attachment-picker/attachments'

export type UploadValue = string | string[] | undefined

export type UploadPreview = Partial<Pick<UploadedFile, 'id' | 'url' | 'original_name'>>

export interface UploadProps {
  source?: 'local' | 'library' | 'both'
  previews?: Record<string, UploadPreview>
  multiple?: boolean
  limit?: number
  disabled?: boolean
  drag?: boolean
  folderId?: number
}

export interface UploadEvents {
  success: [file: UploadedFile]
  error: [error: Error]
  remove: [path: string]
}

interface Entry {
  path?: string
  saved?: UploadPreview
  file?: File
  name?: string
  progress?: number
  error?: string
  request?: AbortController
}

export interface UploadField {
  readonly uploading: boolean
  reset: () => void
}

export const uploadFields: InjectionKey<Set<UploadField>> = Symbol('uploadFields')

export function useUpload(
  props: UploadProps & { image?: boolean },
  model: Ref<UploadValue>,
  emit: <K extends keyof UploadEvents>(event: K, ...args: UploadEvents[K]) => void
) {
  const entries = ref<Entry[]>([])
  const browsing = ref(false)
  const fields = inject(uploadFields, null)

  function abortAll() {
    for (const entry of entries.value) entry.request?.abort()
  }

  const field = {
    get uploading() {
      return entries.value.some((entry) => entry.file && !entry.error)
    },
    reset() {
      browsing.value = false
      abortAll()
      entries.value = paths().map((path) => ({ path }))
    }
  }
  fields?.add(field)
  onScopeDispose(() => {
    fields?.delete(field)
    abortAll()
  })

  function paths() {
    const value = model.value
    return Array.isArray(value) ? [...value] : value ? [value] : []
  }

  // 上传按选择顺序占位，后完成的请求不会改变顺序。
  function selected() {
    return entries.value.flatMap((entry) => (entry.path ? [entry.path] : []))
  }

  watch(
    paths,
    (value) => {
      const current = selected()
      if (value.length !== current.length || value.some((path, i) => path !== current[i]))
        field.reset()
    },
    { immediate: true }
  )

  function publish() {
    const value = selected()
    model.value = props.multiple ? value : value[0]
  }

  function select(files: SelectedAttachment[]) {
    const next = props.multiple ? [...entries.value] : []
    for (const file of files) {
      const path = file.object_key
      if (!path || (props.image && file.kind !== 'image')) return
      if (next.some((entry) => entry.path === path)) continue
      next.push({
        path,
        saved: { id: file.id, original_name: file.display_name || file.original_name }
      })
    }
    if (!files.length || next.length > (props.multiple ? (props.limit ?? Infinity) : 1)) return
    entries.value = next
    publish()
  }

  function remove(entry: Entry) {
    entry.request?.abort()
    entries.value.splice(entries.value.indexOf(entry), 1)
    if (entry.path) {
      publish()
      emit('remove', entry.path)
    }
    runQueue()
  }

  function add(file: File) {
    if (!props.multiple) entries.value = entries.value.filter((entry) => entry.path)
    entries.value.push({ file, name: file.name })
    runQueue()
  }

  function retry(entry: Entry) {
    entry.error = undefined
    runQueue()
  }

  function runQueue() {
    let active = entries.value.filter((entry) => entry.request).length
    for (const entry of entries.value) {
      if (active >= 3) break
      if (entry.file && !entry.request && !entry.error) {
        active++
        void send(entry, entry.file)
      }
    }
  }

  async function send(entry: Entry, file: File) {
    const request = new AbortController()
    entry.request = request
    entry.progress = 0
    try {
      const upload = props.image ? uploadImage : uploadFile
      const saved = await upload(file, {
        signal: request.signal,
        folderId: props.folderId,
        onProgress: (progress) => (entry.progress = progress)
      })
      if (request.signal.aborted) return
      entry.path = saved.path
      entry.saved = saved
      entry.file = undefined
      if (!props.multiple) entries.value = [entry]
      publish()
      emit('success', saved)
    } catch (cause) {
      if (request.signal.aborted) return
      const error = cause instanceof Error ? cause : new Error($t('upload.failed'))
      entry.error = error.message || $t('upload.failed')
      emit('error', error)
    } finally {
      entry.request = undefined
      if (!request.signal.aborted) runQueue()
    }
  }

  return { entries, add, remove, retry, browsing, select }
}
