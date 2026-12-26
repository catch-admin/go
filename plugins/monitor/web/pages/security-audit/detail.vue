<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onMounted, ref } from 'vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { adminRequest } from '@/utils/http'
  import { useMonitorRequest } from '../../useMonitorRequest'
  import AuditAction from './action.vue'
  import { useWindowSize } from '@vueuse/core'
  import {
    ElButton,
    ElDescriptions,
    ElDescriptionsItem,
    ElDialog,
    ElMessage,
    ElTag
  } from 'element-plus'
  import AuditLevelTag from '../../components/AuditLevelTag.vue'
  import { formatTime } from '@/utils/time'
  import type { Operations } from '../../types/api.generated'
  import { actions, eventUrl, statuses, types, type Detail } from './types'

  const { width } = useWindowSize()
  const { eventNo } = defineProps<{ eventNo: string }>()
  const emit = defineEmits<{ refresh: []; closed: [] }>()
  const visible = ref(true)
  const { hasAction } = useAction()
  const canHandle = computed(() => hasAction('monitor.audit.handle'))
  const { data: actionDetail, openEdit, close: closeForm } = useFormDialog<Detail>()
  const draftRemark = ref('')
  const {
    data: detail,
    loading: detailLoading,
    load: loadDetail
  } = useMonitorRequest(getEvent, close)
  const {
    loading: historyLoading,
    load: loadHistory,
    clear: clearHistory
  } = useMonitorRequest(getEvent, close)

  function close() {
    emit('closed')
  }

  function getEvent(signal: AbortSignal, before?: number) {
    return adminRequest.get<Detail>({
      url: eventUrl(eventNo),
      params: before
        ? ({ before_action_id: String(before) } satisfies Operations['monitor.audit.show']['query'])
        : undefined,
      signal
    })
  }

  async function moreHistory() {
    const previous = detail.value
    if (!previous?.next_before || historyLoading.value) return
    const page = await loadHistory(previous.next_before)
    if (!page || detail.value !== previous) return
    detail.value = {
      ...previous,
      actions: [...previous.actions, ...page.actions],
      next_before: page.next_before
    }
    clearHistory()
  }

  function closeAction(remark = '') {
    draftRemark.value = remark
    closeForm()
  }

  function refresh(row: Detail, result: 'saved' | 'conflict', remark = '') {
    if (actionDetail.value !== row) return
    closeAction(remark)
    clearHistory()
    if (result === 'saved') ElMessage.success($t('monitor.audit.saved'))
    emit('refresh')
    void loadDetail()
  }

  onMounted(() => loadDetail())
</script>

