<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef, watch } from 'vue'
  import {
    ElButton,
    ElDescriptions,
    ElDescriptionsItem,
    ElDialog,
    ElRadioButton,
    ElRadioGroup,
    ElTableColumn,
    ElTabPane,
    ElTabs,
    ElTag
  } from 'element-plus'
  import AdminTable from '@/components/core/tables/admin-table/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useChartComponent } from '@/hooks/core/useChart'
  import { useTable } from '@/hooks/core/useTable'
  import type { EChartsOption } from '@/plugins/echarts'
  import { defaultPageSize, pageLoader } from '../../api'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import MonitorPage from '../../components/MonitorPage.vue'
  import { formatTime, timeZone } from '@/utils/time'
  import { decimal } from '../../format'
  import { useMonitorIdentity } from '../../useMonitorIdentity'
  import { useMonitorSnapshot } from '../../useMonitorSnapshot'
  import type { FailedJob, FailedJobQuery, QueueRow, QueueSnapshot } from './types'

  defineOptions({ name: 'MonitorQueue' })

  const { hasAction } = useAction()
  const canRead = computed(() => hasAction('monitor.queues.show'))
  const canList = computed(() => hasAction('monitor.failed-jobs.index'))
  const tab = shallowRef(canRead.value ? 'queues' : 'failed')
  const {
    data: snapshot,
    loading,
    failed,
    load,
    reset
  } = useMonitorSnapshot<QueueSnapshot>('/monitor/queues', { enabled: canRead })
  const queues = computed(() => snapshot.value?.queues ?? [])
  const available = computed(() => queues.value.filter((row) => row.status === 'ok'))
  const history = computed(() => (snapshot.value?.cache_available ? snapshot.value.history : []))
  const workerCount = computed(() =>
    snapshot.value?.cache_available ? snapshot.value.workers.length : null
  )

  const warning = computed(() => {
    if (!canRead.value && !canList.value) return $t('monitor.queues.denied')
    if (failed.value)
      return snapshot.value ? $t('monitor.queues.stale') : $t('monitor.queues.failed')
    if (!snapshot.value) return ''
    if (!snapshot.value.cache_available) return $t('monitor.queues.cacheDown')
    if (!available.value.length && queues.value.length) return $t('monitor.queues.countMissing')
    if (available.value.length < queues.value.length) return $t('monitor.queues.partial')
    return ''
  })

  function total(key: 'pending' | 'reserved' | 'delayed') {
    const rows = available.value
    if (!rows.length || rows.some((row) => row[key] === null)) return null
    return decimal.format(rows.reduce((sum, row) => sum + (row[key] ?? 0), 0))
  }

  const events = computed(
    () =>
      [
        { key: 'succeeded', label: $t('monitor.common.success') },
        { key: 'failed', label: $t('monitor.common.failure') },
        { key: 'retried', label: $t('monitor.queues.retry') }
      ] as const
  )
  const totals = computed(() =>
    events.value.map(({ key, label }) => ({
      key,
      label,
      value: history.value.length
        ? decimal.format(history.value.reduce((sum, point) => sum + point[key], 0))
        : null
    }))
  )

  const hours = shallowRef(1)
  const end = computed(() => Date.parse(snapshot.value?.sampled_at ?? ''))
  const start = computed(() => end.value - hours.value * 3_600_000)
  const visible = computed(() =>
    history.value.filter((sample) => {
      const time = Date.parse(sample.sampled_at)
      return time > start.value && time <= end.value
    })
  )
  const duration = computed(() => {
    let attempts = 0
    let elapsed = 0
    let max = 0
    for (const point of visible.value) {
      attempts += point.attempts
      elapsed += point.duration_ms
      max = Math.max(max, point.max_duration_ms)
    }
    if (!attempts) return
    return { avg: decimal.format(elapsed / attempts), max: decimal.format(max) }
  })

  const {
    chartRef,
    getTooltipStyle,
    getLegendStyle,
    getAxisLineStyle,
    getAxisLabelStyle,
    getSplitLineStyle,
    useChartOps
  } = useChartComponent({
    props: {},
    checkEmpty: () => !visible.value.length,
    watchSources: [() => visible.value, () => timeZone.value, () => events.value],
    chartOptions: { autoTheme: false },
    generateOptions
  })

  function generateOptions(): EChartsOption {
    const { themeColor } = useChartOps()
    const attempts: [number, number | '-'][] = []
    const pending: [number, number | '-'][] = []
    let previous = 0
    for (const sample of visible.value) {
      const time = Date.parse(sample.sampled_at)
      // 断开缺失分钟的折线，避免把两次非连续观测连成趋势。
      if (previous && time - previous > 60_000) {
        attempts.push([previous + 60_000, '-'])
        pending.push([previous + 60_000, '-'])
      }
      attempts.push([time, sample.attempts])
      pending.push([time, sample.pending ?? '-'])
      previous = time
    }
    const line = {
      type: 'line' as const,
      connectNulls: false,
      symbol: 'circle',
      symbolSize: visible.value.length <= 60 ? 5 : 3,
      lineStyle: { width: 2 }
    }
    return {
      animation: false,
      grid: { left: 44, right: 24, top: 38, bottom: 30 },
      legend: getLegendStyle('top'),
      tooltip: {
        ...getTooltipStyle(),
        valueFormatter: (value) =>
          typeof value === 'number' && Number.isFinite(value)
            ? decimal.format(value)
            : $t('monitor.common.missing')
      },
      xAxis: {
        type: 'time',
        min: start.value,
        max: end.value,
        splitNumber: (chartRef.value?.clientWidth ?? 0) < 500 ? 3 : 6,
        axisLabel: {
          ...getAxisLabelStyle(),
          hideOverlap: true,
          formatter: (value: string | number) => formatTime(Number(value), 'minute')
        },
        axisLine: getAxisLineStyle(),
        axisPointer: { label: { formatter: ({ value }) => formatTime(Number(value)) } }
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: getAxisLabelStyle(),
        splitLine: getSplitLineStyle()
      },
      series: [
        {
          ...line,
          name: $t('monitor.queues.executions'),
          data: attempts,
          itemStyle: { color: themeColor }
        },
        {
          ...line,
          name: $t('monitor.queues.backlog'),
          data: pending,
          itemStyle: { color: '#e79b32' }
        }
      ]
    }
  }

  const statuses = computed(
    () =>
      ({
        ok: { label: $t('monitor.queues.ok'), type: 'success' },
        unsupported: { label: $t('monitor.queues.unsupported'), type: 'info' },
        unavailable: { label: $t('monitor.queues.readError'), type: 'warning' }
      }) as const
  )
  function queueStatus(status: QueueRow['status']) {
    return statuses.value[status]
  }

  const failedUrl = '/monitor/failed-jobs'
  const selected = shallowRef<FailedJob | null>(null)
  function closeDetail() {
    selected.value = null
  }

  const table = useTable({
    core: {
      apiFn: pageLoader<FailedJob, FailedJobQuery>(failedUrl, () => {
        closeDetail()
        table.clearData()
      }),
      apiParams: { size: defaultPageSize },
      immediate: false
    },
    performance: { enableCache: true, cacheTime: 30_000 }
  })
  const { tableProps } = table
  function loadFailures() {
    if (tab.value === 'failed' && canList.value && !table.loading.value) void table.fetchData()
  }
  watch(tab, loadFailures, { immediate: true })
  useMonitorIdentity(closeDetail, table.cancelRequest, table.clearData, reset, () => {
    table.replaceSearchParams()
    const next = canRead.value ? 'queues' : 'failed'
    if (tab.value === next) loadFailures()
    else tab.value = next
  })

  function refresh() {
    return Promise.all([load(), tab.value === 'failed' && canList.value && table.refreshData()])
  }
