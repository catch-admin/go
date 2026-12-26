<script setup lang="ts">
  import { ElSwitch, ElTag } from 'element-plus'

  defineProps<{
    status: 1 | 2
    editable?: boolean
    label?: string
    disabled?: boolean
    loading?: boolean
  }>()
  const emit = defineEmits<{ toggle: [] }>()
</script>

<template>
  <ElSwitch
    v-if="editable"
    :model-value="status === 1"
    :aria-label="label"
    :disabled="disabled"
    :loading="loading"
    inline-prompt
    :active-text="$t('admin.common.status_on')"
    :inactive-text="$t('admin.common.status_off')"
    @change="emit('toggle')"
  />
  <ElTag v-else :type="status === 1 ? 'success' : 'info'">
    {{ status === 1 ? $t('admin.common.status_on') : $t('admin.common.status_off') }}
  </ElTag>
</template>
