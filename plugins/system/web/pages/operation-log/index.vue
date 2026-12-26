<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { ElDialog, ElRadioButton, ElRadioGroup, ElTag } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import { searchInput } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { getOperationLogs, type OperationLog, type OperationLogFilters } from '../../api'

  defineOptions({ name: 'OperationLog' })

  const filters = ref<OperationLogFilters>({ scope: 'self' })
  const selected = shallowRef<OperationLog>()
  const searchItems = computed(() => [
    searchInput('username', $t('system.logs.operator'), $t('system.logs.enter_username')),
    searchInput('action', $t('system.logs.action'), $t('system.logs.enter_action')),
    searchInput('method', $t('system.logs.method'), $t('system.logs.enter_method')),
    searchInput('ip', $t('system.logs.ip'), $t('system.logs.enter_ip'))
  ])

  const { tableProps, columnChecks, search, resetSearchParams, refreshData } = useTable({
    core: {
      apiFn: getOperationLogs,
      apiParams: { size: 20, scope: 'self' },
      columnsFactory: () => [
        {
          prop: 'username',
          label: $t('system.logs.operator'),
          minWidth: 105,
          showOverflowTooltip: true
        },
        {
          prop: 'plugin_id',
          label: $t('system.ui.plugin'),
          minWidth: 90,
          showOverflowTooltip: true
        },
        {
          prop: 'action',
          label: $t('system.logs.action'),
          minWidth: 190,
          showOverflowTooltip: true
        },
        { prop: 'method', label: $t('system.logs.method'), width: 95 },
        { prop: 'path', label: $t('system.logs.path'), minWidth: 210, showOverflowTooltip: true },
        { prop: 'http_code', label: $t('system.logs.http_status'), width: 110, useSlot: true },
        {
          prop: 'code',
          label: $t('system.logs.code'),
          width: 85,
          formatter: (row) => row.code ?? '—'
        },
        { prop: 'ip', label: $t('system.logs.ip'), minWidth: 135, showOverflowTooltip: true },
        { prop: 'duration', label: $t('system.logs.duration'), width: 135, useSlot: true },
        {
          prop: 'created_at',
          label: $t('system.logs.time'),
          width: 175,
          formatter: (row) => formatDateTime(row.created_at)
        },
        {
          prop: 'params',
          label: $t('system.logs.params'),
          width: 100,
          fixed: 'right',
          useSlot: true
        }
      ]
    }
  })
</script>

<template>
  <div class="admin-full-height">
    <AdminSearchBar
      v-model="filters"
      :items="searchItems"
      :span="5"
      is-expand
      search-on-enter
      @search="search"
      @reset="resetSearchParams"
    />
    <AdminTablePanel
      v-bind="tableProps"
      v-model:column-checks="columnChecks"
      :error-text="$t('system.logs.actions_failed')"
      :empty-text="$t('system.logs.actions_empty')"
      @refresh="refreshData"
    >
      <template #toolbar>
        <ElRadioGroup
          v-model="filters.scope"
          :aria-label="$t('system.logs.scope')"
          @change="search(filters)"
        >
          <ElRadioButton value="self">{{ $t('system.ui.mine') }}</ElRadioButton>
          <ElRadioButton value="all">{{ $t('system.ui.all_visible') }}</ElRadioButton>
        </ElRadioGroup>
      </template>
      <template #http_code="{ row }">
        <ElTag :type="row.http_code >= 400 ? 'danger' : 'success'">{{ row.http_code }}</ElTag>
      </template>
      <template #duration="{ row }">
        {{ row.duration }}
        <ElTag v-if="row.slow" class="ml-1" type="warning" size="small">{{
          $t('system.logs.slow')
        }}</ElTag>
      </template>
      <template #params="{ row }">
        <TableActionButton
          type="view"
          :title="$t('system.logs.view_params')"
          compact
          v-if="row.params"
          @click="selected = row"
        />
        <span v-else>—</span>
      </template>
    </AdminTablePanel>
    <ElDialog
      :model-value="!!selected"
      :title="$t('system.logs.redacted')"
      width="min(640px, 92vw)"
      @closed="selected = undefined"
    >
      <pre class="max-h-[55vh] overflow-auto whitespace-pre-wrap break-all">{{
        JSON.stringify(selected?.params, null, 2)
      }}</pre>
    </ElDialog>
  </div>
</template>
