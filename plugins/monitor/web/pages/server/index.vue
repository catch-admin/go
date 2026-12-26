<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { useMonitorIdentity } from '../../useMonitorIdentity'
  import { useMonitorSnapshot } from '../../useMonitorSnapshot'
  import { ElDescriptions, ElDescriptionsItem, ElSkeleton, ElTag, ElProgress } from 'element-plus'
  import {
    addressList,
    formatAlert,
    formatBytes,
    formatDuration,
    formatUsage,
    identifier,
    unavailable
  } from './format'
  import ServerMounts from './mounts.vue'
  import ServerNetwork from './network.vue'
  import { ApiStatus } from '@/utils/http/status'
  import { isHttpError } from '@/utils/http/error'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import MonitorPage from '../../components/MonitorPage.vue'
  import SampleHistory from '../../components/SampleHistory.vue'
  import { healthStates, type ServerSnapshot } from './types'

  defineOptions({ name: 'MonitorServer' })

  const {
    data: snapshot,
    loading,
    error: cause,
    load,
    reset
  } = useMonitorSnapshot<ServerSnapshot>('/monitor/server')
  useMonitorIdentity(reset)

  const alerts = computed(() => snapshot.value?.health.alerts.map(formatAlert) ?? [])
  const sectionLabels = computed(() => ({
    system: $t('monitor.server.system'),
    cpu: 'CPU',
    memory: $t('monitor.metric.ram'),
    disk: $t('monitor.server.disk'),
    process: $t('monitor.server.process'),
    network: $t('monitor.server.network')
  }))
  const issueLabels = computed(() => ({
    unavailable: $t('monitor.server.incomplete'),
    unsupported: $t('monitor.server.unsupported'),
    timeout: $t('monitor.server.timeout'),
    limit_reached: $t('monitor.server.limit')
  }))

  const error = computed(() => {
    if (!cause.value) return ''
    const code = isHttpError(cause.value) ? cause.value.code : undefined
    switch (code) {
      case ApiStatus.unauthorized:
        return $t('monitor.server.expired')
      case ApiStatus.forbidden:
        return $t('monitor.server.denied')
      case ApiStatus.notFound:
        return $t('monitor.server.unavailable')
      default:
        return snapshot.value ? $t('monitor.server.stale') : $t('monitor.server.failed')
    }
  })

  function refresh() {
    if (loading.value) return
    if (snapshot.value?.identifiers_visible) snapshot.value = redact(snapshot.value)
    return load()
  }

  function redact(value: ServerSnapshot): ServerSnapshot {
    return {
      ...value,
      identifiers_visible: false,
      system: { ...value.system, hostname: null },
      process: { ...value.process, pid: null },
      disk: {
        ...value.disk,
        mounts:
          value.disk.mounts?.map((row) => ({ ...row, mount_point: null, device: null })) ?? null
      },
      network: {
        ...value.network,
        internal_addresses: null,
        external_addresses: null,
        interfaces:
          value.network.interfaces?.map((row) => ({
            ...row,
            name: null,
            mac: null,
            addresses: row.addresses?.map((address) => ({ ...address, address: null })) ?? null
          })) ?? null
      }
    }
  }
</script>

