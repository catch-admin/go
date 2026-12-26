<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef } from 'vue'
  import { useClipboard, useMediaQuery } from '@vueuse/core'
  import { CopyDocument, Search } from '@element-plus/icons-vue'
  import {
    ElButton,
    ElDrawer,
    ElEmpty,
    ElInput,
    ElMessage,
    ElOption,
    ElPagination,
    ElSelect,
    ElTag
  } from 'element-plus'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import EnabledStatus from '@plugins/admin/web/components/EnabledStatus.vue'
  import { statusOptions } from '@plugins/admin/web/components/formFields'
  import { deleteDict, setDictStatus, type Dict } from '../../api'
  import DictForm from './dict-form.vue'
  import DictItems from './items.vue'
  import { useDictTypes } from './useDictTypes'

  defineOptions({ name: 'Dict' })

  const { hasAction } = useAction()
  const canList = computed(() => hasAction('permission.dicts.index'))
  const { visible, data: editing, isEdit, openCreate, openEdit, close } = useFormDialog<Dict>()
  const { run, pending, isPending } = useRowAction<number>()
  const { copy } = useClipboard({ legacy: true })
  const compact = useMediaQuery('(max-width: 1199px)')
  const drawer = shallowRef(false)
  const {
    data,
    pagination,
    loading,
    error,
    handleCurrentChange,
    refreshData,
    refreshAfterChange,
    filters,
    selectedId,
    selected,
    applyFilters,
    selectCreated
  } = useDictTypes()

  function select(id: number) {
    selectedId.value = id
    drawer.value = false
  }

  function saved(id: number) {
    if (isEdit.value) return refreshAfterChange()
    drawer.value = false
    return selectCreated(id)
  }

  async function copyCode(code: string) {
    try {
      await copy(code)
      ElMessage.success($t('system.dict.copied'))
    } catch {
      ElMessage.warning($t('system.dict.copy_failed'))
    }
  }

  function toggle(row: Dict) {
    const status = row.status === 1 ? 2 : 1
    return run(row.id, {
      name: 'toggle',
      request: (id) => setDictStatus(id, status),
      success: status === 1 ? $t('system.dict.enabled') : $t('system.dict.disabled'),
      onSuccess: refreshAfterChange
    })
  }

  function remove(row: Dict) {
    return run(row.id, {
      name: 'delete',
      confirm: {
        title: $t('system.navigation.delete_dict'),
        action: $t('system.ui.confirm_delete'),
        message: $t('system.dict.confirm_delete', { name: row.name, code: row.code })
      },
      request: deleteDict,
      success: $t('system.dict.deleted'),
      onSuccess: refreshAfterChange
    })
  }
</script>

