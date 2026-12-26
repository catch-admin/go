<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { ElButton, ElSpace } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import { filterTree } from '@/utils/tree'
  import { searchInput } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useTableColumns } from '@/hooks/core/useTableColumns'
  import TreeDeleteButton from '../../components/TreeDeleteButton.vue'
  import type { RoleNode } from '../../api'
  import { dataRangeLabel } from './data-range'

  const props = defineProps<{
    roles: RoleNode[]
    loading: boolean
    loadFailed: boolean
    deletingId: number | null
  }>()
  const emit = defineEmits<{
    refresh: []
    create: []
    createChild: [role: RoleNode]
    edit: [role: RoleNode]
    dataRange: [role: RoleNode]
    remove: [role: RoleNode]
  }>()

  const { hasAction } = useAction()
  const canCreate = computed(() => hasAction('permission.roles.store'))
  const canEdit = computed(() => hasAction('permission.roles.update'))
  const canSetRange = computed(() => hasAction('permission.roles.data-range'))
  const canRemove = computed(() => hasAction('permission.roles.destroy'))

  const showSearch = shallowRef(true)
  const searchForm = ref({ keyword: '' })
  const keyword = shallowRef('')
  const searchItems = computed(() => [
    searchInput('keyword', $t('admin.assignment.roles'), $t('admin.role.search'))
  ])

  const visibleRoles = computed(() => {
    const term = keyword.value
    if (!term) return props.roles
    return filterTree(
      props.roles,
      (role) => role.name.toLowerCase().includes(term) || role.code.toLowerCase().includes(term),
      { keepDescendants: true }
    )
  })

  const { columnChecks, columns } = useTableColumns<RoleNode>(() => [
    { prop: 'name', label: $t('admin.role.name'), minWidth: 220, showOverflowTooltip: true },
    { prop: 'code', label: $t('admin.role.code'), minWidth: 160, showOverflowTooltip: true },
    {
      prop: 'data_range',
      label: $t('admin.role.scope'),
      minWidth: 155,
      showOverflowTooltip: true,
      formatter: (row) => dataRangeLabel(row.data_range)
    },
    {
      prop: 'created_at',
      label: $t('admin.common.created'),
      width: 170,
      formatter: (row) => formatDateTime(row.created_at)
    },
    {
      prop: 'updated_at',
      label: $t('admin.common.updated'),
      width: 170,
      formatter: (row) => formatDateTime(row.updated_at)
    },
    {
      prop: 'operation',
      label: $t('admin.common.actions'),
      useSlot: true,
      width: canSetRange.value ? 196 : 156,
      fixed: 'right'
    }
  ])
</script>

<template>
  <AdminSearchBar
    v-show="showSearch"
    v-model="searchForm"
    :items="searchItems"
    search-on-enter
    @search="keyword = $event.keyword?.trim().toLowerCase() || ''"
    @reset="keyword = ''"
  />

  <AdminTablePanel
    v-model:column-checks="columnChecks"
    v-model:show-search-bar="showSearch"
    :data="visibleRoles"
    :columns="columns"
    :loading="loading"
    :failed="loadFailed"
    :tree="{ filtering: !!keyword }"
    :error-text="$t('admin.role.load_error')"
    :empty-text="keyword ? $t('admin.role.no_match') : $t('admin.role.empty')"
    @refresh="emit('refresh')"
  >
    <template #toolbar>
      <ElButton
        v-ripple
        v-if="canCreate"
        type="primary"
        :disabled="loading || loadFailed"
        @click="emit('create')"
      >
        {{ $t('admin.role.new') }}
      </ElButton>
    </template>
    <template #operation="{ row }">
      <ElSpace :size="8">
        <TableActionButton
          type="add"
          :title="$t('admin.role.child')"
          compact
          v-if="canCreate"
          :disabled="loading"
          @click="emit('createChild', row)"
        />
        <TableActionButton
          type="edit"
          :title="$t('admin.navigation.edit')"
          compact
          v-if="canEdit"
          :disabled="loading"
          @click="emit('edit', row)"
        />
        <TableActionButton
          v-if="canSetRange"
          type="view"
          icon="ri:shield-keyhole-line"
          :title="$t('admin.role.scope')"
          compact
          :disabled="loading"
          @click="emit('dataRange', row)"
        />
        <TreeDeleteButton
          v-if="canRemove"
          :has-children="!!row.children.length"
          :hint="$t('admin.role.move_first')"
          :disabled="loading || deletingId !== null"
          :loading="deletingId === row.id"
          @click="emit('remove', row)"
        />
      </ElSpace>
    </template>
  </AdminTablePanel>
</template>