<template>
  <MonitorPage
    :title="$t('monitor.navigation.server')"
    :subtitle="$t('monitor.server.info')"
    :loading="loading"
    :error="error"
    :time="snapshot?.sampled_at"
    @refresh="refresh"
  >
    <ElSkeleton v-if="loading && !snapshot" :rows="7" animated />

    <template v-if="snapshot">
      <div class="monitor-metrics">
        <MonitorMetric
          :label="$t('monitor.metric.cpu')"
          :value="formatUsage(snapshot.cpu.usage_percent)"
        >
          {{
            snapshot.cpu.logical_cores === null
              ? $t('monitor.server.coresMissing')
              : $t('monitor.server.cores', { value: snapshot.cpu.logical_cores })
          }}
          <template v-if="snapshot.cpu.model"> · {{ snapshot.cpu.model }}</template>
        </MonitorMetric>
        <MonitorMetric
          :label="$t('monitor.metric.memory')"
          :value="formatUsage(snapshot.memory.usage_percent)"
        >
          {{
            $t('monitor.server.capacity', {
              value: formatBytes(snapshot.memory.available_bytes),
              total: formatBytes(snapshot.memory.total_bytes)
            })
          }}
        </MonitorMetric>
        <MonitorMetric
          :label="$t('monitor.server.root')"
          :value="formatUsage(snapshot.disk.usage_percent)"
        >
          {{ $t('monitor.server.totalBytes', { value: formatBytes(snapshot.disk.total_bytes) }) }}
        </MonitorMetric>
        <MonitorMetric
          :label="$t('monitor.overview.interfaces')"
          :value="snapshot.network.up_count ?? unavailable"
        >
          {{
            $t('monitor.server.interfaceCount', {
              value: snapshot.network.interface_count ?? unavailable
            })
          }}
          <template #extra
            ><small class="server-address-preview">
              {{
                $t('monitor.server.externalCount', {
                  value: addressList(
                    snapshot.network.external_addresses,
                    snapshot.identifiers_visible
                  )
                })
              }}
            </small></template
          >
        </MonitorMetric>
      </div>

      <SampleHistory kind="server" :as-of="snapshot.sampled_at" :sampling="snapshot" />
      <div class="monitor-grid">
        <section class="admin-card monitor-panel server-health" aria-labelledby="server-health">
          <header class="server-section-heading">
            <h3 id="server-health">{{ $t('monitor.server.checks') }}</h3>
            <ElTag :type="healthStates[snapshot.health.status].type">
              {{ healthStates[snapshot.health.status].label }}
            </ElTag>
          </header>
          <div class="server-health-body">
            <div v-if="snapshot.health.score !== null" class="server-score">
              <ElProgress
                type="circle"
                :width="100"
                :stroke-width="7"
                :percentage="snapshot.health.score"
                :color="`var(--el-color-${healthStates[snapshot.health.status].type})`"
                :format="(score: number) => String(score)"
              />
              <span class="monitor-muted">{{ $t('monitor.server.score') }}</span>
            </div>
            <div v-else class="server-score server-score-unknown">
              <strong>—</strong>
              <span class="monitor-muted">{{ $t('monitor.server.noScore') }}</span>
            </div>
            <div class="server-health-details">
              <strong>{{ $t('monitor.server.alerts', { value: alerts.length }) }}</strong>
              <p v-if="alerts.length === 0" class="monitor-muted">
                {{
                  snapshot.health.status === 'unknown'
                    ? $t('monitor.server.partial')
                    : $t('monitor.server.normal')
                }}
              </p>
              <ul v-else class="server-alerts">
                <li v-for="alert in alerts" :key="alert.code">
                  <ElTag :type="healthStates[alert.severity].type" size="small" effect="plain">
                    {{
                      alert.severity === 'critical'
                        ? $t('monitor.risk.critical')
                        : $t('monitor.server.warning')
                    }}
                  </ElTag>
                  <div
                    ><strong>{{ alert.message }}</strong
                    ><p class="monitor-muted">{{ alert.suggestion }}</p></div
                  >
                </li>
              </ul>
            </div>
          </div>
        </section>

        <section class="admin-card monitor-panel" aria-labelledby="server-system">
          <header class="server-section-heading">
            <h3 id="server-system">{{ $t('monitor.server.runtime') }}</h3>
            <span class="monitor-muted"
              >{{ snapshot.system.platform }} / {{ snapshot.system.architecture }}</span
            >
          </header>
          <ElDescriptions class="server-facts" direction="vertical" :column="2">
            <ElDescriptionsItem :label="$t('monitor.server.hostname')">{{
              identifier(snapshot.system.hostname, snapshot.identifiers_visible)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.os')">{{
              [snapshot.system.os_name, snapshot.system.os_version].filter(Boolean).join(' ') ||
              unavailable
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.uptime')">{{
              formatDuration(snapshot.system.uptime_seconds)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.kernel')">{{
              snapshot.system.kernel_version ?? unavailable
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.pid')">{{
              identifier(snapshot.process.pid, snapshot.identifiers_visible)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.go')">{{
              snapshot.process.go_version
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </section>
      </div>

      <div class="monitor-grid">
        <section class="admin-card monitor-panel" aria-labelledby="server-load">
          <h3 id="server-load">{{ $t('monitor.server.load') }}</h3>
          <ElDescriptions class="server-facts" direction="vertical" :column="2">
            <ElDescriptionsItem :label="$t('monitor.server.oneMinute')">{{
              snapshot.cpu.load_1 ?? unavailable
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.fiveMinutes')">{{
              snapshot.cpu.load_5 ?? unavailable
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.fifteenMinutes')">{{
              snapshot.cpu.load_15 ?? unavailable
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.usedMemory')">{{
              formatBytes(snapshot.memory.used_bytes)
            }}</ElDescriptionsItem>
          </ElDescriptions>
          <p v-if="snapshot.system.platform === 'linux'" class="monitor-muted">{{
            $t('monitor.server.proc')
          }}</p>
          <p v-else-if="snapshot.system.platform === 'darwin'" class="monitor-muted">{{
            $t('monitor.server.mac')
          }}</p>
        </section>
        <section class="admin-card monitor-panel" aria-labelledby="server-process">
          <h3 id="server-process">{{ $t('monitor.server.process') }}</h3>
          <ElDescriptions class="server-facts" direction="vertical" :column="2">
            <ElDescriptionsItem :label="$t('monitor.server.processUptime')">{{
              formatDuration(snapshot.process.uptime_seconds)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.rss')">{{
              formatBytes(snapshot.process.rss_bytes)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.allocated')">{{
              formatBytes(snapshot.process.heap_alloc_bytes)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem :label="$t('monitor.server.reserved')">{{
              formatBytes(snapshot.process.heap_sys_bytes)
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </section>
      </div>

      <ServerMounts
        :mounts="snapshot.disk.mounts"
        :identifiers-visible="snapshot.identifiers_visible"
      />
      <ServerNetwork
        :network="snapshot.network"
        :identifiers-visible="snapshot.identifiers_visible"
      />

      <ul
        v-if="snapshot.issues.length"
        class="server-issues monitor-muted"
        :aria-label="$t('monitor.server.issues')"
      >
        <li v-for="issue in snapshot.issues" :key="`${issue.section}/${issue.code}`"
          >{{ sectionLabels[issue.section] }} · {{ issueLabels[issue.code] }}</li
        >
      </ul>
    </template>
  </MonitorPage>
</template>

<style scoped lang="scss">
  :deep(.server-section-heading) {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem 1rem;
  }

  :deep(.server-section-heading h3) {
    margin: 0;
  }

  .server-address-preview {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .server-health-body {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 1.25rem;
    margin-top: 1rem;
  }

  .server-score {
    display: grid;
    justify-items: center;
    gap: 0.4rem;
    min-width: 7rem;
  }

  .server-score-unknown > strong {
    display: grid;
    width: 100px;
    aspect-ratio: 1;
    place-items: center;
    border: 7px solid var(--el-fill-color-light);
    border-radius: 50%;
    color: var(--el-text-color-placeholder);
    font-size: 1.75rem;
  }

  .server-health-details {
    flex: 1 1 14rem;
    min-width: 0;
  }

  .server-health-details p {
    margin: 0.25rem 0 0;
  }

  .server-alerts,
  .server-issues {
    display: grid;
    gap: 0.65rem;
    padding: 0;
    margin: 0.75rem 0 0;
    list-style: none;
  }

  .server-alerts li {
    display: flex;
    align-items: flex-start;
    gap: 0.6rem;
  }

  :deep(.server-table .el-scrollbar__wrap) {
    max-height: min(400px, 60vh);
  }

  :deep(.server-table),
  :deep(.server-facts) {
    margin-top: 1rem;
  }

  :deep(.server-facts) {
    overflow-wrap: anywhere;
  }

  :deep(.server-facts .el-descriptions__label) {
    color: var(--el-text-color-secondary);
    font-size: 0.8rem;
  }

  :deep(.server-facts .el-descriptions__content) {
    font-weight: 550;
  }

  .server-issues {
    display: flex;
    flex-wrap: wrap;
    margin: 0;
  }
</style>
