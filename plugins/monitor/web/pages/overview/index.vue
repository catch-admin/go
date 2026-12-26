<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { useRouter } from 'vue-router'
  import { ElAlert, ElButton, ElEmpty, ElProgress, ElSkeleton, ElTag } from 'element-plus'
  import { useMonitorIdentity } from '../../useMonitorIdentity'
  import { useMonitorSnapshot } from '../../useMonitorSnapshot'
  import LineChart from '@/components/core/charts/line-chart/index.vue'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import MonitorPage from '../../components/MonitorPage.vue'
  import SamplingTrend from './sampling-trend.vue'
  import { formatPercent } from '@/utils/format'
  import { formatTime } from '@/utils/time'
  import { formatMiB } from '../../format'
  import { sessionStates } from '../online-user/types'
  import { formatAlert, formatUsage } from '../server/format'
  import { healthStates } from '../server/types'
  import { cacheStates } from '../cache/types'
  import { levels } from '../security-audit/types'
  import type { Overview } from '../../api'

  defineOptions({ name: 'MonitorOverview' })

  const router = useRouter()
  const {
    data,
    loading,
    failed,
    load: refresh,
    reset
  } = useMonitorSnapshot<Overview>('/monitor/overview', { clearOnError: true })
  useMonitorIdentity(reset)

  const sections = computed<Record<string, string>>(() => ({
    sessions: $t('monitor.navigation.online'),
    login: $t('monitor.overview.loginLogs'),
    server: $t('monitor.overview.server'),
    cache: $t('monitor.overview.cache'),
    security: $t('monitor.navigation.security'),
    runtime: $t('monitor.overview.plugins')
  }))
  const trends = computed(
    () =>
      [
        {
          section: 'server',
          title: $t('monitor.overview.cpu'),
          metric: 'cpu_percent',
          route: 'MonitorServer'
        },
        {
          section: 'cache',
          title: $t('monitor.overview.keys'),
          metric: 'key_count',
          route: 'MonitorCache'
        },
        {
          section: 'sessions',
          title: $t('monitor.metric.accounts'),
          metric: 'total',
          route: 'MonitorOnlineUser'
        }
      ] as const
  )
  const days = computed(() => data.value?.login?.days ?? [])
  const scanProgress = computed(() => {
    const scan = data.value?.security?.scan
    if (!scan || scan.status === 'unavailable') return $t('monitor.overview.scanUnavailable')
    if (scan.status === 'paused') return $t('monitor.overview.scanPaused')
    if (scan.status === 'pending') return $t('monitor.overview.scanWaiting')
    return $t(scan.backlog ? 'monitor.overview.behind' : 'monitor.overview.processed', {
      time: formatTime(scan.processed_until)
    })
  })
  const today = computed(() => days.value.at(-1))
  const trend = computed(() => [
    { name: $t('monitor.common.success'), data: days.value.map((d) => d.success) },
    { name: $t('monitor.common.failure'), data: days.value.map((d) => d.failed) }
  ])
  const totals = computed(() =>
    days.value.reduce((n, d) => ({ success: n.success + d.success, failed: n.failed + d.failed }), {
      success: 0,
      failed: 0
    })
  )
  function metricStatus(code: string) {
    const alert = data.value?.server?.health.alerts.find((item) => item.code === code)
    if (alert) return alert.severity === 'critical' ? 'exception' : 'warning'
  }
  const resources = computed(() => [
    { name: 'CPU', code: 'cpu_usage', value: data.value?.server?.cpu.usage_percent },
    {
      name: $t('monitor.metric.ram'),
      code: 'memory_usage',
      value: data.value?.server?.memory.usage_percent
    },
    {
      name: $t('monitor.metric.rootDisk'),
      code: 'disk_usage',
      value: data.value?.server?.disk.usage_percent
    }
  ])
  const ratio = (n: number, d: number) => formatPercent(d ? (100 * n) / d : null)
  function pageLink(name: string) {
    return router.hasRoute(name) ? { onClick: () => router.push({ name }) } : { disabled: true }
  }
