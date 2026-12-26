<script setup lang="ts">
  import { computed, defineAsyncComponent, reactive, shallowRef, watch, watchEffect } from 'vue'
  import { useRouter } from 'vue-router'
  import { ElButton, ElEmpty, ElSkeleton, ElTag } from 'element-plus'
  import type { DashboardAlertSummary } from '@/types/dashboard'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { $t } from '@/locales'
  import { adminRequest } from '@/utils/http'
  import { displayTime, formatTime } from '@/utils/time'
  import { riskLabel } from './workbench'
  import {
    eventsUrl,
    levels,
    statuses,
    type AuditFilters,
    type EventRow,
    type Summary
  } from '../pages/security-audit/types'

  const AuditDetail = defineAsyncComponent(() => import('../pages/security-audit/detail.vue'))
  const props = defineProps<{ refreshAt: number; active: boolean }>()
  const emit = defineEmits<{ summary: [value: DashboardAlertSummary] }>()
  const router = useRouter()
  const { hasAction } = useAction()
  const eventNo = shallowRef('')
  const canShow = computed(() => hasAction('monitor.audit.show'))

  const events = reactive(
    useAsyncList(
      async (signal) => {
        if (!hasAction('monitor.audit.index')) return null
        const query = (level?: 'critical') =>
          adminRequest.page<EventRow>({
            url: eventsUrl,
            signal,
            params: { current: 1, size: 3, scope: 'open', level } satisfies AuditFilters,
            showErrorMessage: false
          })
        const page = await query()
        // 仅在列表不完整且有分布权限时补取汇总，避免将前三条当成全部风险。
        const distribution =
          page.total > page.data.length && hasAction('monitor.audit.summary')
            ? await adminRequest
                .get<Summary>({
                  url: eventsUrl + '/summary',
                  signal,
                  showErrorMessage: false
                })
                .then((summary) => summary.distribution)
                .catch(() => undefined)
            : undefined
        const urgentRows = page.data.filter((row) => row.level === 'critical')
        // 严重事件可能早于最新三条，仅在确实缺少时按级别补取。
        const first =
          (distribution?.critical ?? 0) > urgentRows.length
            ? await query('critical')
                .then((result) => result.data)
                .catch(() => urgentRows)
            : urgentRows
        const data = [...first, ...page.data.filter((row) => row.level !== 'critical')].slice(0, 3)
        return {
          data,
          total: page.total,
          urgent: first.length > 0,
          get risk() {
            return riskLabel(page, distribution)
          }
        }
      },
      null,
      { clearOnError: true }
    )
  )

  watch(() => props.refreshAt, events.load)
  watchEffect(() => {
    emit('summary', {
      loading: events.loading,
      total: events.data?.total,
      urgent: events.data?.urgent,
      risk: events.data?.risk
    })
  })
</script>

<template>
  <template v-if="active">
    <div class="toolbar">
      <div class="flex-c gap-3"
        ><h2>{{ $t('admin.tasks.open_events') }}</h2
        ><span>{{
          events.data?.urgent ? $t('admin.tasks.critical_first') : $t('admin.tasks.latest')
        }}</span></div
      >
      <button
        type="button"
        class="more"
        v-if="router.hasRoute('MonitorSecurityAudit')"
        @click="router.push({ name: 'MonitorSecurityAudit' })"
        >{{ $t('admin.tasks.audit') }} <SvgIcon icon="ri:arrow-right-s-line"
      /></button>
    </div>
    <ul v-if="events.data?.data.length" class="rows">
      <li v-for="row in events.data.data" :key="row.event_no">
        <span class="tile text-warning"><SvgIcon icon="ri:shield-flash-fill" /></span>
        <div class="min-w-0 flex-1">
          <div class="flex-c gap-2">
            <span class="truncate font-medium" :title="row.title">{{ row.title }}</span>
            <ElTag size="small" :type="levels[row.level]?.type">{{
              $t('admin.tasks.risk', { level: levels[row.level]?.label ?? row.level })
            }}</ElTag>
          </div>
          <p class="caption"
            >{{ row.username || '—' }} · {{ row.ip || '—' }} ·
            {{ $t('admin.tasks.triggers', { count: row.trigger_count }) }}</p
          >
        </div>
        <span class="text-xs text-g-600">{{ statuses[row.status]?.label }}</span>
        <time :title="formatTime(row.last_at)">{{ displayTime(row.last_at, refreshAt) }}</time>
        <ElButton v-if="canShow" link type="primary" @click="eventNo = row.event_no">{{
          $t('admin.tasks.view_event')
        }}</ElButton>
      </li>
    </ul>
    <AuditDetail
      v-if="canShow && eventNo"
      :event-no="eventNo"
      @refresh="events.load"
      @closed="eventNo = ''"
    />
    <ElSkeleton v-if="!events.data && events.loading" animated :rows="3" class="p-5" />
    <div v-else-if="events.failed" class="flex-cc flex-1 gap-3 py-10 text-sm text-g-600">
      {{ $t('admin.common.loading_error') }}
      <ElButton size="small" @click="events.load()">{{ $t('admin.common.retry') }}</ElButton>
    </div>
    <ElEmpty
      v-else-if="!events.data?.data.length"
      :image-size="64"
      :description="$t('admin.tasks.no_events')"
      class="flex-1"
    />
  </template>
</template>
