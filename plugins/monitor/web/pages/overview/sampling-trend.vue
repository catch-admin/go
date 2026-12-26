<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { formatTime } from '@/utils/time'
  import { decimal } from '../../format'
  import { alerts, useSampleHistory, type Sampling } from '../../history'

  const props = defineProps<{
    title: string
    metric: 'cpu_percent' | 'key_count' | 'total'
    sampling?: Sampling | null
    asOf: string
    minutes: number
  }>()
  const period = computed(() =>
    props.minutes % 60
      ? $t('monitor.time.lastMinutes', { value: props.minutes })
      : $t('monitor.time.lastHours', { value: props.minutes / 60 })
  )
  const display = (value: number) =>
    decimal.format(value) + (props.metric === 'cpu_percent' ? '%' : '')
  const { samples, latest, delayed } = useSampleHistory(props)
  const warnings = computed(
    () => samples.value?.filter((s) => s.status && alerts[s.status]).length ?? 0
  )
  const peak = computed(() => {
    const values = samples.value?.map((s) => s[props.metric]).filter((n): n is number => n != null)
    return values?.length ? Math.max(...values) : null
  })
  const bars = computed(() => {
    const end = Math.floor(Date.parse(props.asOf) / 60_000)
    const rows = new Map(
      samples.value?.map((s) => [Math.floor(Date.parse(s.sampled_at) / 60_000), s])
    )
    const scale = props.metric === 'cpu_percent' ? 100 : Math.max(1, peak.value ?? 0)
    const start = end - props.minutes + 1
    return Array.from({ length: props.minutes }, (_, i) => {
      const sample = rows.get(start + i)
      const value = sample?.[props.metric]
      return {
        height: value == null ? 0 : Math.max(6, (value / scale) * 100),
        warning: sample?.status && alerts[sample.status],
        title: sample
          ? formatTime(sample.sampled_at) +
            ' · ' +
            (value == null ? $t('monitor.history.metricUnavailable') : display(value))
          : $t('monitor.history.noSamples')
      }
    })
  })
</script>

<template>
  <button class="admin-card monitor-panel sampling" type="button">
    <span class="sampling-heading">
      <b>{{ title }}</b>
      <small v-if="sampling && !sampling.sampling_enabled">{{
        $t('monitor.history.stopped')
      }}</small>
      <small v-else :class="{ warning: delayed }">
        {{
          delayed
            ? $t('monitor.history.delayed')
            : latest
              ? $t('monitor.history.latestAt', { time: formatTime(latest, 'second') })
              : period
        }}
      </small>
    </span>
    <span v-if="!latest" class="monitor-muted">{{
      samples === null
        ? $t('monitor.history.unavailable')
        : $t('monitor.history.noPeriodSamples', { period })
    }}</span>
    <template v-else>
      <span class="bars" aria-hidden="true">
        <span v-for="(bar, i) in bars" :key="i" :title="bar.title">
          <i
            v-if="bar.height"
            :style="{ height: bar.height + '%' }"
            :class="{ warning: bar.warning }"
          />
        </span>
      </span>
      <span class="monitor-muted">
        {{
          $t('monitor.history.summary', {
            period,
            total: samples?.length,
            amount:
              peak == null
                ? $t('monitor.history.metricUnavailable')
                : $t('monitor.history.peak', { value: display(peak) })
          })
        }}
        <span v-if="warnings" class="warning">
          {{
            $t('monitor.history.warning', {
              value:
                metric === 'cpu_percent'
                  ? $t('monitor.history.instanceAlerts')
                  : $t('monitor.history.cacheAlerts'),
              warnings
            })
          }}</span
        >
      </span>
    </template>
  </button>
</template>

<style scoped>
  .sampling {
    display: flex;
    flex-direction: column;
    gap: 12px;
    text-align: left;
    color: inherit;
  }
  .sampling-heading {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 4px;
    width: 100%;
  }
  small {
    color: var(--el-text-color-secondary);
  }
  .bars {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 2px;
    width: 100%;
    height: 38px;
  }
  .bars > span {
    display: flex;
    align-items: flex-end;
    background: var(--el-fill-color-light);
    border-radius: 2px;
  }
  .bars i {
    width: 100%;
    border-radius: 2px;
    background: var(--el-color-primary);
  }
  .warning {
    color: var(--el-color-warning);
  }
  .bars i.warning {
    background: var(--el-color-warning);
  }
</style>
