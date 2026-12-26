<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import { ElButton, ElTag } from 'element-plus'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTable } from '@/hooks/core/useTable'
  import { searchInput } from '@/utils/form/fields'
  import EnabledStatus from '@plugins/admin/web/components/EnabledStatus.vue'
  import { statusSearchField } from '@plugins/admin/web/components/formFields'
  import { dictTagType } from '../../components/dictOptions'
  import {
    deleteDictItem,
    getDictItems,
    setDictItemStatus,
    type Dict,
    type DictItem,
    type DictItemFilters
  } from '../../api'
  import ItemForm from './item-form.vue'

  const { dict } = defineProps<{ dict: Dict }>()
  const { hasAction } = useAction()
  const { visible, data: item, isEdit, openCreate, openEdit, close } = useFormDialog<DictItem>()
  const { run, pending, isPending } = useRowAction<number>()
  const filters = ref<DictItemFilters>({})
  const searchItems = computed(() => [
    searchInput('label', $t('system.dict.label'), $t('system.dict.search_item')),
    searchInput('value', $t('system.dict.value'), $t('system.dict.exact')),
    statusSearchField
  ])
  const {
    tableProps,
    columnChecks,
    search,
    resetSearchParams,
    refreshData,
    refreshCreate,
    refreshRemove: refreshAfterChange
  } = useTable({
    core: {
      apiFn: (params: Api.Common.CommonSearchParams & DictItemFilters, signal?: AbortSignal) =>
        getDictItems(dict.id, params, signal),
      apiParams: { size: 10 },
      columnsFactory: () => [
        {
          prop: 'label',
          label: $t('system.dict.label'),
          minWidth: 146,
          useSlot: true,
          showOverflowTooltip: true
        },
        { prop: 'value', label: $t('system.dict.value'), minWidth: 115, showOverflowTooltip: true },
        { prop: 'sort', label: $t('system.dict.order'), width: 76 },
        { prop: 'status', label: $t('system.ui.status'), width: 92, useSlot: true },
        {
          prop: 'description',
          label: $t('system.ui.notes'),
          minWidth: 132,
          showOverflowTooltip: true,
          formatter: (row) => row.description || '—'
        },
        {
          prop: 'operation',
          label: $t('system.ui.actions'),
          width: 112,
          fixed: 'right',
          useSlot: true,
          visible:
            hasAction('permission.dict-items.update') || hasAction('permission.dict-items.destroy')
        }
      ]
    }
  })

  function toggle(row: DictItem) {
    const status = row.status === 1 ? 2 : 1
    return run(row.id, {
      name: 'toggle',
      request: (id) => setDictItemStatus(dict.id, id, status),
      success: status === 1 ? $t('system.dict.item_enabled') : $t('system.dict.item_disabled'),
      onSuccess: refreshAfterChange
    })
  }

  function remove(row: DictItem) {
    return run(row.id, {
      name: 'delete',
      confirm: {
        title: $t('system.navigation.delete_item'),
        action: $t('system.ui.confirm_delete'),
        message: $t('system.dict.confirm_item_delete', { label: row.label, value: row.value })
      },
      request: (id) => deleteDictItem(dict.id, id),
      success: $t('system.dict.item_deleted'),
      onSuccess: refreshAfterChange
    })
  }
</script>

<template>
  <AdminSearchBar
    v-model="filters"
    :items="searchItems"
    :sanitize-output="{ removeEmptyRichText: false }"
    search-on-enter
    @search="search"
    @reset="resetSearchParams"
  />
  <AdminTablePanel
    v-bind="tableProps"
    v-model:column-checks="columnChecks"
    :pagination-options="{ layout: 'total, prev, pager, next, sizes', pagerCount: 5 }"
    :error-text="$t('system.dict.items_failed')"
    :empty-text="$t('system.dict.items_empty')"
    @refresh="refreshData"
  >
    <template #toolbar>
      <ElButton
        v-if="hasAction('permission.dict-items.store')"
        v-ripple
        type="primary"
        @click="openCreate()"
      >
        {{ $t('system.navigation.add_item') }}
      </ElButton>
    </template>
    <template #label="{ row }">
      <ElTag v-if="row.tag_type" :type="dictTagType(row.tag_type)">{{ row.label }}</ElTag>
      <span v-else>{{ row.label }}</span>
    </template>
    <template #status="{ row }">
      <EnabledStatus
        :editable="hasAction('permission.dict-items.enable')"
        :status="row.status"
        :label="$t('system.ui.enabled_state', { name: row.label })"
        :disabled="pending"
        :loading="isPending(row.id, 'toggle')"
        @toggle="toggle(row)"
      />
    </template>
    <template #operation="{ row }">
      <div class="inline-flex items-center gap-2">
        <TableActionButton
          v-if="hasAction('permission.dict-items.update')"
          type="edit"
          :title="$t('system.navigation.edit_item')"
          compact
          :disabled="pending"
          @click="openEdit(row)"
        />
        <TableActionButton
          v-if="hasAction('permission.dict-items.destroy')"
          type="delete"
          :title="$t('system.navigation.delete_item')"
          compact
          :disabled="pending"
          :loading="isPending(row.id, 'delete')"
          @click="remove(row)"
        />
      </div>
    </template>
  </AdminTablePanel>
  <ItemForm
    v-if="visible"
    :dict="dict"
    :item="item"
    @closed="close"
    @saved="isEdit ? refreshAfterChange() : refreshCreate()"
  />
</template>