</script>

<template>
  <MonitorPage
    :title="$t('monitor.navigation.queue')"
    :subtitle="$t('monitor.queues.info')"
    :time="snapshot?.sampled_at"
    :loading="loading || tableProps.loading"
    :warning="warning"
    @refresh="refresh"
  >
    <div v-if="canRead" class="monitor-metrics queue-metrics">
      <MonitorMetric :label="$t('monitor.queues.waiting')" :value="total('pending')">{{
        $t('monitor.queues.ready')
      }}</MonitorMetric>
      <MonitorMetric :label="$t('monitor.queues.running')" :value="total('reserved')">
        {{
          workerCount === null
            ? $t('monitor.queues.noHeartbeat')
            : $t('monitor.queues.online', { count: workerCount })
        }}
      </MonitorMetric>
      <MonitorMetric :label="$t('monitor.queues.delayed')" :value="total('delayed')">{{
        $t('monitor.queues.scheduled')
      }}</MonitorMetric>
      <MonitorMetric v-for="item in totals" :key="item.key" :label="item.label" :value="item.value">
        {{ item.value === null ? $t('monitor.common.missing') : $t('monitor.history.day') }}
      </MonitorMetric>
    </div>

    <section v-show="canRead" class="admin-card monitor-panel">
      <div class="monitor-controls justify-between">
        <div>
          <h3>{{ $t('monitor.queues.trend') }}</h3>
          <p class="monitor-muted">
            {{ $t('monitor.queues.interval') }}
            <template v-if="duration">
              {{ $t('monitor.queues.duration', { average: duration.avg, max: duration.max }) }}
            </template>
          </p>
        </div>
        <ElRadioGroup v-model="hours" size="small" :aria-label="$t('monitor.queues.range')">
          <ElRadioButton :value="1">{{ $t('monitor.history.hour') }}</ElRadioButton>
          <ElRadioButton :value="24">{{ $t('monitor.history.day') }}</ElRadioButton>
        </ElRadioGroup>
      </div>
      <div
        v-show="visible.length"
        ref="chartRef"
        class="queue-chart"
        role="img"
        :aria-label="$t('monitor.queues.chart')"
      />
      <p v-if="!visible.length" class="monitor-muted py-10 text-center">
        {{ loading ? $t('monitor.common.loading') : $t('monitor.queues.noSamples', { hours }) }}
      </p>
    </section>

    <section v-if="canRead || canList" class="admin-card monitor-panel">
      <ElTabs v-model="tab">
        <ElTabPane v-if="canRead" :label="$t('monitor.queues.list')" name="queues">
          <AdminTable
            :data="queues"
            :loading="loading"
            height="auto"
            empty-height="auto"
            :show-table-header="false"
            :empty-text="$t('monitor.queues.none')"
          >
            <ElTableColumn
              prop="queue"
              :label="$t('monitor.queues.queue')"
              min-width="140"
              show-overflow-tooltip
            />
            <ElTableColumn
              prop="connection"
              :label="$t('monitor.queues.connection')"
              min-width="110"
              show-overflow-tooltip
            />
            <ElTableColumn :label="$t('monitor.queues.readStatus')" width="135">
              <template #default="{ row }">
                <ElTag v-if="row.status" :type="queueStatus(row.status).type" size="small">{{
                  queueStatus(row.status).label
                }}</ElTag>
              </template>
            </ElTableColumn>
            <ElTableColumn :label="$t('monitor.queues.waiting')" align="right" width="100">
              <template #default="{ row }">{{ row.pending ?? '—' }}</template>
            </ElTableColumn>
            <ElTableColumn :label="$t('monitor.queues.running')" align="right" width="100">
              <template #default="{ row }">{{ row.reserved ?? '—' }}</template>
            </ElTableColumn>
            <ElTableColumn :label="$t('monitor.queues.delayed')" align="right" width="100">
              <template #default="{ row }">{{ row.delayed ?? '—' }}</template>
            </ElTableColumn>
            <ElTableColumn :label="$t('monitor.queues.oldest')" min-width="210" align="center">
              <template #default="{ row }">{{ formatTime(row.oldest_pending_at) }}</template>
            </ElTableColumn>
          </AdminTable>
        </ElTabPane>
        <ElTabPane v-if="canRead" :label="$t('monitor.queues.workers')" name="workers">
          <p class="monitor-muted mb-3">{{ $t('monitor.queues.heartbeatHint') }}</p>
          <AdminTable
            :data="snapshot?.workers ?? []"
            :loading="loading"
            height="auto"
            empty-height="auto"
            :show-table-header="false"
            :empty-text="
              workerCount === null ? $t('monitor.queues.missing') : $t('monitor.queues.offline')
            "
            row-key="id"
          >
            <ElTableColumn
              prop="host"
              :label="$t('monitor.queues.host')"
              min-width="160"
              show-overflow-tooltip
            />
            <ElTableColumn prop="pid" :label="$t('monitor.queues.pid')" width="100" />
            <ElTableColumn
              prop="connection"
              :label="$t('monitor.queues.connection')"
              min-width="110"
              show-overflow-tooltip
            />
            <ElTableColumn
              :label="$t('monitor.queues.listening')"
              min-width="160"
              show-overflow-tooltip
            >
              <template #default="{ row }">{{
                row.queues?.join($t('monitor.common.separator')) || '—'
              }}</template>
            </ElTableColumn>
            <ElTableColumn :label="$t('monitor.queues.heartbeat')" min-width="190">
              <template #default="{ row }">{{ formatTime(row.last_seen_at) }}</template>
            </ElTableColumn>
          </AdminTable>
        </ElTabPane>
        <ElTabPane v-if="canList" :label="$t('monitor.queues.failures')" name="failed">
          <p class="monitor-muted mb-3">{{ $t('monitor.queues.logsHint') }}</p>
          <AdminTable
            v-bind="tableProps"
            height="auto"
            empty-height="auto"
            row-key="id"
            :show-table-header="false"
            :pagination-options="{ layout: 'total, prev, pager, next', pagerCount: 5 }"
            :empty-text="
              tableProps.failed
                ? $t('monitor.queues.failedJobsError')
                : $t('monitor.queues.noFailures')
            "
          >
            <ElTableColumn
              prop="name"
              :label="$t('monitor.queues.jobName')"
              min-width="160"
              show-overflow-tooltip
            />
            <ElTableColumn
              prop="connection"
              :label="$t('monitor.queues.connection')"
              min-width="110"
              show-overflow-tooltip
            />
            <ElTableColumn
              prop="queue"
              :label="$t('monitor.queues.queue')"
              min-width="110"
              show-overflow-tooltip
            />
            <ElTableColumn
              prop="reason"
              :label="$t('monitor.queues.reason')"
              min-width="180"
              show-overflow-tooltip
            />
            <ElTableColumn :label="$t('monitor.queues.failedAt')" min-width="190">
              <template #default="{ row }">{{ formatTime(row.failed_at) }}</template>
            </ElTableColumn>
            <ElTableColumn fixed="right" :label="$t('monitor.common.actions')" width="80">
              <template #default="{ row }">
                <ElButton link type="primary" @click="selected = row as FailedJob">{{
                  $t('monitor.common.details')
                }}</ElButton>
              </template>
            </ElTableColumn>
          </AdminTable>
        </ElTabPane>
      </ElTabs>
    </section>
    <ElDialog
      :model-value="!!selected"
      :title="$t('monitor.queues.details')"
      width="min(560px, 94vw)"
      @close="closeDetail"
    >
      <ElDescriptions v-if="selected" :column="1" border class="queue-detail">
        <ElDescriptionsItem :label="$t('monitor.queues.jobName')">{{
          selected.name
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.queues.jobId')">{{
          selected.job_id || '—'
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.queues.connection')">{{
          selected.connection
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.queues.queue')">{{
          selected.queue
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.queues.failedAt')">{{
          formatTime(selected.failed_at)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.queues.reason')">{{
          selected.reason
        }}</ElDescriptionsItem>
      </ElDescriptions>
      <template #footer>
        <ElButton @click="closeDetail">{{ $t('monitor.common.close') }}</ElButton>
      </template>
    </ElDialog>
  </MonitorPage>
</template>

<style scoped>
  .monitor-page .queue-metrics {
    grid-template-columns: repeat(6, minmax(0, 1fr));
    overflow-wrap: anywhere;
  }

  .queue-chart {
    width: 100%;
    height: 218px;
    margin-top: 16px;
  }

  .queue-detail {
    overflow-wrap: anywhere;
  }

  @media (width <= 1230px) {
    .monitor-page .queue-metrics {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  @media (width <= 650px) {
    .monitor-page .queue-metrics {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
</style>
