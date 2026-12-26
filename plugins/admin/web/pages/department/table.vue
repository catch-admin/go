<script setup lang="ts">
  import { $t } from '@/locales'
  import { ElButton, ElSpace } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useTableColumns } from '@/hooks/core/useTableColumns'
  import TreeDeleteButton from '../../components/TreeDeleteButton.vue'
  import EnabledStatus from '../../components/EnabledStatus.vue'
  import type { DepartmentNode } from '../../api'

  defineProps<{
    rows: DepartmentNode[]
    parentIds: ReadonlySet<number>
    loading: boolean
    failed: boolean
    filtering: boolean
  }>()
  const emit = defineEmits<{
    refresh: []
    create: [parentId?: number]
    edit: [department: DepartmentNode]
    change: [department: DepartmentNode, action: 'toggle' | 'delete']
  }>()

  const { hasAction } = useAction()
  const { columns, columnChecks } = useTableColumns<DepartmentNode>(() => [
    { prop: 'name', label: $t('admin.department.name'), minWidth: 190, showOverflowTooltip: true },
    {
      prop: 'principal',
      label: $t('admin.department.principal'),
      minWidth: 100,
      showOverflowTooltip: true,
      formatter: (row) => row.principal || '—'
    },
    {
      prop: 'mobile',
      label: $t('admin.common.phone'),
      minWidth: 140,
      showOverflowTooltip: true,
      formatter: (row) => row.mobile || '—'
    },
    { prop: 'sort', label: $t('admin.common.sort'), width: 70 },
    { prop: 'status', label: $t('admin.common.status'), width: 102, useSlot: true },
    {
      prop: 'created_at',
      label: $t('admin.common.created'),
      width: 175,
      formatter: (row) => formatDateTime(row.created_at)
    },
    {
      prop: 'operation',
      label: $t('admin.common.actions'),
      width: 156,
      fixed: 'right',
      useSlot: true
    }
  ])
</script>

<template>
  <AdminTablePanel
    v-model:column-checks="columnChecks"
    :data="rows"
    :columns="columns"
    :loading="loading"
    :failed="failed"
    :tree="{ defaultExpanded: true, filtering }"
    :error-text="$t('admin.department.load_error')"
    :empty-text="filtering ? $t('admin.department.no_match') : $t('admin.department.empty')"
    @refresh="emit('refresh')"
  >
    <template #toolbar>
      <ElButton
        v-ripple
        v-if="hasAction('permission.departments.store')"
        type="primary"
        :disabled="loading || failed"
        @click="emit('create')"
        >{{ $t('admin.department.new') }}</ElButton
      >
    </template>
    <template #status="{ row }">
      <EnabledStatus
        :editable="hasAction('permission.departments.enable')"
        :status="row.status"
        :label="$t('admin.department.toggle', { name: row.name })"
        :disabled="loading"
        @toggle="emit('change', row, 'toggle')"
      />
    </template>
    <template #operation="{ row }">
      <ElSpace :size="8">
        <TableActionButton
          type="add"
          :title="$t('admin.department.child')"
          compact
          v-if="hasAction('permission.departments.store')"
          @click="emit('create', row.id)"
        />
        <TableActionButton
          type="edit"
          :title="$t('admin.navigation.edit')"
          compact
          v-if="hasAction('permission.departments.update')"
          @click="emit('edit', row)"
        />
        <TreeDeleteButton
          v-if="hasAction('permission.departments.destroy')"
          :has-children="parentIds.has(row.id)"
          :hint="$t('admin.department.move_first')"
          @click="emit('change', row, 'delete')"
        />
      </ElSpace>
    </template>
  </AdminTablePanel>
</template>
