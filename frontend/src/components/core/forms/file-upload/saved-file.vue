<script setup lang="ts">
  import { computed, shallowRef, watchEffect } from 'vue'
  import { useObjectUrl } from '@vueuse/core'
  import { ElImage } from 'element-plus'
  import { getFile, getFileContent } from '@/api/upload'
  import { useAction } from '@/hooks/core/useAction'
  import type { UploadPreview } from './useUpload'

  const props = defineProps<{ path: string; file?: UploadPreview; image?: boolean }>()
  const { hasAction } = useAction()
  const title = shallowRef('')
  const preview = shallowRef<Blob>()
  const blobURL = useObjectUrl(preview)
  const src = computed(() => (props.image ? props.file?.url || blobURL.value : undefined))

  watchEffect((onCleanup) => {
    const { id, url, original_name } = props.file ?? {}
    title.value = original_name || props.path
    preview.value = undefined
    if (url || !id) return

    const controller = new AbortController()
    const { signal } = controller
    onCleanup(() => controller.abort())
    if (!original_name && hasAction('permission.files.show')) {
      getFile(id, signal)
        .then((file) => {
          if (!signal.aborted) title.value = file.display_name || file.original_name
        })
        .catch(() => {})
    }
    if (props.image && hasAction('permission.files.download')) {
      getFileContent(id, signal)
        .then((file) => {
          if (!signal.aborted && file.type.startsWith('image/')) preview.value = file
        })
        .catch(() => {})
    }
  })
</script>

<template>
  <slot :src="src" :title="title">
    <ElImage
      v-if="src"
      class="size-16 shrink-0 rounded"
      fit="cover"
      :alt="title"
      :src="src"
      :preview-src-list="[src]"
      preview-teleported
    />
    <span class="min-w-0 flex-1 truncate" :title="title">{{ title }}</span>
  </slot>
</template>