</script>
<template>
  <MonitorPage
    :title="$t('monitor.navigation.overview')"
    :subtitle="$t('monitor.overview.info')"
    :time="data?.generated_at"
    :loading="loading"
    :error="failed ? $t('monitor.overview.failed') : undefined"
    @refresh="refresh"
  >
    <template #actions>
      <ElButton v-if="data?.sessions" v-bind="pageLink('MonitorOnlineUser')">{{
        $t('monitor.navigation.online')
      }}</ElButton>
      <ElButton v-if="data?.security" type="primary" v-bind="pageLink('MonitorSecurityAudit')">{{
        $t('monitor.navigation.security')
      }}</ElButton>
    </template>
    <ElSkeleton v-if="loading && !data" :rows="8" animated />
    <template v-if="data">
      <ElAlert
        v-if="data.unavailable.length"
        :title="
          $t('monitor.overview.unavailable', {
            sections: data.unavailable.map((k) => sections[k]).join($t('monitor.common.separator'))
          })
        "
        type="warning"
        :closable="false"
        show-icon
      />
      <div
        v-if="data.security || data.server || data.cache"
        class="admin-card monitor-panel status-row"
      >
        <button v-if="data.security" v-bind="pageLink('MonitorSecurityAudit')">
          <span>{{ $t('monitor.overview.risk') }}</span>
          <strong
            :class="{ warn: data.security.open > 0, danger: data.security.critical_open > 0 }"
            >{{
              data.security.highest_level
                ? $t('monitor.overview.riskLevel', {
                    level: levels[data.security.highest_level]?.label
                  })
                : $t('monitor.overview.noEvents')
            }}</strong
          >
          <small>{{
            $t('monitor.overview.open', {
              open: data.security.open,
              critical: data.security.critical_open
            })
          }}</small>
          <small :class="{ warn: data.security.scan.backlog }">{{ scanProgress }}</small>
        </button>
        <button v-if="data.server" v-bind="pageLink('MonitorServer')">
          <span>{{ $t('monitor.overview.health') }}</span>
          <strong
            :class="{
              warn: data.server.health.status !== 'healthy',
              danger: data.server.health.status === 'critical'
            }"
            >{{
              $t('monitor.overview.score', {
                status: healthStates[data.server.health.status].short,
                score: data.server.health.score ?? '—'
              })
            }}</strong
          >
          <small>{{
            data.server.health.alerts[0]
              ? formatAlert(data.server.health.alerts[0]).message
              : $t('monitor.overview.sampled', { value: formatTime(data.server.sampled_at) })
          }}</small>
        </button>
        <button v-if="data.cache" v-bind="pageLink('MonitorCache')">
          <span>{{ $t('monitor.cache.connection') }}</span>
          <strong :class="['connected', 'local'].includes(data.cache.status) ? '' : 'warn'">{{
            cacheStates[data.cache.status] || $t('monitor.common.missing')
          }}</strong>
          <small>{{ data.cache.diagnosis }}</small>
        </button>
      </div>
      <div v-if="data.sessions || today || data.runtime" class="monitor-metrics">
        <MonitorMetric
          as="button"
          v-if="data.sessions"
          v-bind="pageLink('MonitorOnlineUser')"
          :label="$t('monitor.session.online')"
          :value="data.sessions.total"
        >
          {{
            $t('monitor.overview.observed', {
              minutes: data.sessions.active_minutes,
              active: data.sessions.active,
              unknown: data.sessions.unknown
            })
          }}
        </MonitorMetric>
        <MonitorMetric
          v-if="data.sessions"
          :label="$t('monitor.overview.onlineShare')"
          :value="ratio(data.sessions.total, data.sessions.enabled_users)"
        >
          {{ $t('monitor.overview.enabled', { value: data.sessions.enabled_users }) }}
        </MonitorMetric>
        <MonitorMetric
          as="button"
          v-if="today"
          v-bind="pageLink('LoginLog')"
          :label="
            data.login?.scope === 'self'
              ? $t('monitor.overview.myLogins')
              : $t('monitor.overview.logins')
          "
          :value="today.success + today.failed"
        >
          {{ $t('monitor.overview.results', { success: today.success, failed: today.failed }) }}
        </MonitorMetric>
        <MonitorMetric
          as="button"
          v-if="data.runtime"
          v-bind="pageLink('PluginManager')"
          :label="$t('monitor.overview.enabledPlugins')"
          :value="data.runtime.active_plugins"
        >
          <template #default v-if="router.hasRoute('PluginManager')">{{
            $t('monitor.overview.pluginConfig')
          }}</template>
        </MonitorMetric>
      </div>
      <div v-if="data.server || data.cache || data.sessions" class="monitor-metrics">
        <template v-for="item in trends" :key="item.section">
          <SamplingTrend
            v-if="data[item.section]"
            :title="item.title"
            :metric="item.metric"
            :sampling="data[item.section]"
            :as-of="data.generated_at"
            :minutes="data.history_minutes"
            v-bind="pageLink(item.route)"
          />
        </template>
      </div>
      <div v-if="data.login || data.server" class="monitor-grid">
        <section v-if="data.login" class="admin-card monitor-panel">
          <h3>{{ $t('monitor.overview.loginTrend', { value: days.length }) }}</h3>
          <p class="monitor-muted">{{
            $t('monitor.overview.loginStats', {
              success: totals.success,
              failed: totals.failed,
              rate: ratio(totals.success, totals.success + totals.failed)
            })
          }}</p>
          <LineChart
            :data="trend"
            :x-axis-data="days.map((d) => d.date.slice(5))"
            :colors="['#3478e5', '#e37c47']"
            :smooth="false"
            height="230px"
            show-legend
            show-area-color
          />
          <details
            ><summary>{{ $t('monitor.overview.daily') }}</summary>
            <div v-for="d in days" :key="d.date" class="list-row"
              ><span>{{ d.date }}</span
              ><span>{{
                $t('monitor.overview.results', { success: d.success, failed: d.failed })
              }}</span></div
            >
          </details>
        </section>
        <section v-if="data.server" class="admin-card monitor-panel">
          <div class="section-heading"
            ><h3>{{ $t('monitor.overview.runtime') }}</h3
            ><ElButton link type="primary" v-bind="pageLink('MonitorServer')">{{
              $t('monitor.overview.showServer')
            }}</ElButton></div
          >
          <p class="monitor-muted">{{
            $t('monitor.overview.sampled', { value: formatTime(data.server.sampled_at) })
          }}</p>
          <div v-for="metric in resources" :key="metric.name" class="meter">
            <span>{{ metric.name }}</span>
            <ElProgress
              v-if="metric.value != null"
              :percentage="Math.min(100, Math.max(0, metric.value))"
              :stroke-width="8"
              :status="metricStatus(metric.code)"
              :show-text="false"
            />
            <span v-else />
            <b>{{ formatUsage(metric.value) }}</b>
          </div>
          <div class="list-row"
            ><span>{{ $t('monitor.overview.goHeap') }}</span
            ><b>{{ formatMiB(data.server.process.heap_alloc_bytes) }}</b></div
          >
          <div class="list-row"
            ><span>{{ $t('monitor.overview.resident') }}</span
            ><b>{{ formatMiB(data.server.process.rss_bytes) }}</b></div
          >
          <div class="list-row"
            ><span>{{ $t('monitor.overview.interfaces') }}</span
            ><b
              >{{ data.server.network.up_count ?? '—' }} /
              {{ data.server.network.interface_count ?? '—' }}</b
            ></div
          >
        </section>
      </div>
      <section v-if="data.cache" class="admin-card monitor-panel">
        <div class="section-heading"
          ><h3>{{ $t('monitor.overview.connection') }}</h3
          ><ElButton link type="primary" v-bind="pageLink('MonitorCache')">{{
            $t('monitor.overview.showCache')
          }}</ElButton></div
        >
        <div class="cache-row">
          <span
            >{{ $t('monitor.overview.driver') }} <b>{{ data.cache.store }}</b></span
          >
          <span v-if="data.cache.db != null"
            >{{ $t('monitor.overview.database') }} <b>{{ data.cache.db }}</b></span
          >
          <span v-if="data.cache.store === 'redis'"
            >{{ $t('monitor.metric.hit') }} <b>{{ formatPercent(data.cache.hit_rate) }}</b></span
          >
          <span v-if="data.cache.key_count != null"
            >{{ $t('monitor.overview.activeKeys') }} <b>{{ data.cache.key_count }}</b></span
          >
          <span class="monitor-muted">{{
            $t('monitor.overview.sampled', { value: formatTime(data.cache.sampled_at) })
          }}</span>
        </div>
      </section>
      <div v-if="data.sessions || data.login" class="monitor-grid">
        <section v-if="data.sessions" class="admin-card monitor-panel">
          <div class="section-heading"
            ><h3>{{ $t('monitor.overview.recentAccounts') }}</h3
            ><ElButton link type="primary" v-bind="pageLink('MonitorOnlineUser')">{{
              $t('monitor.overview.allAccounts')
            }}</ElButton></div
          >
          <ElEmpty
            v-if="!data.sessions.recent?.length"
            :description="$t('monitor.overview.noAccounts')"
            :image-size="60"
          />
          <div v-for="r in data.sessions.recent" :key="r.username" class="list-row">
            <div
              ><b>{{ r.username }}</b
              ><p class="monitor-muted">{{ r.department || '' }} {{ r.ip || '—' }}</p></div
            >
            <div
              ><ElTag :type="r.state === 'active' ? 'success' : 'info'" size="small">{{
                sessionStates[r.state]
              }}</ElTag
              ><p class="monitor-muted">{{ formatTime(r.last_seen_at) }}</p></div
            >
          </div>
        </section>
        <section v-if="data.login" class="admin-card monitor-panel">
          <div class="section-heading"
            ><h3>{{ $t('monitor.overview.recentLogins') }}</h3
            ><ElButton link type="primary" v-bind="pageLink('LoginLog')">{{
              $t('monitor.overview.showLogins')
            }}</ElButton></div
          >
          <ElEmpty
            v-if="!data.login.recent.length"
            :description="$t('monitor.overview.noLogins')"
            :image-size="60"
          />
          <div v-for="(r, i) in data.login.recent" :key="i" class="list-row">
            <div
              ><b>{{ r.account || '—' }}</b
              ><p class="monitor-muted">{{ r.ip }} {{ r.browser || '' }}</p></div
            >
            <div
              ><ElTag :type="r.success ? 'success' : 'danger'" size="small">{{
                r.success ? $t('monitor.common.success') : $t('monitor.common.failure')
              }}</ElTag
              ><p class="monitor-muted">{{ formatTime(r.login_at) }}</p></div
            >
          </div>
        </section>
      </div>
    </template>
  </MonitorPage>
