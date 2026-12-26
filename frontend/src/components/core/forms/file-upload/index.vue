<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, useTemplateRef, watch } from 'vue'
  import {
    ElButton,
    ElIcon,
    ElMessage,
    ElProgress,
    ElTooltip,
    ElUpload,
    useFormItem,
    type UploadFile,
    type UploadInstance
  } from 'element-plus'
  import { Close, InfoFilled, Paperclip, Picture, Plus } from '@element-plus/icons-vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { missingUploadConfig, uploadError } from '@/utils/upload'
  import AttachmentDialog from '../attachment-picker/dialog.vue'
  import SavedFile from './saved-file.vue'
  import { useUpload, type UploadEvents, type UploadProps, type UploadValue } from './useUpload'

  defineOptions({ name: 'FileUpload' })
  const props = defineProps<UploadProps & { image?: boolean }>()
  const model = defineModel<UploadValue>()
  const emit = defineEmits<UploadEvents>()
  const { entries, add, remove, retry, browsing, select } = useUpload(props, model, emit)
  const selected = computed(() => entries.value.find((entry) => entry.path))
  const pending = computed(() => entries.value.filter((entry) => !entry.path))
  const picker = useTemplateRef<UploadInstance>('picker')
  const { form, formItem } = useFormItem()
  const { hasAction } = useAction()
  const config = useSystemConfigStore()
  const library = computed(
    () =>
      (props.source === 'both' || props.source === 'library') &&
      hasAction('permission.files.index') &&
      hasAction('permission.files.show')
  )
  const allowed = computed(() => props.source !== 'library')
  const disabled = computed(() => props.disabled || form?.disabled)
  const full = computed(() =>
    props.multiple
      ? props.limit !== undefined && entries.value.length >= props.limit
      : entries.value.some((entry) => entry.request)
  )
  const kind = computed(() => (props.image ? $t('attachment.image') : $t('attachment.file')))
  const extensions = computed(() => {
    const policy = config.upload
    return props.image ? policy?.image_extensions : policy?.extensions
  })
  const hint = computed(() => {
    const policy = config.upload
    if (!policy) return missingUploadConfig()
    const imageLimit = $t('upload.imageLimit', { max: policy.image_kb })
    const limits = props.image
      ? imageLimit
      : $t('upload.fileLimit', { max: policy.file_kb, imageLimit })
    const countHint =
      props.multiple && props.limit ? $t('upload.count', { count: props.limit }) : ''
    return $t('upload.hint', { types: extensions.value?.join(', '), limits, countHint })
  })

  function valid(file: File) {
    const message = uploadError(file, config.upload, !!props.image)
    if (!message) return true
    ElMessage.warning(message)
    emit('error', new Error(message))
    return false
  }

  function choose({ raw }: UploadFile) {
    picker.value?.clearFiles()
    if (!raw || disabled.value) return
    if (full.value) return ElMessage.warning({ message: $t('upload.limit'), grouping: true })
    if (valid(raw)) add(raw)
  }

  watch(model, () => formItem?.validate('change').catch(() => {}), { flush: 'post' })
</script>

