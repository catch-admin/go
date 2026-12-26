<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import { ElButton } from 'element-plus'
  import { searchInput } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTable } from '@/hooks/core/useTable'
  import EnabledStatus from '../../components/EnabledStatus.vue'
  import { statusSearchField } from '../../components/formFields'
  import {
    deletePosition,
    getPositions,
    togglePosition,
    type Position,
    type PositionFilters
  } from '../../api'
  import PositionForm from './form.vue'

  defineOptions({ name: 'Position' })

  const { hasAction } = useAction()
  const filters = ref<PositionFilters>({})
  const { visible, data: position, isEdit, openCreate, openEdit, close } = useFormDialog<Position>()
  const { run, pending, isPending } = useRowAction<number>()
  const searchItems = computed(() => [
    searchInput('name', $t('admin.position.label'), $t('admin.position.enter_name')),
    statusSearchField
  ])

  const {
    tableProps,
    columnChecks,
    search,
    resetSearchParams,
    refreshData,
    refreshCreate,
    refreshRemove
  } = useTable({
    core: {
      apiFn: getPositions,
      apiParams: { size: 20 },
      excel: {
        resource: 'positions',
        get name() {
          return $t('admin.account.position')
        },
        import: true,
        export: true
      },
      columnsFactory: () => [
        { prop: 'id', label: 'ID', width: 75 },
        {
          prop: 'name',
          label: $t('admin.position.label'),
          minWidth: 165,
          showOverflowTooltip: true
        },
        {
          prop: 'code',
          label: $t('admin.position.code_label'),
          minWidth: 145,
          showOverflowTooltip: true,
          formatter: (row) => row.code || '—'
        },
        { prop: 'sort', label: $t('admin.common.sort'), width: 80 },
        { prop: 'status', label: $t('admin.common.status'), width: 102, useSlot: true },
        {
          prop: 'description',
          label: $t('admin.position.description_label'),
          minWidth: 210,
          showOverflowTooltip: true,
          formatter: (row) => row.description || '—'
        },
        {
          prop: 'operation',
          label: $t('admin.common.actions'),
          width: 112,
          fixed: 'right',
          useSlot: true
        }
      ]
    }
  })

  function remove(row: Position) {
    return run(row.id, {
      name: 'delete',
      confirm: {
        title: $t('admin.position.delete'),
        action: $t('admin.navigation.delete'),
        message: $t('admin.position.confirm', { name: row.name })
      },
      request: deletePosition,
      success: $t('admin.position.deleted'),
      onSuccess: refreshRemove
    })
  }

  function toggle(row: Position) {
    return run(row.id, {
      name: 'toggle',
      request: togglePosition,
      success: row.status === 1 ? $t('admin.position.disabled') : $t('admin.position.enabled'),
      onSuccess: refreshRemove
    })
  }
</script>

<template>
  <div class="admin-full-height">
    <AdminSearchBar
      v-model="filters"
      :items="searchItems"
      search-on-enter
      @search="search"
      @reset="resetSearchParams"
    />
    <AdminTablePanel
      v-bind="tableProps"
      v-model:column-checks="columnChecks"
      :error-text="$t('admin.position.load_error')"
      :empty-text="$t('admin.position.empty')"
      @refresh="refreshData"
    >
      <template #toolbar>
        <ElButton
          v-ripple
          v-if="hasAction('permission.positions.store')"
          type="primary"
          @click="openCreate()"
        >
          {{ $t('admin.position.new') }}
        </ElButton>
      </template>
      <template #status="{ row }">
        <EnabledStatus
          :editable="hasAction('permission.positions.enable')"
          :status="row.status"
          :label="$t('admin.position.toggle', { name: row.name })"
          :disabled="pending"
          :loading="isPending(row.id, 'toggle')"
          @toggle="toggle(row)"
        />
      </template>
      <template #operation="{ row }">
        <div class="inline-flex items-center gap-2">
          <TableActionButton
            type="edit"
            :title="$t('admin.navigation.edit')"
            compact
            v-if="hasAction('permission.positions.update')"
            :disabled="pending"
            @click="openEdit(row)"
          />
          <TableActionButton
            type="delete"
            :title="$t('admin.navigation.delete')"
            compact
            v-if="hasAction('permission.positions.destroy')"
            :disabled="pending"
            :loading="isPending(row.id, 'delete')"
            @click="remove(row)"
          />
        </div>
      </template>
    </AdminTablePanel>
    <PositionForm
      v-if="visible"
      :position="position"
      @closed="close"
      @saved="isEdit ? refreshRemove() : refreshCreate()"
    />
  </div>
</template>
