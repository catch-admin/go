<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { ElDescriptions, ElDescriptionsItem, ElTag } from 'element-plus'
  import MonitorMetric from '../../components/MonitorMetric.vue'
  import { formatPercent } from '@/utils/format'
  import { formatTime } from '@/utils/time'
  import { bytesPerMiB, formatMiB } from '../../format'
  import { cacheStates, type CacheSnapshot } from './types'

  const props = defineProps<{ snapshot: CacheSnapshot | null }>()
  const stores = computed<Record<string, string>>(() => ({
    database: $t('monitor.cache.database'),
    redis: 'Redis',
    memory: $t('monitor.cache.process'),
    failover: $t('monitor.cache.failover'),
    discard: $t('monitor.cache.disabled')
  }))
  const statusLabel = computed(
    () => cacheStates[props.snapshot?.status || ''] || $t('monitor.cache.awaiting')
  )
  const storeLabel = computed(
    () => stores.value[props.snapshot?.store || ''] || props.snapshot?.store || '—'
  )
  const scopeLabels = computed<Record<string, string>>(() => ({
    prefix: $t('monitor.cache.prefix'),
    table: $t('monitor.cache.table'),
    db: $t('monitor.cache.currentDatabase')
  }))
  const scopeLabel = computed(
    () => scopeLabels.value[props.snapshot?.key_scope || ''] || $t('monitor.common.missing')
  )
  const memory = computed(() => {
    const value = props.snapshot?.used_memory_bytes
    if (value == null) return '—'
    if (value < 1024) return `${value} B`
    if (value < bytesPerMiB) return `${(value / 1024).toFixed(1)} KiB`
    return formatMiB(value)
  })
</script>

<template>
  <div v-if="snapshot?.store === 'redis'" class="monitor-metrics">
    <MonitorMetric :label="$t('monitor.cache.hitRate')" :value="formatPercent(snapshot.hit_rate)">
      {{ $t('monitor.cache.redisHits') }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.metric.keys')" :value="snapshot.key_count">
      {{ $t('monitor.cache.scope', { scopeLabel }) }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.metric.ops')" :value="snapshot.ops_per_second">
      {{ $t('monitor.cache.throughput') }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.metric.clients')" :value="snapshot.connected_clients">
      {{ $t('monitor.cache.connections') }}
    </MonitorMetric>
  </div>
  <div v-else-if="snapshot" class="monitor-metrics">
    <MonitorMetric :label="$t('monitor.cache.driver')" :value="storeLabel">
      {{ $t('monitor.cache.configuration') }}
    </MonitorMetric>
    <MonitorMetric :label="$t('monitor.cache.runtime')" :value="statusLabel">
      {{ snapshot.diagnosis }}
    </MonitorMetric>
    <MonitorMetric
      v-if="snapshot.store === 'database'"
      :label="$t('monitor.cache.liveKeys')"
      :value="snapshot.key_count"
    >
      {{ $t('monitor.cache.unexpired', { scopeLabel }) }}
    </MonitorMetric>
  </div>
  <div class="monitor-grid">
    <section class="admin-card monitor-panel">
      <h3>{{ $t('monitor.cache.connection') }}</h3>
      <ElDescriptions class="mt-5 wrap-anywhere" :column="1" label-width="110px">
        <ElDescriptionsItem :label="$t('monitor.cache.driver')">{{
          storeLabel
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.cache.status')">
          <ElTag
            :type="
              snapshot?.status === 'connected'
                ? 'success'
                : snapshot?.status === 'unavailable'
                  ? 'danger'
                  : 'info'
            "
            size="small"
            >{{ statusLabel }}</ElTag
          >
        </ElDescriptionsItem>
        <template v-if="snapshot?.store === 'redis' || snapshot?.store === 'database'">
          <ElDescriptionsItem :label="$t('monitor.cache.address')">{{
            snapshot.address_configured
              ? $t('monitor.cache.configured')
              : $t('monitor.cache.unconfigured')
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.cache.keyScope')">{{
            scopeLabel
          }}</ElDescriptionsItem>
        </template>
        <template v-if="snapshot?.store === 'redis'">
          <ElDescriptionsItem :label="$t('monitor.cache.logicalDatabase')">{{
            snapshot.db ?? '—'
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.metric.instanceMemory')">{{
            memory
          }}</ElDescriptionsItem>
        </template>
        <ElDescriptionsItem :label="$t('monitor.common.sampleTime')">{{
          formatTime(snapshot?.sampled_at)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem
          v-if="snapshot?.failover_stores?.length"
          :label="$t('monitor.cache.fallback')"
          >{{ snapshot.failover_stores.join(' → ') }}</ElDescriptionsItem
        >
      </ElDescriptions>
      <p v-if="snapshot?.store === 'redis'" class="monitor-muted cache-note">{{
        $t('monitor.cache.redisHint')
      }}</p>
      <p v-else-if="snapshot?.store === 'database'" class="monitor-muted cache-note">{{
        $t('monitor.cache.databaseHint')
      }}</p>
    </section>
    <section class="admin-card monitor-panel">
      <h3>{{ $t('monitor.cache.diagnostics') }}</h3>
      <p class="mt-5 font-semibold">{{ snapshot?.diagnosis || $t('monitor.cache.waiting') }}</p>
      <p v-for="item in snapshot?.diagnostics" :key="item" class="monitor-muted cache-note">{{
        item
      }}</p>
      <p v-if="snapshot?.issues.length" class="monitor-muted cache-note">{{
        $t('monitor.cache.partialHint')
      }}</p>
      <p class="monitor-muted cache-note">{{
        $t('monitor.cache.refresh', {
          value: snapshot?.sampling_enabled ? $t('monitor.cache.sampleHint') : ''
        })
      }}</p>
    </section>
  </div>
</template>

<style scoped>
  .cache-note {
    margin-top: 12px;
    line-height: 1.6;
  }
</style>
