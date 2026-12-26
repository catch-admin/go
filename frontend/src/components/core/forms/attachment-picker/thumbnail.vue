<script setup lang="ts">
  import { shallowRef, useTemplateRef, watchEffect } from 'vue'
  import { useElementVisibility, useObjectUrl } from '@vueuse/core'
  import { ElIcon } from 'element-plus'
  import { Picture } from '@element-plus/icons-vue'
  import { getFileContent } from '@/api/upload'
  import { useAction } from '@/hooks/core/useAction'
  import type { Attachment } from './attachments'

  const props = defineProps<{ file: Attachment }>()
  const { hasAction } = useAction()
  const placeholder = useTemplateRef('placeholder')
  const visible = useElementVisibility(placeholder, { once: true })
  const image = shallowRef<Blob>()
  const src = useObjectUrl(image)
  watchEffect((cleanup) => {
    image.value = undefined
    if (!visible.value || props.file.kind !== 'image') return
    if (!hasAction('permission.files.download')) return
    const request = new AbortController()
    cleanup(() => request.abort())
    getFileContent(props.file.id, request.signal)
      .then((blob) => {
        if (!request.signal.aborted && blob.type.startsWith('image/')) image.value = blob
      })
      .catch(() => {})
  })
</script>
<template>
  <span ref="placeholder" class="thumb" :class="file.kind">
    <img v-if="src" :src="src" alt="" />
    <ElIcon v-else-if="file.kind === 'image'" :size="22"><Picture /></ElIcon>
    <span v-else class="paper" :class="file.original_name.split('.').pop()?.toLowerCase()">{{
      file.original_name.split('.').pop()?.toUpperCase().slice(0, 4)
    }}</span>
  </span>
</template>
<style scoped>
  .thumb {
    display: grid;
    flex: none;
    place-items: center;
    overflow: hidden;
    color: var(--admin-gray-500);
    border-radius: 6px;
  }

  .image {
    background: var(--admin-gray-100);
  }

  .thumb img {
    width: 100%;
    min-width: 0;
    height: 100%;
    min-height: 0;
    object-fit: contain;
  }

  .paper {
    position: relative;
    display: flex;
    align-items: end;
    justify-content: center;
    width: 30px;
    height: 35px;
    padding-bottom: 5px;
    clip-path: polygon(0 0, 70% 0, 100% 26%, 100% 100%, 0 100%);
    font-size: 10px;
    font-weight: 700;
    color: white;
    background: var(--admin-gray-500);
    border-radius: 4px;
  }

  .paper::before {
    position: absolute;
    top: 0;
    right: 0;
    width: 9px;
    height: 9px;
    content: '';
    background: #fff6;
    border-bottom-left-radius: 3px;
  }

  .pdf {
    background: #db5049;
  }

  .xlsx {
    background: #159267;
  }

  .docx {
    background: #4376cc;
  }

  .zip {
    background: #c28824;
  }
</style>
