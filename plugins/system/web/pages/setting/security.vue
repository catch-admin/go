<script setup lang="ts">
  import { computed } from 'vue'
  import { ElCheckbox, ElFormItem, ElInputNumber, ElInputTag } from 'element-plus'
  import type { SystemSettings } from '../../api'

  defineOptions({ inheritAttrs: false })
  const draft = defineModel<SystemSettings>({ required: true })
  const model = computed(() => draft.value.security)
</script>

<template>
  <div class="grid grid-cols-1 gap-x-6 sm:grid-cols-2">
    <ElFormItem
      :label="$t('system.security.min_length')"
      prop="min_length"
      :rules="{ required: true, message: $t('system.security.length_required') }"
    >
      <ElInputNumber
        v-model="model.min_length"
        :min="8"
        :max="72"
        :precision="0"
        controls-position="right"
      />
      <p class="hint w-full">{{ $t('system.security.max_length') }}</p>
    </ElFormItem>
  </div>
  <ElFormItem :label="$t('system.security.requirements')">
    <div class="flex flex-wrap">
      <ElCheckbox v-model="model.require_uppercase">{{ $t('system.security.upper') }}</ElCheckbox>
      <ElCheckbox v-model="model.require_lowercase">{{ $t('system.security.lower') }}</ElCheckbox>
      <ElCheckbox v-model="model.require_digit">{{ $t('system.security.digits') }}</ElCheckbox>
      <ElCheckbox v-model="model.require_symbol">{{ $t('system.security.special') }}</ElCheckbox>
    </div>
  </ElFormItem>
  <div class="grid grid-cols-1 gap-x-6 sm:grid-cols-2">
    <ElFormItem
      :label="$t('system.security.failures')"
      prop="lock_attempts"
      :rules="{ required: true, message: $t('system.security.failures_required') }"
    >
      <ElInputNumber
        v-model="model.lock_attempts"
        :min="0"
        :max="100"
        :precision="0"
        controls-position="right"
      />
      <p class="hint w-full">{{ $t('system.security.failures_hint') }}</p>
    </ElFormItem>
    <ElFormItem
      :label="$t('system.security.lockout')"
      prop="lock_minutes"
      :rules="{ required: true, message: $t('system.security.lockout_required') }"
    >
      <ElInputNumber
        v-model="model.lock_minutes"
        :disabled="!model.lock_attempts || undefined"
        :min="1"
        :max="1440"
        :precision="0"
        controls-position="right"
      />
    </ElFormItem>
  </div>
  <ElFormItem :label="$t('system.security.allowlist')" prop="ip_allowlist">
    <ElInputTag
      v-model="model.ip_allowlist"
      :max="128"
      :maxlength="64"
      :placeholder="$t('system.security.ip_hint')"
    />
    <p class="hint">{{ $t('system.security.allowlist_hint') }}</p>
  </ElFormItem>
</template>