<template>
  <ElDialog
    v-model="visible"
    @closed="close"
    :title="$t('monitor.audit.details')"
    width="min(800px, 94vw)"
    destroy-on-close
    ><div v-loading="detailLoading" class="detail-body">
      <template v-if="detail"
        ><div class="detail-title">
          <div>
            <h3>{{ detail.title }}</h3>
            <p class="monitor-muted"> {{ detail.event_no }} · {{ types[detail.type] }} </p>
          </div>
          <AuditLevelTag :level="detail.level" :score="detail.score" />
        </div>
        <ElDescriptions class="my-5" :column="width < 640 ? 1 : 2" border>
          <ElDescriptionsItem :label="$t('monitor.audit.status')">
            <ElTag :type="statuses[detail.status]?.type ?? 'info'" effect="plain">{{
              statuses[detail.status]?.label
            }}</ElTag>
          </ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.rules.threshold')">{{
            detail.trigger_count
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.user')">{{
            detail.username || '—'
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.ip')">{{
            detail.ip || '—'
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.first')">{{
            formatTime(detail.first_at)
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.last')">{{
            formatTime(detail.last_at)
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.module')">{{
            detail.module || '—'
          }}</ElDescriptionsItem>
          <ElDescriptionsItem :label="$t('monitor.audit.request')">{{
            [detail.method, detail.path].filter(Boolean).join(' ') || '—'
          }}</ElDescriptionsItem>
        </ElDescriptions>
        <h4>
          {{ $t('monitor.audit.evidence') }}
          <small class="monitor-muted">{{
            $t('monitor.audit.recent', {
              value: detail.evidence.length,
              total: detail.evidence_total
            })
          }}</small>
        </h4>
        <div v-if="detail.evidence.length" class="evidence-list">
          <div v-for="(item, index) in detail.evidence" :key="index">
            <span>{{
              $t('monitor.audit.evidenceScore', {
                source:
                  item.source === 'login'
                    ? $t('monitor.overview.loginLogs')
                    : $t('monitor.audit.operationLogs'),
                time: formatTime(item.occurred_at),
                score: item.score
              })
            }}</span>
            <p v-if="item.payload?.action">{{
              $t('monitor.audit.operation', { value: item.payload.action })
            }}</p>
            <p class="monitor-muted" v-if="item.payload?.meaning">{{ item.payload.meaning }}</p>
            <p v-if="typeof item.payload?.previous_at === 'string' && item.payload.previous_at">{{
              $t('monitor.audit.lastLogin', {
                time: formatTime(item.payload.previous_at),
                ip: item.payload.previous_ip
              })
            }}</p>
          </div>
        </div>
        <p v-else class="monitor-muted">{{ $t('monitor.audit.noEvidence') }}</p>
        <h4>{{ $t('monitor.audit.logs') }}</h4>
        <div v-if="detail.related_logs.length" class="evidence-list">
          <div v-for="(item, index) in detail.related_logs" :key="index">
            <span v-if="typeof item === 'string'">{{ item }}</span>
            <template v-else-if="'action' in item">
              <b>{{
                $t('monitor.audit.operationLog', { id: item.id, username: item.username })
              }}</b>
              <p>{{
                $t('monitor.audit.codes', {
                  action: item.action,
                  http: item.http_code,
                  code: item.code ?? '—'
                })
              }}</p>
              <small class="monitor-muted">{{ formatTime(item.created_at) }}</small>
            </template>
            <template v-else>
              <b>{{ $t('monitor.audit.loginLog', { id: item.id, account: item.account }) }}</b>
              <p
                >{{
                  item.status === 1
                    ? $t('monitor.audit.loginSuccess')
                    : $t('monitor.audit.loginFailed')
                }}
                · {{ item.browser || $t('monitor.audit.unknownBrowser') }} ·
                {{ item.platform || $t('monitor.audit.unknownPlatform') }}</p
              >
              <small class="monitor-muted">{{ formatTime(item.login_at) }}</small>
            </template>
          </div>
        </div>
        <p v-else class="monitor-muted">{{ $t('monitor.audit.noLogs') }}</p>
        <h4>{{ $t('monitor.audit.timeline') }}</h4>
        <div v-if="detail.actions.length" class="history-list">
          <div v-for="item in detail.actions" :key="item.id">
            <b>{{ actions[item.action] || item.action }}</b
            ><span
              >{{ item.operator_name || $t('monitor.audit.system') }} ·
              {{ formatTime(item.created_at) }}</span
            >
            <p v-if="item.remark">{{ item.remark }}</p>
          </div>
          <ElButton
            v-if="detail.next_before"
            text
            type="primary"
            :loading="historyLoading"
            @click="moreHistory"
            >{{ $t('monitor.audit.more') }}</ElButton
          >
        </div>
        <p v-else class="monitor-muted">{{ $t('monitor.audit.noActions') }}</p></template
      >
      <p v-else-if="!detailLoading" class="monitor-muted">{{ $t('monitor.audit.unavailable') }}</p>
    </div>
    <template #footer
      ><ElButton @click="visible = false">{{ $t('monitor.common.close') }}</ElButton
      ><ElButton
        v-if="detail && canHandle && detail.allowed_actions.length"
        type="primary"
        @click="openEdit(detail)"
        >{{ $t('monitor.navigation.handle') }}</ElButton
      ></template
    ></ElDialog
  >
  <AuditAction
    v-if="actionDetail && canHandle"
    :detail="actionDetail"
    :remark="draftRemark"
    @refresh="refresh"
    @closed="closeAction"
  />
</template>

<style scoped>
  .detail-title {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 12px;
  }
  .detail-body {
    min-height: 100px;
    overflow-wrap: anywhere;
  }
  .detail-body h4 {
    margin: 22px 0 10px;
  }
  .evidence-list,
  .history-list {
    display: grid;
    gap: 12px;
  }
  .evidence-list > div,
  .history-list > div {
    margin: 0;
    padding: 12px;
    border-radius: 8px;
    background: var(--el-fill-color-light);
  }
  .history-list > div {
    display: grid;
    gap: 5px;
  }
  .history-list p {
    margin: 0;
  }
  .history-list span {
    color: var(--el-text-color-secondary);
    font-size: 12px;
  }
  @media (max-width: 640px) {
    .detail-title {
      flex-direction: column;
    }
  }
</style>