<template>
  <div class="w-full min-w-0" :class="{ 'flex flex-col gap-2': !$slots.trigger }">
    <slot
      name="preview"
      :entry="selected"
      :disabled="disabled || full"
      :remove="() => selected && remove(selected)"
    />
    <div
      v-if="(allowed && config.upload) || library"
      :class="
        $slots.trigger
          ? 'contents'
          : 'upload-line @container flex h-11 items-center gap-3 rounded-lg border border-g-300 bg-g-100 pr-3 focus-within:border-theme'
      "
    >
      <ElUpload
        v-if="allowed && config.upload"
        ref="picker"
        :class="$slots.trigger ? 'upload-trigger' : 'min-w-0 flex-1 [&_.el-upload]:w-full'"
        :drag="drag"
        :multiple="multiple"
        :auto-upload="false"
        :show-file-list="false"
        :accept="extensions?.map((ext) => '.' + ext).join(',')"
        :disabled="disabled || full"
        :on-change="choose"
      >
        <slot v-if="$slots.trigger" name="trigger" :hint="hint" :disabled="disabled || full" />
        <span
          v-else
          class="flex h-[42px] w-full items-center gap-2 pl-3 text-sm whitespace-nowrap"
          :class="disabled || full ? 'text-g-500' : 'text-theme'"
        >
          <template v-if="multiple && entries.length">
            <ElIcon><Plus /></ElIcon>{{ full ? $t('upload.full') : $t('upload.add') }}
          </template>
          <template v-else>
            <ElIcon><Picture v-if="image" /><Paperclip v-else /></ElIcon>
            {{ $t(!multiple && model ? 'upload.replace' : 'upload.choose', { kind }) }}
          </template>
          <span v-if="drag" class="truncate text-xs text-g-500 @max-[300px]:hidden">{{
            $t('upload.drag', { kind })
          }}</span>
        </span>
      </ElUpload>
      <ElButton
        v-if="library"
        link
        type="primary"
        class="justify-self-start self-center first:ml-3"
        :disabled="disabled || full"
        @click="browsing = true"
      >
        {{ $t('upload.center') }}
      </ElButton>
      <span v-if="multiple && limit" class="text-xs whitespace-nowrap text-g-500"
        >{{ entries.length }} / {{ limit }}</span
      >
      <ElTooltip v-if="allowed && config.upload && !$slots.trigger" :content="hint" placement="top">
        <button type="button" class="flex cursor-help text-g-500" :aria-label="hint">
          <ElIcon><InfoFilled /></ElIcon>
        </button>
      </ElTooltip>
    </div>
    <span v-else-if="allowed || !entries.length" class="text-sm text-g-500">
      {{ allowed ? hint : $t('upload.denied') }}
    </span>
    <AttachmentDialog
      v-if="browsing && library && !disabled"
      :existing="entries.map((entry) => entry.saved?.id ?? previews?.[entry.path ?? '']?.id)"
      :kind="image ? 'image' : undefined"
      :multiple="multiple"
      :limit="limit"
      @confirm="select"
      @closed="browsing = false"
    />
    <ul
      v-if="$slots.preview ? pending.length : entries.length"
      class="flex flex-wrap gap-2"
      :class="$slots.trigger ? 'mt-2' : 'order-first'"
    >
      <li
        v-for="(entry, i) in $slots.preview ? pending : entries"
        :key="entry.path ?? 'new-' + i"
        class="flex min-w-0 items-center leading-5"
        :class="
          image && multiple && entry.path
            ? 'w-20 flex-wrap gap-1 text-xs [&_.el-image]:size-20'
            : 'min-h-10 w-full gap-2 rounded-lg bg-g-100 px-3 text-sm'
        "
      >
        <SavedFile
          v-if="entry.path"
          :path="entry.path"
          :file="entry.saved ?? previews?.[entry.path]"
          :image="image"
        />
        <template v-else-if="entry.file">
          <span class="min-w-0 flex-1 truncate" :title="entry.name">{{ entry.name }}</span>
          <template v-if="entry.error">
            <span class="text-danger max-w-1/2 break-words">{{ entry.error }}</span>
            <ElButton
              link
              type="primary"
              :disabled="disabled || !allowed"
              @click="valid(entry.file) && retry(entry)"
              >{{ $t('table.retry') }}</ElButton
            >
          </template>
          <ElProgress v-else-if="entry.request" class="w-1/3" :percentage="entry.progress" />
          <span v-else>{{ $t('upload.waiting') }}</span>
        </template>
        <ElButton
          v-if="!disabled"
          link
          :icon="Close"
          :aria-label="$t('common.remove')"
          @click="remove(entry)"
        />
      </li>
    </ul>
  </div>
</template>

<style scoped>
  .upload-line :deep(.el-upload-dragger) {
    padding: 0;
    background: transparent;
    border: 0;
  }

  .upload-line:has(.is-dragover) {
    border: 1px dashed var(--admin-primary);
  }
</style>
