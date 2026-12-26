<script setup lang="ts">
  import { computed, shallowRef, watch } from 'vue'
  import { ElButton, useFormItem } from 'element-plus'
  import { Paperclip } from '@element-plus/icons-vue'
  import { kinds } from '@/api/file'
  import { useAction } from '@/hooks/core/useAction'
  import { bytes } from '@/utils/format'
  import type { Attachment, SelectedAttachment } from './attachments'
  import AttachmentDialog from './dialog.vue'
  import Thumbnail from './thumbnail.vue'

  defineOptions({ name: 'AttachmentPicker' })
  const props = defineProps<{
    kind?: Attachment['kind']
    multiple?: boolean
    limit?: number
    disabled?: boolean
  }>()
  const model = defineModel<string | string[]>()
  const { form, formItem } = useFormItem()
  const { hasAction } = useAction()
  const open = shallowRef(false)
  const metadata = shallowRef(new Map<string, SelectedAttachment>())
  const paths = computed(() =>
    Array.isArray(model.value) ? [...new Set(model.value)] : model.value ? [model.value] : []
  )
  const allowed = computed(
    () => hasAction('permission.files.index') && hasAction('permission.files.show')
  )
  const disabled = computed(() => props.disabled || form?.disabled || !allowed.value)
  const full = computed(
    () => props.multiple && props.limit != null && paths.value.length >= props.limit
  )
  const items = computed(() =>
    paths.value.map((path) => ({ path, file: metadata.value.get(path) }))
  )

  watch(paths, (current) => {
    metadata.value = new Map([...metadata.value].filter(([path]) => current.includes(path)))
  })
  watch(model, () => formItem?.validate('change').catch(() => {}), { flush: 'post' })
  watch(disabled, (value) => {
    if (value) open.value = false
  })

  function confirm(files: SelectedAttachment[]) {
    if (disabled.value || full.value || !files.length) return
    const next = new Map(metadata.value)
    const result = new Set(props.multiple ? paths.value : [])
    for (const file of files) {
      if (!file.object_key || (props.kind && file.kind !== props.kind)) return
      next.set(file.object_key, file)
      result.add(file.object_key)
    }
    if (props.multiple && props.limit != null && result.size > props.limit) return
    metadata.value = next
    model.value = props.multiple ? [...result] : files[0].object_key
  }

  function remove(path: string) {
    if (disabled.value) return
    model.value = props.multiple ? paths.value.filter((value) => value !== path) : undefined
  }
</script>
<template>
  <div class="attachment-picker">
    <div class="controls">
      <ElButton
        v-if="allowed"
        :icon="Paperclip"
        :disabled="disabled || full"
        @click="open = true"
        >{{
          !multiple && paths.length ? $t('attachment.change') : $t('attachment.choose')
        }}</ElButton
      >
      <span v-else>{{ $t('attachment.denied') }}</span>
      <span v-if="allowed" class="hint">
        {{ kind ? $t('attachment.only', { kind: kinds[kind] }) + ' · ' : ''
        }}{{
          multiple
            ? $t('attachment.selected', {
                amount: limit == null ? paths.length : paths.length + ' / ' + limit
              })
            : $t('attachment.single')
        }}
      </span>
    </div>
    <ul v-if="items.length" class="chosen">
      <li v-for="{ path, file } in items" :key="path">
        <Thumbnail v-if="file && allowed" :file="file" class="icon" />
        <div class="details">
          <span class="name" :title="file?.display_name ?? path">{{
            file?.display_name || file?.original_name || path
          }}</span>
          <span class="secondary" v-if="file"
            >{{ file.folder_name }} · {{ bytes(file.size_bytes) }}</span
          >
        </div>
        <ElButton v-if="!disabled" link type="danger" @click="remove(path)">{{
          $t('common.remove')
        }}</ElButton>
      </li>
    </ul>
    <AttachmentDialog
      v-if="open && !disabled"
      :existing="items.map(({ file }) => file?.id)"
      :multiple="multiple"
      :limit="limit"
      :kind="kind"
      @closed="open = false"
      @confirm="confirm"
    />
  </div>
</template>
<style scoped>
  .attachment-picker {
    width: 100%;
    min-width: 0;
  }

  .controls,
  .chosen li {
    display: flex;
    gap: 12px;
    align-items: center;
  }

  .controls {
    flex-wrap: wrap;
    font-size: 13px;
    color: var(--admin-gray-600);
  }

  .chosen {
    display: grid;
    gap: 8px;
    padding: 0;
    margin: 12px 0 0;
    list-style: none;
  }

  .chosen li {
    min-width: 0;
    padding: 10px 12px;
    border: 1px solid var(--default-border);
    border-radius: 8px;
  }

  .details {
    flex: 1;
    min-width: 0;
  }

  .name,
  .secondary {
    display: block;
    overflow: hidden;
    line-height: 1.55;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .name {
    font-size: 14px;
    font-weight: 500;
    color: var(--admin-gray-900);
  }

  .secondary {
    font-size: 12px;
    color: var(--admin-gray-600);
  }

  .icon {
    width: 44px;
    height: 42px;
  }
</style>
