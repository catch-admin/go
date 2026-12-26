<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, useTemplateRef } from 'vue'
  import { ElIcon, ElImage, type ImageProps } from 'element-plus'
  import { Close, Picture, Plus, ZoomIn } from '@element-plus/icons-vue'
  import FileUpload from '../file-upload/index.vue'
  import SavedFile from '../file-upload/saved-file.vue'
  import type { UploadEvents, UploadProps, UploadValue } from '../file-upload/useUpload'

  defineOptions({ name: 'ImageUpload' })
  const {
    mode = 'button',
    shape = 'square',
    size = 80,
    width,
    fit = 'cover',
    fallback,
    alt: suppliedAlt,
    ...props
  } = defineProps<
    UploadProps & {
      mode?: 'button' | 'picture'
      shape?: 'square' | 'circle'
      size?: number
      width?: number
      fit?: ImageProps['fit']
      fallback?: string
      alt?: string
    }
  >()
  const model = defineModel<UploadValue>()
  const emit = defineEmits<UploadEvents>()
  const alt = computed(() => suppliedAlt ?? $t('attachment.image'))
  const thumbnail = useTemplateRef<InstanceType<typeof ElImage>>('thumbnail')
  const picture = computed(() => mode === 'picture' && !props.multiple && !props.drag)
  const dimensions = computed(() => ({
    width: (shape === 'circle' ? size : (width ?? size)) + 'px',
    height: size + 'px',
    borderRadius: shape === 'circle' ? '50%' : '10px'
  }))
</script>

<template>
  <FileUpload
    v-model="model"
    v-bind="props"
    image
    :class="{ 'picture-upload': picture }"
    @success="emit('success', $event)"
    @error="emit('error', $event)"
    @remove="emit('remove', $event)"
  >
    <template v-if="picture" #preview="{ entry, remove, disabled }">
      <div v-if="entry?.path || fallback" class="thumbnail" :style="dimensions">
        <SavedFile
          v-slot="{ src, title }"
          image
          :path="entry?.path || ''"
          :file="entry?.path ? (entry.saved ?? props.previews?.[entry.path]) : { url: fallback }"
        >
          <ElImage
            v-if="src"
            ref="thumbnail"
            class="size-full border border-g-300"
            style="border-radius: inherit"
            :class="{ 'p-3': fit === 'contain' }"
            :src="src"
            :alt="alt"
            :fit="fit"
            :preview-src-list="[src]"
            preview-teleported
          />
          <span
            v-else
            class="grid size-full place-items-center bg-g-100 text-g-500"
            style="border-radius: inherit"
            :title="title"
          >
            <ElIcon :size="22"><Picture /></ElIcon>
          </span>
          <button
            v-if="src"
            type="button"
            class="control -right-1 text-g-600 hover:text-theme"
            :aria-label="$t('upload.preview', { alt })"
            @click="thumbnail?.showPreview()"
          >
            <ElIcon><ZoomIn /></ElIcon>
          </button>
        </SavedFile>
        <button
          v-if="entry && !disabled"
          type="button"
          class="control -left-1 text-g-600 hover:text-danger"
          :aria-label="$t('upload.remove', { alt })"
          @click="remove"
        >
          <ElIcon><Close /></ElIcon>
        </button>
      </div>
    </template>
    <template v-if="picture" #trigger="{ hint }">
      <span
        v-if="model || fallback"
        class="replace grid place-items-center bg-black/45 text-xs text-white opacity-0 transition-opacity"
        :style="dimensions"
        :title="hint"
        :aria-label="$t('upload.change', { alt })"
      >
        {{ $t('upload.changeImage') }}
      </span>
      <span
        v-else
        class="flex items-center justify-center border border-g-300 bg-g-100 text-g-500 hover:border-theme hover:text-theme"
        :style="dimensions"
        :title="hint"
        :aria-label="$t('upload.image', { alt })"
      >
        <ElIcon :size="22"><Plus /></ElIcon>
      </span>
    </template>
  </FileUpload>
</template>

<style scoped>
  .picture-upload {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    column-gap: 12px;
  }

  .thumbnail,
  .picture-upload :deep(.upload-trigger) {
    position: relative;
    grid-area: 1 / 1;
  }

  .picture-upload :deep(.upload-trigger) {
    z-index: 1;
    display: flex;
  }

  .picture-upload :deep(.el-upload:not(.is-disabled):is(:hover, :focus-visible)) .replace {
    opacity: 1;
  }

  .picture-upload > :deep(ul) {
    grid-column: 1 / -1;
  }

  .control {
    position: absolute;
    top: -4px;
    z-index: 2;
    display: grid;
    width: 24px;
    height: 24px;
    place-items: center;
    cursor: pointer;
    background-color: var(--default-box-color);
    border-radius: 50%;
    box-shadow:
      0 0 0 1px var(--admin-gray-300),
      0 2px 5px #10182814;
  }

  @media (hover: hover) {
    .picture-upload:not(:hover, :focus-within) .control {
      opacity: 0;
    }
  }
</style>
