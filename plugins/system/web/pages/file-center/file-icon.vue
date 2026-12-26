<script setup lang="ts">
  import { computed, ref, shallowRef, useTemplateRef, watch } from 'vue'
  import { useElementVisibility, useObjectUrl } from '@vueuse/core'
  import { ElImageViewer } from 'element-plus'
  import { useAction } from '@/hooks/core/useAction'
  import type { FileRow } from '@/types/api/file'
  import { content } from './files'

  const { file, large } = defineProps<{ file: FileRow; large?: boolean }>()
  const { hasAction } = useAction()
  const image = shallowRef<Blob>()
  const src = useObjectUrl(image)
  const viewing = ref(false)
  const colors: Record<string, string> = {
    pdf: '#db5049',
    xls: '#159267',
    xlsx: '#159267',
    csv: '#159267',
    zip: '#c28824',
    rar: '#c28824',
    doc: '#4376cc',
    docx: '#4376cc',
    pptx: '#cd602c',
    mp4: '#8054c9'
  }
  const ext = computed(() =>
    file.original_name.includes('.') ? file.original_name.split('.').pop()!.toLowerCase() : ''
  )
  const placeholder = useTemplateRef('placeholder')
  if (file.kind === 'image' && hasAction('permission.files.download')) {
    const visible = useElementVisibility(placeholder, { once: true })
    watch(visible, async (show, _, cleanup) => {
      if (!show) return
      const controller = new AbortController()
      cleanup(() => controller.abort())
      try {
        const data = await content(file.id, true, controller.signal)
        if (!controller.signal.aborted) image.value = data
      } catch {
        // 无法预览时保留文件类型图标。
      }
    })
  }
</script>
<template>
  <button
    v-if="src"
    type="button"
    :class="large ? 'w-full' : 'size-9 shrink-0'"
    class="cursor-zoom-in overflow-hidden rounded-md ring-1 ring-g-300"
    :aria-label="$t('system.file.preview', { name: file.display_name })"
    @click="viewing = true"
  >
    <img
      :src="src"
      :alt="file.display_name"
      :class="
        large
          ? 'max-h-64 w-full object-contain'
          : 'size-full object-cover transition-transform hover:scale-110'
      "
    />
  </button>
  <div
    v-else
    ref="placeholder"
    class="flex-cc shrink-0"
    :class="large ? 'h-36 text-[26px]' : 'size-9 text-[10px]'"
  >
    <span class="paper" :style="{ background: colors[ext] || 'var(--admin-gray-500)' }">{{
      ext.slice(0, 4).toUpperCase() || 'FILE'
    }}</span>
  </div>
  <ElImageViewer
    v-if="viewing && src"
    teleported
    hide-on-click-modal
    :url-list="[src]"
    @close="viewing = false"
  />
</template>
<style scoped>
  .paper {
    position: relative;
    display: flex;
    align-items: flex-end;
    justify-content: center;
    width: 2.9em;
    height: 3.4em;
    padding-bottom: 0.55em;
    line-height: 1;
    font-weight: 700;
    color: white;
    border-radius: 0.36em;
    clip-path: polygon(0 0, calc(100% - 0.92em) 0, 100% 0.92em, 100% 100%, 0 100%);
  }
  .paper::after {
    position: absolute;
    top: 0;
    right: 0;
    width: 0.92em;
    height: 0.92em;
    background: #ffffff73;
    border-bottom-left-radius: 0.25em;
    content: '';
  }
</style>
