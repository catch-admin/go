<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import {
    ElDialog,
    ElFormItem,
    ElSelect,
    ElOption,
    ElInputNumber,
    ElInputTag,
    ElSwitch
  } from 'element-plus'
  import type { SettingsResponse, SystemSettings } from '../../api'

  const draft = defineModel<SystemSettings>({ required: true })
  const model = computed(() => draft.value.operation_log)
  defineProps<{ saved: SettingsResponse }>()
  const retention = computed(
    () =>
      [
        { key: 'operation_retention_days', label: $t('system.logging.operation_days') },
        { key: 'login_retention_days', label: $t('system.logging.login_days') }
      ] as const
  )
  const skipExample = computed(
    () =>
      !model.value.methods.includes('PUT') ||
      model.value.exclude_actions.includes('permission.admins.update')
  )
  const visible = defineModel<boolean>('preview', { required: true })
  const disabled = computed(() => !model.value.enabled || !model.value.record_params)
  const sample = { username: 'demo', email: '***', mobile: '***' }
  const preview = computed(() => {
    const fields = Object.entries(sample).filter(
      ([key]) => !model.value.exclude_fields.some((field) => key.includes(field.toLowerCase()))
    )
    if (disabled.value || skipExample.value || !fields.length) return null
    const values = Object.fromEntries(fields)
    const bytes = new TextEncoder().encode(JSON.stringify(values)).length
    if (bytes > model.value.max_bytes) {
      return { _truncated: true, _original_bytes: bytes, _field_count: fields.length }
    }
    return values
  })
  const caption = computed(() => {
    if (!model.value.enabled) return $t('system.logging.no_records')
    if (skipExample.value) return $t('system.logging.excluded')
    if (disabled.value) return $t('system.logging.no_params')
    if (!preview.value) return $t('system.logging.filtered')
    if (preview.value._truncated) return $t('system.logging.truncated')
    return $t('system.logging.match')
  })
</script>

<template>
  <div class="grid gap-x-5 sm:grid-cols-2">
    <ElFormItem :label="$t('system.logging.enable')" prop="enabled">
      <ElSwitch v-model="model.enabled" :aria-label="$t('system.logging.enable')" />
      <p class="hint w-full">{{ $t('system.logging.audit_hint') }}</p>
    </ElFormItem>
    <ElFormItem :label="$t('system.logging.params')" prop="record_params">
      <ElSwitch
        v-model="model.record_params"
        :disabled="!model.enabled || undefined"
        :aria-label="$t('system.logging.params')"
      />
      <p class="hint w-full">{{ $t('system.logging.redaction') }}</p>
    </ElFormItem>
  </div>
  <ElFormItem
    :label="$t('system.logging.methods')"
    prop="methods"
    :rules="{ required: true, message: $t('system.logging.methods_required') }"
  >
    <ElInputTag
      v-model="model.methods"
      :disabled="!model.enabled || undefined"
      :placeholder="$t('system.logging.methods_hint')"
    />
  </ElFormItem>
  <ElFormItem :label="$t('system.logging.exclude')" prop="exclude_actions">
    <ElSelect
      v-model="model.exclude_actions"
      multiple
      clearable
      filterable
      :multiple-limit="256"
      :disabled="!model.enabled || undefined"
      :placeholder="$t('system.logging.choose_actions')"
    >
      <ElOption v-for="action in saved.log_actions" :key="action" :label="action" :value="action" />
    </ElSelect>
    <p class="hint">{{ $t('system.logging.exclude_hint') }}</p>
  </ElFormItem>
  <div class="grid gap-x-5 sm:grid-cols-2">
    <ElFormItem
      :label="$t('system.logging.size')"
      prop="max_bytes"
      :rules="{ required: true, message: $t('system.logging.size_required') }"
    >
      <ElInputNumber
        v-model="model.max_bytes"
        :disabled="disabled || undefined"
        :min="1"
        :max="65536"
        :precision="0"
        controls-position="right"
      />
    </ElFormItem>
    <ElFormItem
      :label="$t('system.logging.slow')"
      prop="slow_ms"
      :rules="{ required: true, message: $t('system.logging.slow_required') }"
    >
      <ElInputNumber
        v-model="model.slow_ms"
        :min="0"
        :max="86400000"
        :precision="0"
        controls-position="right"
      />
      <p class="hint w-full">{{ $t('system.logging.slow_hint') }}</p>
    </ElFormItem>
  </div>
  <ElFormItem :label="$t('system.logging.fields')" prop="exclude_fields">
    <ElInputTag
      v-model="model.exclude_fields"
      :disabled="disabled || undefined"
      :max="64"
      :maxlength="128"
      :placeholder="$t('system.logging.fields_hint')"
    />
  </ElFormItem>
  <div class="grid gap-x-5 sm:grid-cols-2">
    <ElFormItem
      v-for="item in retention"
      :key="item.key"
      :label="item.label"
      :prop="item.key"
      :rules="{ required: true, message: $t('system.logging.retention_required') }"
    >
      <ElInputNumber
        v-model="model[item.key]"
        :min="0"
        :max="3650"
        :precision="0"
        controls-position="right"
      />
    </ElFormItem>
  </div>
  <p class="-mt-3 mb-5 text-sm text-g-600">{{ $t('system.logging.retention_hint') }}</p>
  <ElDialog
    v-model="visible"
    :title="$t('system.logging.preview')"
    width="min(92vw, 560px)"
    append-to-body
  >
    <p class="mb-4">{{ $t('system.logging.preview_hint') }}</p>
    <pre v-if="preview">{{ JSON.stringify(preview, null, 2) }}</pre>
    <p class="text-sm text-g-600" role="status">{{ caption }}</p>
  </ElDialog>
</template>

<style scoped>
  pre {
    min-height: 192px;
    padding: 24px;
    margin-bottom: 14px;
    border: 1px solid var(--default-border);
    border-radius: 10px;
    font-size: 13px;
    line-height: 2;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    background: var(--admin-gray-100);
    color: var(--admin-gray-800);
  }
</style>
