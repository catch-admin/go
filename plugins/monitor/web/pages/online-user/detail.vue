<script setup lang="ts">
  import { onMounted, ref } from 'vue'
  import { ElDescriptions, ElDescriptionsItem, ElDialog, ElTag } from 'element-plus'
  import { adminRequest } from '@/utils/http'
  import { useMonitorRequest } from '../../useMonitorRequest'
  import { formatTime } from '@/utils/time'
  import { sessionDuration, sessionStates, type SessionDetail } from './types'

  const { id } = defineProps<{ id: number }>()
  const emit = defineEmits<{ closed: [] }>()
  const visible = ref(true)
  const {
    data: detail,
    loading,
    load
  } = useMonitorRequest(
    (signal) => adminRequest.get<SessionDetail>({ url: `/monitor/sessions/${id}`, signal }),
    () => emit('closed')
  )
  onMounted(() => load())
</script>

<template>
  <ElDialog
    v-model="visible"
    :title="$t('monitor.session.details')"
    width="min(620px, 94vw)"
    @closed="emit('closed')"
  >
    <div v-loading="loading" class="min-h-20">
      <ElDescriptions v-if="detail" :column="1" border>
        <ElDescriptionsItem :label="$t('monitor.session.account')"
          >{{ detail.username }}
          <ElTag v-if="detail.is_current" size="small">{{
            $t('monitor.session.currentAccount')
          }}</ElTag></ElDescriptionsItem
        >
        <ElDescriptionsItem
          v-if="detail.department !== undefined"
          :label="$t('monitor.session.department')"
          >{{ detail.department || '—' }}</ElDescriptionsItem
        >
        <ElDescriptionsItem
          v-if="detail.positions !== undefined"
          :label="$t('monitor.session.position')"
          >{{ detail.positions.join($t('monitor.common.separator')) || '—' }}</ElDescriptionsItem
        >
        <ElDescriptionsItem v-if="detail.roles !== undefined" :label="$t('monitor.session.role')">{{
          detail.roles.join($t('monitor.common.separator')) || '—'
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.common.status')">{{
          sessionStates[detail.state]
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.session.ip')">{{
          detail.ip || '—'
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.session.loginTime')">{{
          formatTime(detail.login_at)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('monitor.session.lastSeen')"
          >{{ formatTime(detail.last_seen_at) }}
          <span v-if="detail.activity_source === 'login'">{{
            $t('monitor.session.loginSource')
          }}</span
          ><span v-else-if="detail.activity_source === 'operation'">{{
            $t('monitor.session.logSource')
          }}</span></ElDescriptionsItem
        >
        <ElDescriptionsItem :label="$t('monitor.session.duration')">{{
          sessionDuration(detail.duration_seconds)
        }}</ElDescriptionsItem>
      </ElDescriptions>
      <p v-else-if="!loading" class="monitor-muted">{{ $t('monitor.session.detailsFailed') }}</p>
    </div>
  </ElDialog>
</template>
