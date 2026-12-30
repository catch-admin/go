<script setup lang="ts">
  import { ElAlert, ElButton, ElCard, type TableProps } from 'element-plus'
  import { computed, mergeProps, onActivated, onDeactivated, useAttrs } from 'vue'
  import { useI18n } from 'vue-i18n'
  import { useTableRefresh } from '@/hooks/core/useTable'
  import { useTreeExpansion } from '@/hooks/core/useTreeExpansion'
  import { useAction } from '@/hooks/core/useAction'
  import ExcelImport from '../../forms/excel-import/index.vue'
  import ExcelExport from '../../forms/excel-export/index.vue'
  import ExcelRecords from '../../forms/excel-records/index.vue'
  import type { ColumnOption, ExcelOptions } from '@/types/component'
  import AdminTable from '../admin-table/index.vue'
  import TableToolbar from '../table-toolbar/index.vue'

  defineOptions({ name: 'AdminTablePanel', inheritAttrs: false })
  type Row = Record<string, any>
  const props = withDefaults(
    defineProps<{
      data: Row[]
      columns?: ColumnOption[]
      excel?: ExcelOptions & { filters?: Record<string, unknown> }
      loading?: boolean
      failed?: boolean
      errorText?: string
      rowKey?: TableProps<Row>['rowKey']
      treeProps?: TableProps<Row>['treeProps']
      tree?: boolean | { defaultExpanded?: boolean; filtering?: boolean }
    }>(),
    { rowKey: 'id' }
  )
  const columnChecks = defineModel<ColumnOption[]>('columnChecks')
  const showSearchBar = defineModel<boolean>('showSearchBar', { default: undefined })
  const emit = defineEmits<{ refresh: [] }>()
  type TableSlots = InstanceType<typeof AdminTable>['$slots']
  type ColumnScope = Parameters<NonNullable<TableSlots[string]>>[0] & { label?: string }
  defineSlots<{
    toolbar?(): unknown
    [name: string]: ((scope: ColumnScope) => unknown) | undefined
  }>()

  // 分页表格由 useTable 刷新，非分页表格沿用工具栏的刷新事件。
  const attrs = useAttrs()
  let active = true
  onActivated(() => {
    active = true
  })
  onDeactivated(() => {
    active = false
  })
  useTableRefresh().on(() => {
    if (active && !attrs.pagination) emit('refresh')
  })

  const { t } = useI18n()
  const { hasAction } = useAction()
  function canExcel(action: 'import' | 'export') {
    const excel = props.excel
    if (!excel) return false
    const option = excel[action]
    if (!option) return false
    return hasAction(typeof option === 'string' ? option : `permission.${excel.resource}.${action}`)
  }
  const canImport = computed(() => canExcel('import'))
  const canExport = computed(() => canExcel('export'))

  const { expandedKeys, hasBranches, allExpanded, toggleAll, onExpandChange } = useTreeExpansion(
    () => (props.tree ? props.data : []),
    () => ({
      rowKey: props.rowKey,
      children: props.treeProps?.children,
      loading: props.loading,
      ...(typeof props.tree === 'object' ? props.tree : {})
    })
  )
</script>

<template>
  <ElCard class="admin-table-card">
    <TableToolbar
      v-model:columns="columnChecks"
      v-model:show-search-bar="showSearchBar"
      :loading="loading"
      :layout="columnChecks ? undefined : 'refresh,size,fullscreen,settings'"
      :show-zebra="!tree"
      @refresh="emit('refresh')"
    >
      <template #left>
        <slot name="toolbar" />
        <ElButton v-if="tree" :disabled="loading || failed || !hasBranches" @click="toggleAll">
          {{ t(allExpanded ? 'table.collapseAll' : 'table.expandAll') }}
        </ElButton>
      </template>
      <template #tools>
        <div
          v-if="excel && (canImport || canExport)"
          class="flex flex-wrap items-center gap-y-2 md:ml-auto md:mr-2 max-md:mt-3"
        >
          <ExcelImport v-if="canImport" :resource="excel.resource" :name="excel.name" />
          <ExcelExport
            v-if="canExport"
            :resource="excel.resource"
            :name="excel.name"
            :filters="excel.filters"
            :disabled="loading || failed"
          />
          <ExcelRecords />
        </div>
      </template>
    </TableToolbar>
    <ElAlert
      v-if="failed"
      type="error"
      :title="errorText || t('table.loadFailed')"
      :closable="false"
      show-icon
    >
      <ElButton link type="primary" :disabled="loading" @click="emit('refresh')">
        {{ t('table.retry') }}
      </ElButton>
    </ElAlert>
    <AdminTable
      v-else
      v-bind="
        tree
          ? mergeProps($attrs, { stripe: false, expandRowKeys: expandedKeys, onExpandChange })
          : $attrs
      "
      :data="data"
      :columns="columns"
      :loading="loading"
      :row-key="rowKey"
      :tree-props="treeProps"
    >
      <template
        v-for="key in Object.keys($slots).filter((key) => key !== 'toolbar')"
        #[key]="scope"
      >
        <slot :name="key" v-bind="scope" />
      </template>
    </AdminTable>
  </ElCard>
</template>
