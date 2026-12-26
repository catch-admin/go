<script setup lang="ts">
  import { computed } from 'vue'
  import { ElTag } from 'element-plus'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import AuditLevelTag from '../../components/AuditLevelTag.vue'
  import { formatTime } from '@/utils/time'
  import { levels, statuses, type EventRow, type Level, type Summary } from './types'

  const props = defineProps<{
    summary: Summary | null
    summaryFailed: boolean
    canList: boolean
    canShow: boolean
  }>()
  const emit = defineEmits<{ filterOpen: [level?: Level]; detail: [row: EventRow] }>()
  const current = computed(() => (props.summaryFailed ? null : props.summary))
</script>

<template>
  <section class="admin-card monitor-panel scan-status" aria-live="polite">
    <div>
      <h3>{{ $t('monitor.audit.scanProgress') }}</h3>
      <p v-if="!summary" class="monitor-muted">{{
        summaryFailed ? $t('monitor.audit.progressMissing') : $t('monitor.audit.fetching')
      }}</p>
      <p v-else-if="summary.scan.status === 'paused'" class="monitor-muted">{{
        $t('monitor.audit.paused')
      }}</p>
      <p v-else-if="summary.scan.status === 'pending'" class="monitor-muted">{{
        $t('monitor.audit.initialScan', { value: summary.scan.initial_hours })
      }}</p>
      <p v-else-if="summary.scan.status === 'unavailable'" class="monitor-muted">{{
        $t('monitor.audit.progressError')
      }}</p>
      <template v-else>
        <p class="monitor-muted">{{
          $t('monitor.audit.progress', {
            until: formatTime(summary.scan.processed_until),
            time: formatTime(summary.scan.updated_at)
          })
        }}</p>
        <p v-if="summary.scan.backlog" class="scan-backlog">{{ $t('monitor.audit.backlog') }}</p>
        <p v-else class="monitor-muted">{{ $t('monitor.audit.current') }}</p>
      </template>
    </div>
    <span class="monitor-muted">{{ $t('monitor.audit.manual') }}</span>
  </section>
  <div class="monitor-metrics">
    <MonitorMetric
      as="button"
      :disabled="!canList"
      @click="emit('filterOpen')"
      :label="$t('monitor.audit.open')"
      :value="summary?.open"
    >
      {{ $t('monitor.audit.pendingHint') }}
    </MonitorMetric>
    <MonitorMetric
      as="button"
      :disabled="!canList"
      @click="emit('filterOpen', 'critical')"
      :label="$t('monitor.audit.openCritical')"
      :value="summary?.critical_open"
    >
      {{ $t('monitor.audit.priority') }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.audit.newToday')" :value="summary?.new_today">
      {{ $t('monitor.audit.firstHint') }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.audit.today')" :value="summary?.handled_today">
      {{ $t('monitor.audit.unique') }}
    </MonitorMetric>
  </div>
  <div class="monitor-grid">
    <section class="admin-card monitor-panel">
      <h3>{{ $t('monitor.audit.distribution') }}</h3>
      <p v-if="current?.highest_level" class="monitor-muted">{{
        $t('monitor.audit.highest', { value: levels[current.highest_level].label })
      }}</p>
      <div class="risk-levels">
        <button
          v-for="(_, level) in levels"
          :key="level"
          type="button"
          class="risk-level"
          :disabled="!canList"
          @click="emit('filterOpen', level)"
        >
          <AuditLevelTag :level="level" />
          <b>{{ summary?.distribution[level] ?? '—' }}</b>
        </button>
      </div>
      <p v-if="current" class="monitor-muted">
        {{ current.open ? $t('monitor.audit.advice') : $t('monitor.audit.noneOpen') }}
      </p>
    </section>
    <section class="admin-card monitor-panel">
      <h3>{{ $t('monitor.audit.riskyIps') }}</h3>
      <p class="monitor-muted">{{ $t('monitor.audit.sources') }}</p>
      <div v-if="summary?.top_ips.length" class="rank-list">
        <div v-for="(ip, index) in summary.top_ips" :key="`${ip.ip}-${index}`" class="rank-row">
          <span
            ><b>{{ ip.ip }}</b
            ><small>{{
              $t('monitor.audit.eventCount', { value: ip.events, total: formatTime(ip.last_at) })
            }}</small></span
          ><ElTag type="danger" effect="plain">{{
            $t('monitor.audit.points', { value: ip.max_score })
          }}</ElTag>
        </div>
      </div>
      <p v-else-if="current" class="empty">{{ $t('monitor.audit.noSources') }}</p>
    </section>
  </div>
  <section class="admin-card monitor-panel">
    <h3>{{ $t('monitor.audit.recentHigh') }}</h3>
    <p class="monitor-muted">{{ $t('monitor.audit.recentHint') }}</p>
    <div v-if="summary?.recent.length" class="recent-list">
      <button
        v-for="row in summary.recent"
        :key="row.event_no"
        type="button"
        class="recent-item"
        :disabled="!canShow"
        @click="emit('detail', row)"
      >
        <div>
          <b>{{ row.title }}</b
          ><small
            >{{ row.username || $t('monitor.audit.unknownAccount') }} ·
            {{ row.ip || $t('monitor.audit.unknownSource') }} · {{ formatTime(row.last_at) }}</small
          >
        </div>
        <div class="recent-tags">
          <AuditLevelTag :level="row.level" />
          <span>{{
            $t('monitor.audit.triggers', {
              score: row.score,
              status: statuses[row.status]?.label,
              count: row.trigger_count
            })
          }}</span>
        </div>
      </button>
    </div>
    <p v-else-if="current" class="empty">{{ $t('monitor.audit.noHigh') }}</p>
  </section>
</template>

<style scoped>
  .scan-status {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }
  .scan-backlog {
    margin-top: 6px;
    color: var(--el-color-warning);
  }
  .recent-item:focus-visible,
  .risk-level:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 3px;
  }
  .risk-levels {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 10px;
    margin: 20px 0;
  }
  .risk-level {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    padding: 14px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
    background: var(--el-fill-color-blank);
    cursor: pointer;
  }
  .risk-level b {
    font-size: 22px;
  }
  .rank-list,
  .recent-list {
    display: grid;
    gap: 2px;
    margin-top: 12px;
  }
  .rank-row,
  .recent-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
  .rank-row span,
  .recent-item div:first-child {
    display: grid;
    gap: 4px;
    text-align: left;
  }
  .rank-row small,
  .recent-item small,
  .recent-tags {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  .recent-item {
    width: 100%;
    border-width: 0 0 1px;
    background: transparent;
    color: inherit;
    cursor: pointer;
  }
  .recent-item:disabled {
    cursor: default;
  }
  .recent-tags {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .empty {
    padding: 24px 0;
    color: var(--el-text-color-secondary);
    text-align: center;
  }

  @media (max-width: 640px) {
    .risk-levels {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .recent-item {
      align-items: flex-start;
      flex-direction: column;
    }
    .recent-tags {
      flex-wrap: wrap;
    }
  }
</style>
