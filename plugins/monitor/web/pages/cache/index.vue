<script setup lang="ts">
  import { useMonitorIdentity } from '../../useMonitorIdentity'
  import { useMonitorSnapshot } from '../../useMonitorSnapshot'
  import MonitorPage from '../../components/MonitorPage.vue'
  import SampleHistory from '../../components/SampleHistory.vue'
  import CacheMetrics from './metrics.vue'
  import type { CacheSnapshot } from './types'

  defineOptions({ name: 'MonitorCache' })

  const {
    data: snapshot,
    loading,
    failed,
    load: refresh,
    reset
  } = useMonitorSnapshot<CacheSnapshot>('/monitor/cache')
  useMonitorIdentity(reset)
</script>

<template>
  <MonitorPage
    :title="$t('monitor.navigation.cache')"
    :subtitle="$t('monitor.cache.info')"
    :loading="loading"
    :warning="failed ? $t('monitor.cache.failed') : undefined"
    :time="snapshot?.sampled_at"
    @refresh="refresh"
  >
    <CacheMetrics :snapshot="snapshot" />
    <SampleHistory v-if="snapshot" kind="cache" :as-of="snapshot.sampled_at" :sampling="snapshot" />
  </MonitorPage>
</template>
