<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { ElButton, ElSkeleton } from 'element-plus'
  import { useMonitorSnapshot } from '../useMonitorSnapshot'
  import { formatPercent } from '@/utils/format'
  import type { Overview } from '../api'
  import { healthStates } from '../pages/server/types'
  import { cacheStates } from '../pages/cache/types'
  import ResourceTrend from './resource-trend.vue'

  const props = defineProps<{ refreshAt: number }>()
  const router = useRouter()
  const { data, loading, failed, load } = useMonitorSnapshot<Overview>('/monitor/overview', {
    params: { view: 'dashboard' },
    clearOnError: true
  })
  const server = computed(() => data.value?.server)
  const cache = computed(() => data.value?.cache)
  const metrics = [
    { key: 'cpu', label: 'CPU', field: 'cpu_percent' },
    {
      key: 'memory',
      get label() {
        return $t('admin.dashboard.memory')
      },
      field: 'memory_percent'
    },
    {
      key: 'disk',
      get label() {
        return $t('admin.dashboard.disk')
      },
      field: 'disk_percent'
    }
  ] as const
  const selected = shallowRef<(typeof metrics)[number]>(metrics[0])
  watch(() => props.refreshAt, load)
</script>

<template>
  <section class="admin-card flex flex-col">
    <div class="section-head">
      <div class="flex-c gap-3"
        ><h2>{{ $t('admin.dashboard.system') }}</h2>
        <span
          v-if="server"
          :class="
            server.health.status === 'healthy'
              ? 'text-success'
              : server.health.status === 'critical'
                ? 'text-danger'
                : 'text-warning'
          "
          class="health flex-c gap-1.5 text-xs"
        >
          <i class="size-2 rounded-full bg-current"></i
          >{{ $t('admin.dashboard.instance', { state: healthStates[server.health.status].short }) }}
        </span>
      </div>
      <button
        type="button"
        class="more"
        v-if="router.hasRoute('MonitorOverview')"
        @click="router.push({ name: 'MonitorOverview' })"
        >{{ $t('admin.dashboard.overview') }} <SvgIcon icon="ri:arrow-right-up-line"
      /></button>
    </div>
    <ElSkeleton v-if="loading && !data" class="p-6" :rows="5" animated />
    <div v-else-if="failed" class="flex-cc flex-1 gap-2 py-12 text-sm text-g-600">
      {{ $t('admin.dashboard.unavailable') }}
      <ElButton size="small" @click="load">{{ $t('admin.common.retry') }}</ElButton>
    </div>
    <template v-else-if="data">
      <div class="body flex flex-1 flex-col">
        <template v-if="server">
          <div class="metrics">
            <button
              v-for="metric in metrics"
              :key="metric.key"
              type="button"
              :aria-pressed="selected === metric"
              @click="selected = metric"
            >
              <span>{{ metric.label }}</span>
              <strong>{{ formatPercent(server[metric.key].usage_percent) }}</strong>
            </button>
          </div>
          <p v-if="server.health.alerts?.length" class="mt-2 text-xs text-warning">{{
            server.health.alerts[0].message
          }}</p>
          <ResourceTrend
            :sampling="server"
            :as-of="data.generated_at"
            :minutes="data.history_minutes"
            :metric="selected.field"
            :label="selected.label"
          />
        </template>
        <div v-else class="flex-cc flex-1 py-10 text-sm text-g-600"
          >{{ $t('admin.dashboard.instance_error') }}
          <ElButton link type="primary" @click="load">{{ $t('admin.common.retry') }}</ElButton></div
        >

        <div class="facts">
          <div v-if="data.online_total != null" class="fact">
            <SvgIcon icon="ri:group-line" /><span>{{ $t('admin.dashboard.online') }}</span
            ><strong>{{ data.online_total }}</strong>
            <button
              type="button"
              class="jump"
              v-if="router.hasRoute('MonitorOnlineUser')"
              @click="router.push({ name: 'MonitorOnlineUser' })"
              :aria-label="$t('admin.dashboard.view_online')"
              ><SvgIcon icon="ri:arrow-right-s-line"
            /></button>
          </div>
          <div v-if="data.runtime" class="fact"
            ><SvgIcon icon="ri:puzzle-line" /><span>{{ $t('admin.dashboard.active_plugins') }}</span
            ><strong>{{ data.runtime.active_plugins }}</strong></div
          >
          <div class="fact">
            <SvgIcon icon="ri:database-2-line" />
            <span>{{ $t('admin.dashboard.cache', { store: cache?.store ?? '' }) }}</span>
            <strong
              v-if="cache"
              :class="
                ['connected', 'local'].includes(cache.status) ? 'text-success' : 'text-warning'
              "
              >{{ cacheStates[cache.status] || $t('admin.common.unknown') }}</strong
            >
            <button v-else class="more" type="button" @click="load">{{
              $t('admin.dashboard.cache_error')
            }}</button>
          </div>
        </div>
      </div>
    </template>
  </section>
</template>
<style scoped>
  .body {
    padding: 0 var(--gutter) 12px;
  }

  .health {
    padding: 4px 9px;
    font-weight: 500;
    background: color-mix(in srgb, currentcolor 8%, transparent);
    border-radius: 12px;
  }

  .metrics {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 6px;
    margin: 4px 0 0;
  }

  .metrics button {
    padding: 4px 0;
    font-size: 13px;
    color: var(--admin-gray-600);
    text-align: left;
    transition: color 0.15s;
  }

  .metrics button:not(:first-child) {
    padding-left: 2.4cqi;
  }

  .metrics button[aria-pressed='true'],
  .metrics button:hover {
    color: var(--admin-accent);
  }

  .metrics button[aria-pressed='true'] span::before {
    display: inline-block;
    width: 7px;
    height: 7px;
    margin: 0 6px 2px 0;
    content: '';
    background: currentcolor;
    border-radius: 50%;
  }

  .metrics strong {
    display: block;
    margin-top: 4px;
    font-size: clamp(19px, 6.4cqi, 30px);
    font-weight: 600;
    line-height: 1.2;
    letter-spacing: -0.6px;
  }

  .metrics button:not(:hover)[aria-pressed='false'] strong {
    color: var(--admin-gray-900);
  }

  .facts {
    padding-top: 8px;
    margin-top: auto;
    border-top: 1px solid var(--admin-line-soft);
  }

  .fact {
    display: flex;
    gap: 9px;
    align-items: center;
    min-height: 33px;
    font-size: 13px;
    color: var(--admin-gray-600);
  }

  .fact span {
    margin-right: auto;
  }

  .fact strong {
    font-weight: 600;
  }

  .fact strong:not([class]) {
    font-size: 15px;
    color: var(--admin-gray-900);
  }

  .jump {
    padding: 6px 0 6px 4px;
    margin-left: -8px;
    color: var(--admin-gray-600);
  }

  .jump:hover {
    color: var(--admin-accent);
  }

  @container (max-width:345px) {
    .health {
      padding: 0;
      background: transparent;
    }

    .section-head {
      gap: 4px;
    }

    .metrics button:not(:first-child) {
      padding-left: 0;
    }
  }
</style>
