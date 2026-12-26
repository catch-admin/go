<script setup lang="ts">
  import { ref, watch } from 'vue'
  import { ElButton, ElRadioButton, ElRadioGroup } from 'element-plus'
  import { adminRequest } from '@/utils/http'
  import { formatTime } from '@/utils/time'
  import { useMonitorRequest } from '../../useMonitorRequest'
  import type { Operations } from '../../types/api.generated'
  import type { RuleDraft, RuleMetadata } from './types'

  type Preview = Operations['monitor.audit-rules.preview']
  const props = defineProps<{ draft: RuleDraft; policy: RuleMetadata }>()
  const hours = ref(props.policy.default_preview_hours)
  const {
    data: result,
    loading,
    load: preview,
    clear
  } = useMonitorRequest((signal) =>
    adminRequest.post<Preview['response']['data']>({
      url: '/monitor/audit-rule-previews',
      params: { hours: hours.value } satisfies Preview['query'],
      data: props.draft satisfies Preview['body'],
      signal
    })
  )

  watch([() => props.draft, hours], clear, { deep: true })
</script>

<template>
  <section class="mt-6">
    <div class="flex flex-wrap gap-3">
      <ElRadioGroup v-model="hours" :aria-label="$t('monitor.rules.range')">
        <ElRadioButton v-for="value in policy.preview_hours" :key="value" :value="value">
          {{
            value > 24 && value % 24 === 0
              ? $t('monitor.rules.lastDays', { value: value / 24 })
              : $t('monitor.time.lastHours', { value })
          }}
        </ElRadioButton>
      </ElRadioGroup>
      <ElButton :loading="loading" @click="preview">{{ $t('monitor.rules.preview') }}</ElButton>
    </div>
    <p class="my-3 text-xs text-[var(--el-text-color-secondary)]">{{
      $t('monitor.rules.previewHint')
    }}</p>
    <template v-if="result">
      <p>{{
        $t('monitor.rules.previewCounts', {
          scanned: result.scanned,
          matched: result.matched,
          events: result.events,
          admins: result.admins
        })
      }}</p>
      <p v-if="!result.scanned" class="mt-2">{{ $t('monitor.rules.noLogs') }}</p>
      <ul v-else-if="result.samples.length" class="mt-3 space-y-1">
        <li v-for="(sample, index) in result.samples" :key="index">{{
          $t('monitor.rules.evidence', {
            time: formatTime(sample.at),
            ip: sample.ip,
            count: sample.count
          })
        }}</li>
      </ul>
    </template>
  </section>
</template>
