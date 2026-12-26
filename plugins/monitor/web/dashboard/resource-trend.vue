<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, watchPostEffect } from 'vue'
  import { echarts } from '@/plugins/echarts'
  import { useChart } from '@/hooks/core/useChart'
  import { useSettingStore } from '@/store/modules/setting'
  import { formatTime } from '@/utils/time'
  import { formatPercent } from '@/utils/format'
  import { useSampleHistory, type Sampling } from '../history'
  import { minuteSeries } from './workbench'

  const props = defineProps<{
    asOf: string
    minutes: number
    sampling: Sampling
    metric: 'cpu_percent' | 'disk_percent' | 'memory_percent'
    label: string
  }>()
  const { samples, delayed } = useSampleHistory(props)
  const setting = useSettingStore()
  const { chartRef, updateChart, getTooltipStyle, getAxisLabelStyle, getSplitLineStyle } =
    useChart()
  const points = computed(() =>
    minuteSeries(props.asOf, props.minutes, samples.value ?? [], props.metric)
  )
  const values = computed(() =>
    points.value.map((p) => p.value).filter((n): n is number => n != null)
  )
  const status = computed(() => {
    if (!props.sampling.sampling_enabled) return $t('admin.trend.paused')
    if (samples.value === null) return $t('admin.trend.history_error')
    if (delayed.value) return $t('admin.trend.delayed')
    return values.value.length
      ? $t('admin.trend.peak', { value: formatPercent(Math.max(...values.value)) })
      : $t('admin.trend.empty')
  })

  watchPostEffect(() => {
    if (!values.value.length) return
    const color = setting.systemThemeColor
    updateChart({
      color: [color],
      grid: { left: 1, right: 14, top: 12, bottom: 4, containLabel: true },
      tooltip: getTooltipStyle('axis', {
        valueFormatter: (value: unknown) =>
          typeof value === 'number' ? formatPercent(value) : $t('admin.trend.empty')
      }),
      xAxis: {
        type: 'category',
        boundaryGap: false,
        data: points.value.map((p) => formatTime(p.time, 'minute')),
        axisTick: { show: false },
        axisLine: { show: false },
        axisLabel: {
          ...getAxisLabelStyle(),
          fontSize: 11,
          interval: Math.max(0, Math.floor(props.minutes / 4) - 1),
          hideOverlap: true
        }
      },
      yAxis: {
        type: 'value',
        splitNumber: 3,
        splitLine: getSplitLineStyle(),
        axisLabel: { ...getAxisLabelStyle(), fontSize: 11, formatter: '{value}%' }
      },
      series: [
        {
          type: 'line',
          name: $t('admin.trend.metric', { metric: props.label }),
          showSymbol: true,
          symbolSize: (_value, params) =>
            points.value[params.dataIndex - 1]?.value == null &&
            points.value[params.dataIndex + 1]?.value == null
              ? 6
              : 0,
          connectNulls: false,
          smooth: 0.28,
          lineStyle: { width: 2.4 },
          areaStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: echarts.color.modifyAlpha(color, 0.29) },
              { offset: 1, color: echarts.color.modifyAlpha(color, 0.01) }
            ])
          },
          data: points.value.map((p) => p.value ?? '-')
        }
      ]
    })
  })
</script>

<template>
  <div class="flex-cb mt-4 gap-2 text-xs text-g-600">
    <span>{{
      $t(minutes === 60 ? 'admin.trend.hour' : 'admin.trend.minutes', { metric: label, minutes })
    }}</span>
    <span :class="{ 'text-warning': delayed }">{{ status }}</span>
  </div>
  <div
    ref="chartRef"
    v-show="values.length"
    class="mt-2 mb-3 h-36 w-full flex-1 min-h-34"
    role="img"
    :aria-label="$t('admin.trend.aria', { metric: label, status })"
  ></div>
  <div v-if="!values.length" class="flex-cc h-34 text-sm text-g-500">{{
    $t('admin.trend.no_data')
  }}</div>
</template>
