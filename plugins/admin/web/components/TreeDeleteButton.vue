<script setup lang="ts">
  import { ElTooltip } from 'element-plus'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'

  defineProps<{
    hasChildren: boolean
    hint: string
    disabled?: boolean
    loading?: boolean
  }>()
  const emit = defineEmits<{ click: [] }>()
</script>

<template>
  <ElTooltip :disabled="!hasChildren" :content="hint">
    <span>
      <TableActionButton
        type="delete"
        :title="$t('admin.navigation.delete')"
        compact
        :disabled="disabled || hasChildren"
        :loading="loading"
        @click="emit('click')"
      />
    </span>
  </ElTooltip>
</template>
