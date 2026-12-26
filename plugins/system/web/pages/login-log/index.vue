<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import { ElTag } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import { searchInput, searchSelect } from '@/utils/form/fields'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { getLoginLogs, type LoginLogFilters } from '../../api'

  defineOptions({ name: 'LoginLog' })

  const filters = ref<LoginLogFilters>({})
  const searchItems = computed(() => [
    searchInput('account', $t('system.logs.account'), $t('system.logs.enter_account')),
    searchInput('ip', $t('system.logs.ip'), $t('system.logs.enter_ip')),
    searchSelect('status', $t('system.logs.login_status'), $t('system.ui.all_statuses'), [
      { label: $t('system.ui.success'), value: 1 },
      { label: $t('system.ui.failure'), value: 2 }
    ])
  ])

  const { tableProps, columnChecks, search, resetSearchParams, refreshData } = useTable({
    core: {
      apiFn: getLoginLogs,
      apiParams: { size: 20 },
      columnsFactory: () => [
        {
          prop: 'account',
          label: $t('system.logs.account'),
          minWidth: 165,
          showOverflowTooltip: true
        },
        { prop: 'status', label: $t('system.logs.login_status'), width: 95, useSlot: true },
        {
          prop: 'login_at',
          label: $t('system.logs.login_time'),
          width: 175,
          formatter: (row) => formatDateTime(row.login_at)
        },
        { prop: 'ip', label: $t('system.logs.ip'), minWidth: 140, showOverflowTooltip: true },
        {
          prop: 'location',
          label: $t('system.logs.location'),
          minWidth: 125,
          showOverflowTooltip: true,
          formatter: (row) => row.location || '—'
        },
        {
          prop: 'browser',
          label: $t('system.logs.browser'),
          minWidth: 110,
          formatter: (row) => row.browser || '—'
        },
        {
          prop: 'platform',
          label: $t('system.logs.os'),
          minWidth: 110,
          formatter: (row) => row.platform || '—'
        },
        {
          prop: 'message',
          label: $t('system.logs.reason'),
          minWidth: 165,
          showOverflowTooltip: true,
          formatter: (row) => row.message || '—'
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
      search-on-enter
      @search="search"
      @reset="resetSearchParams"
    />
    <AdminTablePanel
      v-bind="tableProps"
      v-model:column-checks="columnChecks"
      :error-text="$t('system.logs.login_failed')"
      :empty-text="$t('system.logs.login_empty')"
      @refresh="refreshData"
    >
      <template #toolbar>
        <h3 class="font-semibold">{{ $t('system.navigation.login_logs') }}</h3>
      </template>
      <template #status="{ row }">
        <ElTag :type="row.status === 1 ? 'success' : 'danger'">
          {{ row.status === 1 ? $t('system.ui.success') : $t('system.ui.failure') }}
        </ElTag>
      </template>
    </AdminTablePanel>
  </div>
</template>
