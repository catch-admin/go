<script setup lang="ts">
  import { $t } from '@/locales'
  import { ref, useTemplateRef } from 'vue'
  import { ElButton, ElMessage, ElTag } from 'element-plus'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { adminRequest } from '@/utils/http'
  import type { Operations } from '../../types/api.generated'
  import { timeZone } from '@/utils/time'
  import { useMonitorList } from '../../useMonitorList'
  import AuditLevelTag from '../../components/AuditLevelTag.vue'
  import MonitorPage from '../../components/MonitorPage.vue'
  import { searchItems, columnsFactory } from './fields'
  import AuditSummary from './summary.vue'
  import AuditDetail from './detail.vue'
  import {
    eventsUrl,
    statuses,
    type Level,
    type Status,
    type AuditFilters,
    type EventRow,
    type Summary
  } from './types'

  defineOptions({ name: 'MonitorSecurityAudit' })

  const { hasAction } = useAction()
  const filters = ref<AuditFilters>({ scope: 'all' })
  const expanded = ref(false)
  const analyzing = ref(false)
  const searchBar = useTemplateRef<InstanceType<typeof AdminSearchBar>>('searchBar')
  const list = useMonitorList<EventRow, AuditFilters, Summary>({
    url: eventsUrl,
    permission: 'monitor.audit',
    filters: filters.value,
    columnsFactory,
    detailWidth: 90,
    onIdentityChange: () => {
      analyzing.value = false
    }
  })
  const { tableProps, columnChecks, selected, loading, canSummary, summaryFailed } = list
  const { summary, canList, canShow, hasData } = list

  async function analyze() {
    if (analyzing.value) return
    const startedFor = list.identity()
    analyzing.value = true
    try {
      const result = await adminRequest.post<
        Operations['monitor.audit.analyze']['response']['data']
      >({
        url: '/monitor/audit-analyses',
        data: {}
      })
      if (list.identity() !== startedFor) return
      ElMessage.success($t('monitor.audit.analyzed', { value: result.hours }))
      void list.refreshFirstPage()
    } catch {
      // 分析失败时，部分事件可能已写入。
      if (list.identity() === startedFor) void list.refresh()
    } finally {
      if (list.identity() === startedFor) analyzing.value = false
    }
  }

  function search(query: Partial<AuditFilters>) {
    const { scope, status, from, to } = query
    if (scope === 'open' && (status === 'resolved' || status === 'ignored')) {
      ElMessage.warning($t('monitor.audit.scopeHint'))
      expanded.value = true
      return
    }
    if (from && to && from >= to) {
      ElMessage.warning($t('monitor.audit.timeError'))
      expanded.value = true
      return
    }
    list.search(query)
  }

  function filterOpen(level?: Level) {
    expanded.value = true
    Object.assign(filters.value, { scope: 'open', status: undefined, level })
    search(searchBar.value?.getOutput() ?? filters.value)
  }
</script>

<template>
  <MonitorPage
    :title="$t('monitor.audit.center')"
    :subtitle="$t('monitor.audit.info')"
    :loading="loading"
    :warning="summaryFailed ? $t('monitor.audit.summaryFailed') : undefined"
    :time="summary?.as_of"
    @refresh="list.refresh"
  >
    <template #actions>
      <ElButton
        v-if="$router.hasRoute('MonitorAuditRules')"
        @click="$router.push({ name: 'MonitorAuditRules' })"
        >{{ $t('monitor.navigation.rules') }}</ElButton
      >
      <ElButton
        v-if="hasAction('monitor.audit.analyze')"
        :loading="analyzing"
        type="primary"
        @click="analyze"
        >{{
          summary?.scan.analysis_hours
            ? $t('monitor.audit.analyze', { value: summary.scan.analysis_hours })
            : $t('monitor.navigation.analyze')
        }}</ElButton
      >
    </template>
    <AuditSummary
      v-if="canSummary"
      :summary="summary"
      :summary-failed="summaryFailed"
      :can-list="canList"
      :can-show="canShow"
      @filter-open="filterOpen"
      @detail="list.showDetail"
    />
    <AdminSearchBar
      v-if="canList"
      ref="searchBar"
      v-model="filters"
      class="monitor-search"
      :items="searchItems"
      :is-expand="expanded"
      :show-expand="false"
      search-on-enter
      @submit.prevent
      @search="search"
      @reset="list.resetSearchParams"
    />
    <AdminTablePanel
      v-if="canList"
      v-bind="tableProps"
      height="auto"
      empty-height="auto"
      v-model:column-checks="columnChecks"
      row-key="event_no"
      :error-text="$t('monitor.audit.failed')"
      :empty-text="$t('monitor.audit.empty')"
      @refresh="list.refreshData"
    >
      <template #toolbar>
        <div class="flex flex-wrap items-baseline gap-x-3">
          <h3 class="text-base font-semibold">{{ $t('monitor.audit.events') }}</h3>
          <span class="monitor-muted">{{
            $t('monitor.audit.total', {
              all: hasData ? tableProps.pagination.total : 0,
              shown: tableProps.data.length
            })
          }}</span>
          <ElButton link type="primary" :aria-expanded="expanded" @click="expanded = !expanded">
            {{ expanded ? $t('monitor.audit.hideFilters') : $t('monitor.audit.showFilters') }}
          </ElButton>
        </div>
        <p class="monitor-muted">{{ $t('monitor.audit.filterHint', { timeZone }) }}</p>
      </template>
      <template #level="{ row }">
        <AuditLevelTag :level="row.level" />
      </template>
      <template #status="{ row }">
        <ElTag :type="statuses[row.status as Status]?.type ?? 'info'" effect="plain">{{
          statuses[row.status as Status]?.label
        }}</ElTag>
      </template>
      <template #operation="{ row }">
        <TableActionButton
          type="view"
          :title="$t('monitor.common.view')"
          compact
          @click="list.showDetail(row)"
        />
      </template>
    </AdminTablePanel>
    <AuditDetail
      v-if="selected"
      :key="selected.event_no"
      :event-no="selected.event_no"
      @closed="list.closeDetail"
      @refresh="list.refresh"
    />
  </MonitorPage>
</template>
