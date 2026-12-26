<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import { ElOption, ElRadioButton, ElRadioGroup, ElSelect } from 'element-plus'
  import { useChartComponent } from '@/hooks/core/useChart'
  import type { EChartsOption } from '@/plugins/echarts'
  import { sessionStates } from '../pages/online-user/types'
  import { formatTime, timeZone } from '@/utils/time'
  import { bytesPerMiB, decimal } from '../format'
  import { alerts, useSampleHistory, type HistorySample, type Sampling } from '../history'

  const props = defineProps<{
    kind: 'server' | 'cache' | 'online'
    asOf: string
    sampling: Sampling
  }>()
  const { samples, latest, delayed } = useSampleHistory(props)

  type Metric = {
    key: keyof HistorySample
    label: string
    unit: string
    integer?: boolean
    scale?: number
    rate?: boolean
  }
  const options = computed<Record<typeof props.kind, Metric[]>>(() => ({
    server: [
      { key: 'cpu_percent', label: $t('monitor.metric.cpu'), unit: '%' },
      { key: 'memory_percent', label: $t('monitor.metric.memory'), unit: '%' },
      { key: 'disk_percent', label: $t('monitor.metric.disk'), unit: '%' },
      { key: 'rss_bytes', label: $t('monitor.metric.rss'), unit: 'MiB', scale: bytesPerMiB },
      { key: 'heap_bytes', label: $t('monitor.metric.heap'), unit: 'MiB', scale: bytesPerMiB },
      { key: 'rx_bytes', label: $t('monitor.metric.receive'), unit: 'KiB/s', rate: true },
      { key: 'tx_bytes', label: $t('monitor.metric.send'), unit: 'KiB/s', rate: true }
    ],
    cache: [
      {
        key: 'key_count',
        label: $t('monitor.metric.keys'),
        unit: $t('monitor.metric.count'),
        integer: true
      },
      { key: 'hit_rate', label: $t('monitor.metric.hit'), unit: '%' },
      {
        key: 'used_memory_bytes',
        label: $t('monitor.metric.instanceMemory'),
        unit: 'MiB',
        scale: bytesPerMiB
      },
      {
        key: 'ops_per_second',
        label: $t('monitor.metric.ops'),
        unit: $t('monitor.metric.opsUnit')
      },
      {
        key: 'connected_clients',
        label: $t('monitor.metric.clients'),
        unit: $t('monitor.metric.count'),
        integer: true
      }
    ],
    online: [
      {
        key: 'total',
        label: $t('monitor.metric.accounts'),
        unit: $t('monitor.metric.count'),
        integer: true
      },
      {
        key: 'active',
        label: sessionStates.active,
        unit: $t('monitor.metric.count'),
        integer: true
      },
      { key: 'idle', label: sessionStates.idle, unit: $t('monitor.metric.count'), integer: true },
      {
        key: 'unknown',
        label: sessionStates.unknown,
        unit: $t('monitor.metric.count'),
        integer: true
      }
    ]
  }))
  const minuteMs = 60_000
  const range = ref(1)
  const selected = ref<keyof HistorySample>(options.value[props.kind][0].key)
  const metric = computed(
    () => options.value[props.kind].find((item) => item.key === selected.value)!
  )

  function valueAt(sample: HistorySample, previous?: HistorySample): number | null {
    const value = sample[metric.value.key]
    if (metric.value.rate) {
      const earlier = previous?.[metric.value.key]
      if (
        typeof value !== 'string' ||
        typeof earlier !== 'string' ||
        !/^\d+$/.test(value) ||
        !/^\d+$/.test(earlier)
      )
        return null
      const diff = BigInt(value) - BigInt(earlier)
      if (diff < BigInt(0)) return null
      const tenths = (diff * BigInt(10_000)) / (BigInt(minuteMs) * BigInt(1024))
      if (tenths > BigInt(Number.MAX_SAFE_INTEGER)) return null
      return Number(tenths) / 10
    }
    if (typeof value !== 'number' || !Number.isFinite(value)) return null
    if (Number.isInteger(value) && !Number.isSafeInteger(value)) return null
    return value / (metric.value.scale || 1)
  }

  const end = computed(() => Date.parse(props.asOf))
  const start = computed(() => end.value - range.value * 3_600_000)
  const issues = computed(() => {
    const rows: { from: string; until: string; label: string; count: number }[] = []
    for (const sample of samples.value ?? []) {
      const time = Date.parse(sample.sampled_at)
      const key = sample.status && alerts[sample.status]
      const label = key && $t(key)
      if (!label || time <= start.value) continue
      const last = rows.at(-1)
      if (last?.label === label && time - Date.parse(last.until) === minuteMs) {
        last.until = sample.sampled_at
        last.count++
      } else {
        rows.push({ from: sample.sampled_at, until: sample.sampled_at, label, count: 1 })
      }
    }
    return rows.reverse()
  })
  const visible = computed(() => {
    const rows = samples.value ?? []
    const cutoff = start.value
    const result: { time: number; value: number | null }[] = []
    rows.forEach((sample, index) => {
      const time = Date.parse(sample.sampled_at)
      if (!Number.isFinite(time) || time <= cutoff) return
      const previous = rows[index - 1]
      const previousTime = previous ? Date.parse(previous.sampled_at) : NaN
      const adjacent = time - previousTime === minuteMs
      if (previousTime > cutoff && !adjacent) {
        result.push({ time: previousTime + 1, value: null })
      }
      result.push({ time, value: valueAt(sample, adjacent ? previous : undefined) })
    })
    return result
  })
  const count = computed(() => visible.value.filter((point) => point.value !== null).length)
  const latestValue = computed(() => displayValue(visible.value.at(-1)?.value))

  function displayValue(value: unknown) {
    return typeof value === 'number' && Number.isFinite(value)
      ? `${decimal.format(value)} ${metric.value.unit}`
      : $t('monitor.common.missing')
  }

  const {
    chartRef,
    getTooltipStyle,
    getAxisLineStyle,
    getAxisLabelStyle,
    getSplitLineStyle,
    useChartOps
  } = useChartComponent({
    props: {},
    checkEmpty: () => !count.value,
    watchSources: [() => visible.value, () => metric.value, () => timeZone.value],
    chartOptions: { autoTheme: false },
    generateOptions
  })

  function generateOptions(): EChartsOption {
    const { themeColor, fontColor } = useChartOps()
    return {
      animation: false,
      grid: { left: 58, right: 20, top: 24, bottom: 42 },
      tooltip: { ...getTooltipStyle(), valueFormatter: displayValue },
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
        minInterval: metric.value.integer ? 1 : 0,
        name: metric.value.unit,
        nameTextStyle: { color: fontColor },
        axisLabel: getAxisLabelStyle(),
        splitLine: getSplitLineStyle()
      },
      series: [
        {
          type: 'line',
          name: metric.value.label,
          data: visible.value.map((point) => [point.time, point.value ?? '-']),
          connectNulls: false,
          showSymbol: count.value <= 60,
          symbolSize: count.value <= 1 ? 7 : 4,
          lineStyle: { width: 2 },
          itemStyle: { color: themeColor }
        }
      ]
    }
  }
