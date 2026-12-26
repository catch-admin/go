<script setup lang="ts">
  import { $t } from '@/locales'
  import { ElButton, ElMessage } from 'element-plus'
  import { Download } from '@element-plus/icons-vue'
  import { exportExcel } from '@/api/excel'
  import { useRowAction } from '@/hooks/core/useRowAction'

  defineOptions({ name: 'ExcelExport' })
  const props = defineProps<{
    resource: string
    name: string
    filters?: Record<string, unknown>
    disabled?: boolean
  }>()
  const { run, pending } = useRowAction<string>()

  function submit() {
    return run(props.resource, {
      request: (resource) => exportExcel(resource, props.filters),
      onSuccess: ({ task_id }) => {
        ElMessage.success($t('excel.exportQueued', { name: props.name, id: task_id }))
      }
    })
  }
</script>

<template>
  <ElButton :icon="Download" :loading="pending" :disabled="disabled" @click="submit">
    <slot>{{ $t('excel.export') }}</slot>
  </ElButton>
</template>