<template>
  <div class="flex gap-3">
    <ElEmpty v-if="!canList" class="admin-card flex-1" :description="$t('system.dict.forbidden')" />
    <template v-else>
      <component
        :is="compact ? ElDrawer : 'aside'"
        v-bind="
          compact
            ? {
                modelValue: drawer,
                title: $t('system.dict.choose'),
                direction: 'ltr',
                size: 'min(368px, 100vw)'
              }
            : { class: 'admin-full-height admin-card w-80 shrink-0 p-4' }
        "
        @close="drawer = false"
      >
        <div class="flex h-full min-h-0 flex-col gap-3">
          <header class="flex-cb gap-2">
            <h2 class="font-semibold">{{ $t('system.dict.types') }}</h2>
            <ElButton
              v-if="hasAction('permission.dicts.store')"
              v-ripple
              type="primary"
              plain
              @click="openCreate()"
            >
              {{ $t('system.dict.add_type') }}
            </ElButton>
          </header>
          <form class="flex gap-2" @submit.prevent="applyFilters">
            <ElInput
              v-model="filters.keyword"
              :aria-label="$t('system.dict.search_label')"
              :placeholder="$t('system.dict.search_hint')"
              clearable
              @clear="applyFilters"
            />
            <ElSelect
              v-model="filters.status"
              class="w-24! shrink-0"
              :aria-label="$t('system.dict.status')"
              :placeholder="$t('system.ui.status')"
              clearable
              @change="applyFilters"
            >
              <ElOption v-for="option in statusOptions" :key="option.value" v-bind="option" />
            </ElSelect>
            <ElButton :icon="Search" native-type="submit" :aria-label="$t('system.dict.search')" />
          </form>
          <div v-loading="loading" class="min-h-0 flex-1 overflow-y-auto">
            <div v-if="error" class="flex-cc gap-2 py-5 text-sm text-g-600">
              {{ $t('system.dict.load_failed') }}
              <ElButton type="primary" link @click="refreshData">{{
                $t('system.ui.retry')
              }}</ElButton>
            </div>
            <ElEmpty
              v-else-if="!loading && !data.length"
              :description="$t('system.dict.empty')"
              :image-size="80"
            />
            <ul v-else class="space-y-1">
              <li
                v-for="row in data"
                :key="row.id"
                class="flex items-center gap-1 rounded-lg px-2"
                :class="
                  row.id === selectedId
                    ? 'bg-[var(--admin-accent-soft)] text-theme'
                    : 'hover:bg-hover-color'
                "
              >
                <button
                  type="button"
                  class="min-w-0 flex-1 cursor-pointer py-2 text-left"
                  :aria-pressed="row.id === selectedId"
                  :title="`${row.name} · ${row.code}`"
                  @click="select(row.id)"
                >
                  <span class="block truncate text-sm font-medium">{{ row.name }}</span>
                  <code class="mt-0.5 block truncate text-xs text-g-600">{{ row.code }}</code>
                </button>
                <EnabledStatus
                  :editable="hasAction('permission.dicts.enable')"
                  :status="row.status"
                  :label="$t('system.ui.enabled_state', { name: row.name })"
                  :disabled="pending"
                  :loading="isPending(row.id, 'toggle')"
                  @toggle="toggle(row)"
                />
                <TableActionButton
                  v-if="hasAction('permission.dicts.update')"
                  type="edit"
                  :title="$t('system.navigation.edit_dict')"
                  compact
                  :disabled="pending"
                  @click="openEdit(row)"
                />
                <TableActionButton
                  v-if="hasAction('permission.dicts.destroy')"
                  type="delete"
                  :title="$t('system.navigation.delete_dict')"
                  compact
                  :disabled="pending"
                  :loading="isPending(row.id, 'delete')"
                  @click="remove(row)"
                />
              </li>
            </ul>
          </div>
          <ElPagination
            class="justify-center"
            layout="prev, pager, next"
            size="small"
            :pager-count="5"
            :total="pagination.total"
            :page-size="pagination.size"
            :current-page="pagination.current"
            :disabled="loading"
            hide-on-single-page
            @current-change="handleCurrentChange"
          />
        </div>
      </component>
      <section class="admin-full-height min-w-0 flex-1">
        <header
          v-if="compact || selected"
          class="mb-3 flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1"
        >
          <ElButton v-if="compact" @click="drawer = true">{{ $t('system.dict.choose') }}</ElButton>
          <template v-if="selected">
            <h2 class="max-w-full truncate font-semibold" :title="selected.name">{{
              selected.name
            }}</h2>
            <div class="flex min-w-0 items-center gap-1">
              <code class="truncate text-sm text-g-600" :title="selected.code">{{
                selected.code
              }}</code>
              <ElButton
                :icon="CopyDocument"
                link
                :title="$t('system.dict.copy')"
                :aria-label="$t('system.dict.copy')"
                @click="copyCode(selected.code)"
              />
            </div>
            <ElTag v-if="selected.status === 2" type="warning">{{
              $t('system.dict.unavailable')
            }}</ElTag>
          </template>
        </header>
        <ElEmpty
          v-if="!hasAction('permission.dict-items.index')"
          class="admin-card flex-1"
          :description="$t('system.dict.items_forbidden')"
        />
        <DictItems v-else-if="selected" :key="selected.id" :dict="selected" />
        <ElEmpty
          v-else-if="!loading"
          class="admin-card flex-1"
          :description="$t('system.dict.select_type')"
        />
      </section>
      <DictForm v-if="visible" :dict="editing" @closed="close" @saved="saved" />
    </template>
  </div>
</template>
