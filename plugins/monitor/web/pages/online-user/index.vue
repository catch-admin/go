<script setup lang="ts">
  import { computed, ref, useTemplateRef } from 'vue'
  import { ElButton, ElTag } from 'element-plus'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useMonitorList } from '../../useMonitorList'
  import MonitorPage from '../../components/MonitorPage.vue'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import SampleHistory from '../../components/SampleHistory.vue'
  import { formatPercent } from '@/utils/format'
  import { searchItems, columnsFactory } from './fields'
  import SessionDetail from './detail.vue'
  import { sessionStates, type SessionFilters, type SessionRow, type SessionSummary } from './types'

  defineOptions({ name: 'MonitorOnlineUser' })

  const { hasAction } = useAction()
  const filters = ref<SessionFilters>({})
  const searchBar = useTemplateRef<InstanceType<typeof AdminSearchBar>>('searchBar')
  const list = useMonitorList<SessionRow, SessionFilters, SessionSummary>({
    url: '/monitor/sessions',
    permission: 'monitor.sessions',
    filters: filters.value,
    columnsFactory,
    detailWidth: 80
  })
  const {
    tableProps,
    columnChecks,
    selected,
    loading,
    canList,
    canSummary,
    summaryFailed,
    summary: stats
  } = list

  const idleHint = computed(() => (stats.value?.idle_rate ?? 0) >= 50)

  function filterIdle() {
    filters.value.state = 'idle'
    list.search(searchBar.value?.getOutput() ?? filters.value)
  }
</script>

<template>
  <MonitorPage
    :title="$t('monitor.navigation.online')"
    :subtitle="$t('monitor.session.info')"
    :loading="loading"
    :warning="summaryFailed ? $t('monitor.session.summaryFailed') : undefined"
    :time="stats?.as_of"
    @refresh="list.refresh"
  >
    <template v-if="canSummary">
      <div class="monitor-metrics">
        <MonitorMetric :label="$t('monitor.session.online')" :value="stats?.total">
          {{
            $t('monitor.session.breakdown', {
              active: stats?.active ?? '—',
              idle: stats?.idle ?? '—',
              unknown: stats?.unknown ?? '—'
            })
          }}
        </MonitorMetric>
        <MonitorMetric :label="$t('monitor.session.recent')" :value="stats?.active">
          {{ $t('monitor.session.enabled', { value: stats?.enabled_users ?? '—' }) }}
        </MonitorMetric>
        <MonitorMetric
          :label="$t('monitor.session.idleShare')"
          :value="formatPercent(stats?.idle_rate)"
        >
          {{ $t('monitor.session.idleThreshold', { value: stats?.active_minutes ?? '—' }) }}
        </MonitorMetric>
        <MonitorMetric :label="$t('monitor.session.unknown')" :value="stats?.unknown">
          {{ $t('monitor.session.missingLogin') }}
        </MonitorMetric>
      </div>
      <SampleHistory v-if="stats" kind="online" :as-of="stats.as_of" :sampling="stats" />
      <div class="monitor-grid">
        <section class="admin-card monitor-panel">
          <h3>{{ $t('monitor.session.summary') }}</h3>
          <p class="monitor-muted"> {{ $t('monitor.session.accountHint') }} </p>
          <div
            class="mt-3.5 flex flex-wrap gap-x-5 gap-y-2.5 text-[var(--el-text-color-secondary)]"
          >
            <span v-for="(label, state) in sessionStates" :key="state">
              {{ label }}
              <b class="ml-1 text-[var(--el-text-color-primary)]">{{ stats?.[state] ?? '—' }}</b>
            </span>
          </div>
          <p class="monitor-muted">{{ $t('monitor.session.deviceHint') }}</p>
        </section>
        <section class="admin-card monitor-panel">
          <h3>{{ $t('monitor.session.advice') }}</h3>
          <p v-if="idleHint">{{ $t('monitor.session.inspect') }}</p>
          <p v-else>{{ $t('monitor.session.check') }}</p>
          <p class="monitor-muted">
            {{ $t('monitor.session.policy') }}
          </p>
          <ElButton v-if="canList && idleHint" text type="primary" @click="filterIdle">{{
            $t('monitor.session.showIdle')
          }}</ElButton>
          <ElButton
            v-if="hasAction('monitor.cache.show')"
            text
            type="primary"
            @click="$router.push({ name: 'MonitorCache' })"
            >{{ $t('monitor.session.showCache') }}</ElButton
          >
        </section>
      </div>
    </template>
    <AdminSearchBar
      v-if="canList"
      ref="searchBar"
      v-model="filters"
      :items="searchItems"
      :span="8"
      search-on-enter
      @submit.prevent
      @search="list.search"
      @reset="list.resetSearchParams"
    />
    <AdminTablePanel
      v-if="canList"
      v-bind="tableProps"
      height="auto"
      empty-height="auto"
      v-model:column-checks="columnChecks"
      :error-text="$t('monitor.session.failed')"
      :empty-text="$t('monitor.session.empty')"
      @refresh="list.refreshData"
    >
      <template #toolbar>
        <h3 class="text-base font-semibold">{{ $t('monitor.session.list') }}</h3>
        <p class="monitor-muted">{{ $t('monitor.session.filterHint') }}</p>
      </template>
      <template #username="{ row }">
        <strong>{{ row.username }}</strong>
        <ElTag v-if="row.is_current" size="small" type="info" class="ml-1.5">{{
          $t('monitor.session.current')
        }}</ElTag>
      </template>
      <template #state="{ row }">
        <ElTag :type="row.state === 'active' ? 'success' : 'info'" size="small">
          {{ sessionStates[row.state as SessionRow['state']] }}
        </ElTag>
      </template>
      <template #operation="{ row }">
        <TableActionButton
          type="view"
          :title="$t('monitor.common.details')"
          compact
          @click="list.showDetail(row)"
        />
      </template>
    </AdminTablePanel>
    <SessionDetail
      v-if="selected"
      :key="selected.id"
      :id="selected.id"
      @closed="list.closeDetail"
    />
  </MonitorPage>
</template>