</template>
<style scoped>
  .status-row {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 245px), 1fr));
    gap: 18px;
  }
  .status-row button {
    display: grid;
    grid-template-columns: auto 1fr;
    align-items: baseline;
    gap: 6px 12px;
    text-align: left;
    color: inherit;
    font-size: 14px;
    cursor: pointer;
    border: none;
    background: transparent;
    padding: 0;
  }
  button:disabled {
    cursor: default;
  }
  .status-row button:enabled:hover span,
  summary {
    color: var(--el-color-primary);
  }
  .status-row small {
    grid-column: 1/-1;
    font-size: 13px;
    color: var(--el-text-color-secondary);
  }
  .status-row strong {
    color: var(--el-color-success);
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .status-row strong::before {
    content: '';
    width: 7px;
    height: 7px;
    background: currentColor;
    border-radius: 50%;
  }
  .status-row .warn {
    color: var(--el-color-warning);
  }
  .status-row .danger {
    color: var(--el-color-danger);
  }
  .section-heading,
  .list-row,
  .cache-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }
  .cache-row {
    margin-top: 10px;
  }
  .list-row {
    border-top: 1px solid var(--el-border-color-lighter);
    padding: 10px 0;
    overflow-wrap: anywhere;
  }
  .list-row > div:last-child {
    text-align: right;
  }
  .meter {
    display: grid;
    grid-template-columns: 54px 1fr 62px;
    align-items: center;
    gap: 12px;
    margin: 16px 0;
  }
  .meter b {
    text-align: right;
  }
  summary {
    cursor: pointer;
    font-size: 13px;
  }
</style>