</script>

<template>
  <section class="admin-card monitor-panel history" :aria-label="$t('monitor.history.trend')">
    <div class="history-heading">
      <div>
        <h3>{{ $t('monitor.history.trend') }}</h3>
        <p class="monitor-muted">
          <template v-if="!sampling.sampling_enabled">{{ $t('monitor.history.paused') }}</template>
          <template v-else-if="latest"
            >{{ $t('monitor.history.latest', { value: formatTime(latest) })
            }}<span v-if="delayed"> {{ $t('monitor.history.delay') }}</span></template
          >
          <template v-else>{{ $t('monitor.history.interval', { timeZone }) }}</template>
        </p>
      </div>
      <div class="history-controls">
        <ElSelect v-model="selected" size="small" :aria-label="$t('monitor.history.selectMetric')">
          <ElOption
            v-for="item in options[kind]"
            :key="item.key"
            :label="item.label"
            :value="item.key"
          />
        </ElSelect>
        <ElRadioGroup v-model="range" size="small" :aria-label="$t('monitor.history.selectRange')">
          <ElRadioButton :value="1">{{ $t('monitor.history.hour') }}</ElRadioButton>
          <ElRadioButton :value="24">{{ $t('monitor.history.day') }}</ElRadioButton>
        </ElRadioGroup>
      </div>
    </div>
    <p v-if="samples === null" class="history-empty monitor-muted">{{
      $t('monitor.history.failed')
    }}</p>
    <p v-else-if="!visible.length" class="history-empty monitor-muted">{{
      $t('monitor.history.empty')
    }}</p>
    <p v-else-if="!count" class="history-empty monitor-muted">{{
      $t('monitor.history.noMetric')
    }}</p>
    <p v-else-if="count === 1" class="monitor-muted history-hint">{{
      $t('monitor.history.single')
    }}</p>
    <div
      v-show="count > 0"
      ref="chartRef"
      class="history-chart"
      role="img"
      :aria-label="$t('monitor.history.chart', { metric: metric.label, latestValue })"
    />
    <p v-if="count > 0" class="monitor-muted history-hint">{{
      $t(metric.rate ? 'monitor.history.latestRate' : 'monitor.history.latestValue', {
        metric: metric.label,
        latestValue
      })
    }}</p>
    <details v-if="issues.length" class="history-issues">
      <summary>{{ $t('monitor.history.issues', { value: issues.length }) }}</summary>
      <p v-for="item in issues" :key="item.from">
        {{ item.label }} · {{ formatTime(item.from) }}
        <span v-if="item.count > 1">
          {{
            $t('monitor.history.until', { until: formatTime(item.until), count: item.count })
          }}</span
        >
      </p>
    </details>
  </section>
</template>

<style scoped>
  .history-heading {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 12px;
  }
  .history-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
  }
  .history-controls :deep(.el-select) {
    width: 150px;
  }
  .history-chart {
    width: 100%;
    height: 220px;
  }
  .history-empty {
    padding: 32px 0;
    text-align: center;
  }
  .history-hint {
    margin-top: 8px;
  }
  .history-issues {
    margin-top: 10px;
    max-height: 175px;
    overflow: auto;
    font-size: 13px;
  }
  .history-issues summary {
    color: var(--el-color-warning);
    cursor: pointer;
  }
  .history-issues p {
    margin-top: 6px;
  }
  @media (max-width: 640px) {
    .history-controls {
      width: 100%;
    }
    .history-controls :deep(.el-select) {
      flex: 1;
      min-width: 125px;
    }
    .history-chart {
      height: 200px;
    }
  }
</style>
