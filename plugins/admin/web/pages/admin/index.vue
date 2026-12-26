<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import { ElButton, ElTag, ElTree } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import { searchInput } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTable } from '@/hooks/core/useTable'
  import { useUserStore } from '@/store/modules/user'
  import EnabledStatus from '../../components/EnabledStatus.vue'
  import { statusSearchField } from '../../components/formFields'
  import { deleteAdmin, getAdmins, getDepartments, type Admin, type AdminFilters } from '../../api'
  import AdminForm from './form.vue'

  defineOptions({ name: 'Admins' })

  const user = useUserStore()
  const { hasAction } = useAction()
  const filters = ref<AdminFilters>({})
  const { data: departments, load: loadDepartments } = useAsyncList(async (signal) => {
    if (hasAction('permission.departments.index')) return getDepartments(signal)
  }, undefined)
  const departmentTree = computed(() =>
    departments.value
      ? [{ id: 0, name: $t('admin.account.all_departments'), children: departments.value }]
      : []
  )
  const { visible, data: account, isEdit, openCreate, openEdit, close } = useFormDialog<Admin>()
  const { run, pending, isPending } = useRowAction<number>()
  const searchItems = computed(() => [
    searchInput('keyword', $t('admin.account.label'), $t('admin.account.search')),
    statusSearchField
  ])

  const {
    tableProps,
    columnChecks,
    search,
    resetSearchParams,
    refreshData,
    refreshCreate,
    refreshUpdate,
    refreshRemove
  } = useTable({
    core: {
      apiFn: getAdmins,
      apiParams: { size: 20 },
      columnsFactory: () => [
        { prop: 'id', label: 'ID', width: 64 },
        { prop: 'username', label: $t('admin.account.admin'), minWidth: 165, useSlot: true },
        {
          prop: 'email',
          label: $t('admin.login.email'),
          minWidth: 160,
          showOverflowTooltip: true,
          formatter: (row) => row.email || '—'
        },
        {
          prop: 'mobile',
          label: $t('admin.login.mobile'),
          minWidth: 128,
          formatter: (row) => row.mobile || '—'
        },
        { prop: 'status', label: $t('admin.common.status'), width: 102, useSlot: true },
        {
          prop: 'login_at',
          label: $t('admin.account.last_login'),
          minWidth: 180,
          formatter: (row) => formatDateTime(row.login_at, $t('admin.account.no_login'))
        },
        {
          prop: 'login_ip',
          label: $t('admin.account.login_ip'),
          minWidth: 145,
          showOverflowTooltip: true,
          formatter: (row) => row.login_ip || '—'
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

  function selectDepartment(id: number) {
    filters.value.department_id = id || undefined
    search(filters.value)
  }

  function refresh() {
    loadDepartments()
    refreshData()
  }

  function canEdit(row: Admin) {
    return !row.is_super_admin || user.info.id === row.id
  }

  function remove(row: Admin) {
    const self = row.id === user.info.id
    return run(row.id, {
      confirm: {
        title: $t('admin.account.delete'),
        action: $t('admin.navigation.delete'),
        message: self
          ? $t('admin.account.delete_self', { name: row.username })
          : $t('admin.account.delete_confirm', { name: row.username })
      },
      request: deleteAdmin,
      success: $t('admin.account.deleted'),
      onSuccess: self ? () => user.logOut() : refreshRemove
    })
  }
</script>

<template>
  <div class="admin-full-height" :class="{ 'with-departments': departments }">
    <AdminSearchBar
      v-model="filters"
      class="col-span-full"
      :items="searchItems"
      search-on-enter
      @search="search"
      @reset="resetSearchParams"
    />
    <aside
      v-if="departments"
      class="department-filter admin-card-xs mt-3 overflow-auto p-3"
      :aria-label="$t('admin.account.filter_department')"
    >
      <ElTree
        node-key="id"
        :data="departmentTree"
        :props="{ label: 'name' }"
        :current-node-key="filters.department_id ?? 0"
        :expand-on-click-node="false"
        default-expand-all
        highlight-current
        @node-click="selectDepartment($event.id)"
      >
        <template #default="{ data: item }">
          <span class="truncate" :title="item.name">{{ item.name }}</span>
          <span v-if="item.status === 2" class="ml-2 text-xs text-[var(--el-color-warning)]">{{
            $t('admin.common.disabled')
          }}</span>
        </template>
      </ElTree>
    </aside>
    <AdminTablePanel
      v-bind="tableProps"
      v-model:column-checks="columnChecks"
      :error-text="$t('admin.account.load_error')"
      :empty-text="$t('admin.account.empty')"
      @refresh="refresh"
    >
      <template #toolbar>
        <ElButton
          v-action="'permission.admins.store'"
          type="primary"
          v-ripple
          @click="openCreate()"
          >{{ $t('admin.account.new') }}</ElButton
        >
      </template>
      <template #username="{ row }">
        <span class="account-name">{{ row.username }}</span>
        <ElTag v-if="row.is_super_admin" size="small" type="primary">{{
          $t('admin.account.super_admin')
        }}</ElTag>
        <ElTag v-else-if="row.id === user.info.id" size="small" type="info">{{
          $t('admin.account.current')
        }}</ElTag>
      </template>
      <template #status="{ row }">
        <EnabledStatus :status="row.status" />
      </template>
      <template #operation="{ row }">
        <div class="inline-flex items-center gap-2">
          <TableActionButton
            type="edit"
            :title="$t('admin.navigation.edit')"
            compact
            v-if="canEdit(row) && hasAction('permission.admins.update')"
            @click="openEdit(row)"
          />
          <TableActionButton
            type="delete"
            :title="$t('admin.navigation.delete')"
            compact
            v-if="!row.is_super_admin && hasAction('permission.admins.destroy')"
            :disabled="pending"
            :loading="isPending(row.id)"
            @click="remove(row)"
          />
        </div>
      </template>
    </AdminTablePanel>
    <AdminForm
      v-if="visible"
      :account="account"
      :departments="departments"
      @close="close"
      @refresh="refreshData"
      @saved="isEdit ? refreshUpdate() : refreshCreate()"
    />
  </div>
</template>

<style scoped>
  @media (min-width: 960px) {
    .with-departments {
      display: grid;
      grid-template-columns: 220px minmax(0, 1fr);
      grid-template-rows: auto minmax(0, 1fr);
      column-gap: 12px;
    }
  }

  @media (max-width: 959px) {
    .department-filter {
      max-height: 160px;
    }
  }

  .account-name {
    margin-right: 8px;
    overflow-wrap: anywhere;
  }
</style>
