<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onDeactivated, ref, watchEffect } from 'vue'
  import { ElAlert, ElButton, ElDialog, ElMessageBox, ElTag } from 'element-plus'
  import { Tickets } from '@element-plus/icons-vue'
  import FileSaver from 'file-saver'
  import { useTable } from '@/hooks/core/useTable'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { formatDateTime } from '@/utils/date'
  import AdminTable from '@/components/core/tables/admin-table/index.vue'
  import { downloadExcelTask, getExcelTasks, type ExcelTask } from '@/api/excel'

  defineOptions({ name: 'ExcelRecords' })
  const visible = ref(false)
  function open() {
    visible.value = true
  }
  const states = computed(
    () =>
      ({
        1: { label: $t('excel.waiting'), type: 'info' },
        2: { label: $t('excel.running'), type: 'primary' },
        3: { label: $t('excel.completed'), type: 'success' },
        4: { label: $t('excel.failed'), type: 'danger' }
      }) as const
  )
  const state = (row: ExcelTask) => states.value[row.status]
  const { run, pending, isPending } = useRowAction<number>()
  const { tableProps, data, loading, search, refreshSoft, cancelRequest } = useTable({
    core: {
      immediate: false,
      apiFn: getExcelTasks,
      apiParams: { size: 10 },
      columnsFactory: () => [
        { prop: 'id', label: $t('excel.id'), width: 100 },
        { prop: 'name', label: $t('excel.name'), minWidth: 130 },
        {
          prop: 'type',
          label: $t('excel.type'),
          width: 85,
          formatter: (row) => (row.type === 'import' ? $t('excel.import') : $t('excel.export'))
        },
        { prop: 'status', label: $t('excel.status'), width: 110, useSlot: true },
        { prop: 'total', label: $t('excel.processed'), width: 100 },
        { prop: 'succeeded', label: $t('excel.success'), width: 95 },
        { prop: 'failed', label: $t('excel.fail'), width: 95 },
        {
          prop: 'created_at',
          label: $t('excel.created'),
          width: 180,
          formatter: (row) => formatDateTime(row.created_at)
        },
        { prop: 'operation', label: $t('excel.actions'), width: 140, fixed: 'right', useSlot: true }
      ]
    }
  })

  onDeactivated(() => {
    visible.value = false
  })

  watchEffect((cleanup) => {
    if (
      !visible.value ||
      loading.value ||
      !data.value.some((row) => row.status === 1 || row.status === 2)
    )
      return
    const timer = setTimeout(refreshSoft, 3000)
    cleanup(() => clearTimeout(timer))
  })

  function download(row: ExcelTask) {
    return run(row.id, {
      request: downloadExcelTask,
      onSuccess: (blob) =>
        FileSaver.saveAs(blob, row.name + (row.type === 'import' ? $t('excel.suffix') : '.xlsx'))
    })
  }
</script>

<template>
  <slot :open="open" :download="download" :pending="pending" :is-pending="isPending">
    <ElButton :icon="Tickets" @click="open">{{ $t('excel.history') }}</ElButton>
  </slot>
  <ElDialog
    v-model="visible"
    :title="$t('excel.history')"
    width="min(1040px, 96vw)"
    append-to-body
    destroy-on-close
    @open="search()"
    @close="cancelRequest"
  >
    <ElAlert
      v-if="tableProps.failed"
      :title="$t('excel.loadFailed')"
      type="error"
      :closable="false"
    >
      <ElButton link type="primary" @click="refreshSoft">{{ $t('table.retry') }}</ElButton>
    </ElAlert>
    <AdminTable
      v-else
      v-bind="tableProps"
      :show-table-header="false"
      height="min(52vh, 460px)"
      empty-height="220px"
      :empty-text="$t('excel.empty')"
    >
      <template #status="{ row }">
        <ElTag :type="state(row).type">{{ state(row).label }}</ElTag>
      </template>
      <template #operation="{ row }">
        <ElButton
          v-if="row.can_download"
          link
          type="primary"
          :disabled="pending"
          :loading="isPending(row.id)"
          @click="download(row)"
        >
          {{ row.type === 'import' ? $t('notice.corrections') : $t('notice.download') }}
        </ElButton>
        <ElButton
          v-else-if="row.error"
          link
          type="danger"
          @click="ElMessageBox.alert(row.error, $t('excel.reason'))"
          >{{ $t('excel.viewReason') }}</ElButton
        >
        <span v-else-if="row.file_expired" class="text-g-600">{{ $t('excel.expired') }}</span>
        <span v-else>—</span>
      </template>
    </AdminTable>
    <template #footer>
      <ElButton :loading="loading" @click="refreshSoft">{{ $t('common.refresh') }}</ElButton>
      <ElButton @click="visible = false">{{ $t('common.close') }}</ElButton>
    </template>
  </ElDialog>
</template>
