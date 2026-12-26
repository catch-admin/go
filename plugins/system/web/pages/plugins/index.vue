<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { ElButton, ElSpace, ElTag, ElTooltip } from 'element-plus'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { searchInput, searchSelect } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTableColumns } from '@/hooks/core/useTableColumns'
  import { getPlugins, setPluginEnabled, type PluginInfo } from '../../api'
  import PluginDetail from './detail.vue'

  defineOptions({ name: 'PluginManager' })
  const { hasAction } = useAction()
  const { data: registered, loading, failed, load } = useAsyncList(getPlugins, [])
  const { run, pending, isPending } = useRowAction<string>()
  const selected = shallowRef<PluginInfo>()
  type PluginFilters = { keyword?: string; state?: 'enabled' | 'disabled' }
  const filters = ref<PluginFilters>({})
  const applied = shallowRef<PluginFilters>({})
  const searchItems = computed(() => [
    searchInput('keyword', $t('system.ui.plugin'), $t('system.plugin.search')),
    searchSelect('state', $t('system.ui.status'), $t('system.ui.all_statuses'), [
      { label: $t('system.ui.enabled'), value: 'enabled' },
      { label: $t('system.ui.disabled'), value: 'disabled' }
    ])
  ])
  const visible = computed(() => {
    const { keyword, state } = applied.value
    const term = keyword?.trim().toLowerCase()
    return registered.value.filter(
      (item) =>
        (!term ||
          [
            item.id,
            item.title,
            item.description,
            formatMenuTitle(item.title || ''),
            formatMenuTitle(item.description || '')
          ].some((text) => text?.toLowerCase().includes(term))) &&
        (!state || item.enabled === (state === 'enabled'))
    )
  })
  const { columnChecks, columns } = useTableColumns<PluginInfo>(() => [
    { prop: 'id', label: $t('system.ui.plugin'), minWidth: 155, useSlot: true },
    {
      prop: 'description',
      label: $t('system.plugin.description'),
      minWidth: 220,
      showOverflowTooltip: true,
      formatter: (row) => formatMenuTitle(row.description || '—')
    },
    { prop: 'version', label: $t('system.plugin.version_label'), width: 110 },
    { prop: 'enabled', label: $t('system.ui.status'), width: 108, useSlot: true },
    { prop: 'dependencies', label: $t('system.plugin.dependencies'), minWidth: 165, useSlot: true },
    {
      prop: 'menus',
      label: $t('system.plugin.top_menus'),
      width: 104,
      formatter: (row) => String(row.menus.length)
    },
    {
      prop: 'permissions',
      label: $t('system.plugin.permission_count'),
      width: 96,
      formatter: (row) => String(row.permissions.length)
    },
    { prop: 'operation', label: $t('system.ui.actions'), useSlot: true, width: 148, fixed: 'right' }
  ])

  function dependents(id: string) {
    return registered.value
      .filter((plugin) => plugin.enabled && plugin.dependencies.includes(id))
      .map((plugin) => plugin.id)
  }

  function restrictionText(restriction: PluginInfo['restriction']) {
    if (!restriction) return ''
    const ids = restriction.plugins?.join($t('system.ui.separator')) ?? ''
    switch (restriction.code) {
      case 'setup':
        return $t('system.plugin.setup_required')
      case 'permanent':
        return $t('system.plugin.protected')
      case 'missing_dependencies':
        return $t('system.plugin.enable_first', { ids })
      case 'active_dependents':
        return $t('system.plugin.disable_first', { ids })
    }
  }

  function canChange(plugin: PluginInfo) {
    return hasAction(plugin.enabled ? 'permission.plugins.disable' : 'permission.plugins.enable')
  }

  function changeState(plugin: PluginInfo) {
    if (!canChange(plugin) || plugin.restriction) return
    const action = plugin.enabled ? $t('system.navigation.disable') : $t('system.navigation.enable')
    const name = plugin.title ? `${formatMenuTitle(plugin.title)} (${plugin.id})` : plugin.id
    const warning = !plugin.enabled && plugin.permanent ? $t('system.plugin.warning') : ''
    return run(plugin.id, {
      confirm: {
        message: plugin.enabled
          ? $t('system.plugin.confirm_disable', { name })
          : $t('system.plugin.confirm_enable', { name, warning }),
        title: plugin.enabled ? $t('system.plugin.disable') : $t('system.plugin.enable'),
        action
      },
      request: (id) => setPluginEnabled(id, !plugin.enabled),
      success: plugin.enabled ? $t('system.plugin.disabled') : $t('system.plugin.enabled'),
      onSuccess: () => window.location.reload(),
      onError: load
    })
  }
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
      :data="visible"
      :columns="columns"
      :loading="loading"
      :failed="failed"
      :error-text="$t('system.plugin.load_failed')"
      :empty-text="$t('system.plugin.empty')"
      @refresh="load"
    >
      <template #toolbar>
        <strong>{{ $t('system.plugin.registered') }}</strong>
        <span class="plugin-count"
          >{{ registered.filter((p) => p.enabled).length }} / {{ registered.length }}
          {{ $t('system.ui.enabled') }}</span
        >
      </template>
      <template #id="{ row }">
        <div>{{ formatMenuTitle(row.title || row.id) }}</div>
        <small v-if="row.title" class="plugin-id">{{ row.id }}</small>
      </template>
      <template #enabled="{ row }">
        <ElTag :type="row.enabled ? 'success' : 'info'">{{
          row.enabled ? $t('system.ui.enabled') : $t('system.ui.disabled')
        }}</ElTag>
      </template>
      <template #dependencies="{ row }">
        <ElSpace v-if="row.dependencies.length" wrap>
          <ElTag v-for="id in row.dependencies" :key="id" type="info" size="small">{{ id }}</ElTag>
        </ElSpace>
        <span v-else>—</span>
      </template>
      <template #operation="{ row }">
        <ElSpace>
          <TableActionButton
            type="view"
            :title="$t('system.ui.details')"
            compact
            @click="selected = row"
          />
          <ElTooltip
            v-if="canChange(row)"
            :disabled="!row.restriction"
            :content="restrictionText(row.restriction)"
          >
            <span>
              <ElButton
                :type="row.enabled ? 'danger' : 'primary'"
                link
                :loading="isPending(row.id)"
                :disabled="loading || pending || !!row.restriction"
                @click="changeState(row)"
              >
                {{ row.enabled ? $t('system.navigation.disable') : $t('system.navigation.enable') }}
              </ElButton>
            </span>
          </ElTooltip>
        </ElSpace>
      </template>
    </AdminTablePanel>
    <PluginDetail
      v-if="selected"
      :plugin="selected"
      :dependents="dependents(selected.id)"
      :restriction="restrictionText(selected.restriction)"
      @close="selected = undefined"
    />
  </div>
</template>

<style scoped>
  .plugin-count {
    margin-left: 12px;
  }
  .plugin-count,
  .plugin-id {
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
</style>
