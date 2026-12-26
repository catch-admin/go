<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { ElButton, ElTag, ElTooltip } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import { branchIds, filterTree } from '@/utils/tree'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { searchInput, searchSelect } from '@/utils/form/fields'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTableColumns } from '@/hooks/core/useTableColumns'
  import { MenuType } from '@/types/menu'
  import { refreshNavigation } from '@/router'
  import TreeDeleteButton from '../../components/TreeDeleteButton.vue'
  import EnabledStatus from '../../components/EnabledStatus.vue'
  import { statusSearchField } from '../../components/formFields'
  import { deleteMenu, getMenus, menuTypeOptions, menuTypes, type MenuNode } from '../../api'
  import MenuForm from './form.vue'

  defineOptions({ name: 'Menus' })

  const { hasAction } = useAction()
  const { data, loading, failed, load } = useAsyncList(getMenus, { menus: [], keys: [] })
  const nodes = computed(() => data.value.menus)
  const { run, pending, isPending } = useRowAction<number>()
  const filters = ref({})
  const applied = shallowRef<{ keyword?: string; type?: MenuType; status?: number }>({})
  const searchItems = computed(() => [
    searchInput('keyword', $t('admin.menu.page'), $t('admin.menu.search')),
    searchSelect('type', $t('admin.common.type'), $t('admin.menu.all_types'), menuTypeOptions),
    statusSearchField
  ])
  const canCreate = computed(() => hasAction('permission.menus.store'))
  const canEdit = computed(() => hasAction('permission.menus.update'))
  const canDelete = computed(() => hasAction('permission.menus.destroy'))
  const typeColors = {
    [MenuType.Directory]: 'info',
    [MenuType.Page]: 'primary',
    [MenuType.Action]: 'danger',
    [MenuType.Iframe]: 'success',
    [MenuType.External]: 'warning'
  } as const
  const {
    data: target,
    openCreate,
    openEdit,
    close
  } = useFormDialog<{
    node?: MenuNode
    parent?: MenuNode
  }>()
  const filtering = computed(
    () => !!(applied.value.keyword?.trim() || applied.value.type || applied.value.status)
  )

  const filtered = computed(() => {
    if (!filtering.value) return nodes.value
    const { keyword, type, status } = applied.value
    const term = keyword?.trim().toLowerCase() || ''
    return filterTree(
      nodes.value,
      (node) =>
        (!type || type === node.type) &&
        (!status || status === node.status) &&
        [
          node.title,
          formatMenuTitle(node.title),
          node.name,
          node.path,
          node.meta?.link,
          node.permission_key,
          node.plugin_id
        ].some((value) => value?.toLowerCase().includes(term))
    )
  })
  // 删除保护始终以完整菜单树为准，包括筛选隐藏的下级。
  const parentIds = computed(() => new Set(branchIds(nodes.value)))

  async function onMenuChanged() {
    await Promise.all([load(), refreshNavigation()])
  }

  function remove(node: MenuNode) {
    return run(node.id, {
      confirm: {
        title: $t('admin.menu.delete'),
        action: $t('admin.navigation.delete'),
        message: $t('admin.menu.confirm', { name: formatMenuTitle(node.title) })
      },
      request: deleteMenu,
      success: $t('admin.menu.deleted'),
      onSuccess: onMenuChanged
    })
  }

  const { columns, columnChecks } = useTableColumns<MenuNode>(() => [
    {
      prop: 'title',
      label: $t('admin.menu.name'),
      formatter: (row) => formatMenuTitle(row.title),
      minWidth: 185,
      showOverflowTooltip: true
    },
    { prop: 'icon', label: $t('admin.menu.icon_label'), width: 65, align: 'center', useSlot: true },
    { prop: 'type', label: $t('admin.common.type'), width: 108, useSlot: true },
    {
      prop: 'path',
      label: $t('admin.menu.path_or_link'),
      minWidth: 180,
      showOverflowTooltip: true,
      formatter: (row) => row.meta?.link || row.path || '—'
    },
    {
      prop: 'permission_key',
      label: $t('admin.menu.permission_key'),
      minWidth: 190,
      showOverflowTooltip: true
    },
    { prop: 'status', label: $t('admin.common.status'), width: 108, useSlot: true },
    { prop: 'sort', label: $t('admin.common.sort'), width: 70 },
    {
      prop: 'plugin_id',
      label: $t('admin.common.plugin'),
      minWidth: 112,
      formatter: (row) => row.plugin_id || $t('admin.menu.custom')
    },
    {
      prop: 'updated_at',
      label: $t('admin.common.updated'),
      width: 175,
      formatter: (row) => formatDateTime(row.updated_at)
    },
    {
      prop: 'name',
      label: $t('admin.menu.route'),
      minWidth: 120,
      showOverflowTooltip: true,
      visible: false
    },
    {
      prop: 'hidden',
      label: $t('admin.menu.hidden'),
      width: 75,
      formatter: (row) => (row.hidden ? $t('admin.common.yes') : $t('admin.common.no')),
      visible: false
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
  <div class="admin-full-height">
    <AdminSearchBar
      v-model="filters"
      :items="searchItems"
      search-on-enter
      @search="applied = $event"
      @reset="applied = {}"
    />
    <AdminTablePanel
      v-model:column-checks="columnChecks"
      :data="filtered"
      :columns="columns"
      :loading="loading"
      :failed="failed"
      :tree="{ filtering }"
      :error-text="$t('admin.menu.load_error')"
      :empty-text="filtering ? $t('admin.menu.no_match') : $t('admin.menu.empty')"
      @refresh="load"
    >
      <template #toolbar>
        <ElButton
          v-ripple
          v-if="canCreate"
          type="primary"
          :disabled="loading || failed"
          @click="openCreate({})"
          >{{ $t('admin.menu.new') }}</ElButton
        >
      </template>
      <template #icon="{ row }">
        <ElTooltip v-if="row.icon" :content="row.icon">
          <span><SvgIcon :icon="row.icon" class="text-lg" /></span>
        </ElTooltip>
        <span v-else>—</span>
      </template>
      <template #type="{ row }">
        <ElTag :type="typeColors[row.type as MenuType]">
          {{ menuTypes[row.type as MenuType] }}
        </ElTag>
      </template>
      <template #status="{ row }">
        <EnabledStatus :status="row.status" />
      </template>
      <template #operation="{ row }">
        <div class="inline-flex items-center gap-2">
          <TableActionButton
            type="add"
            :title="$t('admin.menu.add_child')"
            compact
            v-if="canCreate && (row.type === MenuType.Directory || row.type === MenuType.Page)"
            @click="openCreate({ parent: row })"
          />
          <TableActionButton
            type="edit"
            :title="$t('admin.navigation.edit')"
            compact
            v-if="canEdit"
            @click="openEdit({ node: row })"
          />
          <TreeDeleteButton
            v-if="canDelete"
            :has-children="parentIds.has(row.id)"
            :hint="$t('admin.menu.move_first')"
            :disabled="pending"
            :loading="isPending(row.id)"
            @click="remove(row)"
          />
        </div>
      </template>
    </AdminTablePanel>
    <MenuForm
      v-if="target"
      v-bind="target"
      :nodes="nodes"
      :keys="data.keys"
      @closed="close"
      @saved="onMenuChanged"
    />
  </div>
</template>
