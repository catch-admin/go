<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { searchInput } from '@/utils/form/fields'
  import { branchIds, filterTree } from '@/utils/tree'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import { statusSearchField } from '../../components/formFields'
  import {
    deleteDepartment,
    getDepartments,
    toggleDepartment,
    type DepartmentFilters,
    type DepartmentNode
  } from '../../api'
  import DepartmentForm from './form.vue'
  import DepartmentTable from './table.vue'

  defineOptions({ name: 'Department' })

  const filters = ref<DepartmentFilters>({})
  const applied = shallowRef<DepartmentFilters>({})
  const searchItems = computed(() => [
    searchInput('name', $t('admin.department.name'), $t('admin.department.name_input')),
    statusSearchField
  ])
  const { data: rows, loading: fetching, failed, load } = useAsyncList(getDepartments, [])
  const keyword = computed(() => applied.value.name?.trim().toLowerCase())
  const filtering = computed(() => !!(keyword.value || applied.value.status))
  const filtered = computed(() => {
    if (!filtering.value) return rows.value
    const name = keyword.value
    const { status } = applied.value
    return filterTree(
      rows.value,
      (row) =>
        (!status || row.status === status) && (!name || row.name.toLowerCase().includes(name))
    )
  })
  // 筛选隐藏了子部门时，仍按完整树判断是否允许删除。
  const parentIds = computed(() => new Set(branchIds(rows.value)))

  const { run, pending } = useRowAction<number>()
  const loading = computed(() => fetching.value || pending.value)
  const {
    data: form,
    openCreate,
    openEdit,
    close
  } = useFormDialog<{
    department?: DepartmentNode
    parentId?: number
  }>()

  function change(row: DepartmentNode, action: 'toggle' | 'delete') {
    const deleting = action === 'delete'
    const verb = deleting ? 'delete' : row.status === 1 ? 'disable' : 'enable'
    return run(row.id, {
      confirm: {
        message: $t(`admin.department.${verb}.confirm`, { name: row.name }),
        title: $t(`admin.department.${verb}.title`),
        action: deleting ? $t('admin.navigation.delete') : $t(`admin.common.${verb}`)
      },
      request: deleting ? deleteDepartment : toggleDepartment,
      success: $t(`admin.department.${verb}.success`),
      onSuccess: load
    })
  }
</script>

<template>
  <div class="admin-full-height">
    <AdminSearchBar
      v-model="filters"
      :items="searchItems"
      :disabled-search="loading"
      search-on-enter
      @search="applied = $event"
      @reset="applied = {}"
    />
    <DepartmentTable
      :rows="filtered"
      :parent-ids="parentIds"
      :loading="loading"
      :failed="failed"
      :filtering="filtering"
      @refresh="load"
      @create="openCreate({ parentId: $event })"
      @edit="openEdit({ department: $event })"
      @change="change"
    />
    <DepartmentForm v-if="form" v-bind="form" :nodes="rows" @saved="load" @closed="close" />
  </div>
</template>
