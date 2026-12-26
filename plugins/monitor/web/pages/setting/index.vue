<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive, useTemplateRef, watch } from 'vue'
  import {
    ElButton,
    ElEmpty,
    ElForm,
    ElFormItem,
    ElInputNumber,
    ElMessage,
    ElMessageBox,
    ElSkeleton,
    ElSwitch,
    ElTimePicker
  } from 'element-plus'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import { adminRequest } from '@/utils/http'
  import type { Operations } from '../../types/api.generated'
  import { timeZone } from '@/utils/time'

  type Update = Operations['monitor.settings.update']
  type Settings = Update['body']
  type SettingsDetail = Operations['monitor.settings.show']['response']['data']
  type Limits = SettingsDetail['limits']

  function numberProps(bounds: Limits['active_minutes']) {
    return { ...bounds, precision: 0, controlsPosition: 'right' as const }
  }

  const emit = defineEmits<{ dirty: [value: boolean]; saving: [value: boolean] }>()
  const samplers = computed(
    () =>
      [
        { key: 'sample_online', label: $t('monitor.session.online') },
        { key: 'sample_server', label: $t('monitor.overview.server') },
        { key: 'sample_cache', label: $t('monitor.overview.cache') }
      ] as const
  )
  const resources = computed(
    () =>
      [
        { label: 'CPU', warning: 'cpu_warning', critical: 'cpu_critical' },
        { label: $t('monitor.metric.ram'), warning: 'memory_warning', critical: 'memory_critical' },
        { label: $t('monitor.metric.rootDisk'), warning: 'disk_warning', critical: 'disk_critical' }
      ] as const
  )
  const cacheFields = computed(
    () =>
      [
        { key: 'hit_rate_warning', label: $t('monitor.settings.hitRate') },
        { key: 'min_lookups', label: $t('monitor.settings.lookups') },
        { key: 'probe_timeout_ms', label: $t('monitor.settings.timeout') }
      ] as const
  )

  const { hasAction } = useAction()
  const canView = computed(() => hasAction('monitor.settings.show'))
  const canUpdate = computed(() => hasAction('monitor.settings.update'))
  const url = '/monitor/settings'
  const form = useTemplateRef<InstanceType<typeof ElForm>>('form')
  const { data, loading, failed, load } = useAsyncList<{
    saved: Settings
    draft: Settings
    limits: Limits
  } | null>(async (signal) => {
    if (!canView.value) return null
    const { limits, ...saved } = await adminRequest.get<SettingsDetail>({
      url,
      signal
    })
    return reactive({ saved, draft: { ...saved }, limits })
  }, null)
  const draft = computed(() => data.value?.draft)
  const limits = computed(() => data.value?.limits)
  const dirty = computed(
    () => !!data.value && JSON.stringify(data.value.saved) !== JSON.stringify(data.value.draft)
  )
  const required = computed(() => ({ required: true, message: $t('monitor.settings.required') }))
  function undo() {
    if (!data.value) return
    Object.assign(data.value.draft, data.value.saved)
    form.value?.clearValidate()
  }

  function cleanupChanges(draft: Settings, saved: Settings) {
    const changes: string[] = []
    if (
      draft.prune_samples &&
      (!saved.prune_samples || draft.retention_days < saved.retention_days)
    )
      changes.push($t('monitor.settings.removeSamples', { value: draft.retention_days }))
    if (draft.evidence_days && (!saved.evidence_days || draft.evidence_days < saved.evidence_days))
      changes.push($t('monitor.settings.clearEvidence', { value: draft.evidence_days }))
    if (draft.event_days && (!saved.event_days || draft.event_days < saved.event_days))
      changes.push($t('monitor.settings.removeEvents', { value: draft.event_days }))
    return changes
  }

  const { saving, submit } = useFormSubmit(form, async () => {
    if (!data.value || !canUpdate.value) return
    const { draft, saved, limits } = data.value
    const resource = resources.value.find((row) => draft[row.warning] >= draft[row.critical])
    if (resource) {
      ElMessage.warning($t('monitor.settings.threshold', { resource: resource.label }))
      return
    }
    if (draft.event_days && draft.event_days < limits.min_event_days) {
      ElMessage.warning($t('monitor.settings.retention', { value: limits.min_event_days }))
      return
    }
    if (draft.event_days && draft.evidence_days > draft.event_days) {
      ElMessage.warning($t('monitor.settings.evidence_days'))
      return
    }
    const changes = cleanupChanges(draft, saved)
    if (changes.length) {
      const confirmed = await ElMessageBox.confirm(
        $t('monitor.settings.confirm', {
          time: draft.prune_at,
          zone: timeZone.value,
          changes: changes.join($t('monitor.settings.and'))
        }),
        $t('monitor.settings.confirmCleanup'),
        {
          type: 'warning',
          confirmButtonText: $t('monitor.settings.confirmSave'),
          cancelButtonText: $t('monitor.common.cancel')
        }
      ).catch(() => false)
      if (!confirmed) return
    }
    const result = await adminRequest.put<Update['response']['data']>({ url, data: draft })
    Object.assign(saved, result)
    Object.assign(draft, result)
    ElMessage.success($t('monitor.settings.saved'))
  })
  watch(dirty, (value) => emit('dirty', value))
  watch(saving, (value) => emit('saving', value))
</script>

<template>
  <ElEmpty v-if="!canView" :description="$t('httpMsg.forbidden')" />
  <ElSkeleton v-else-if="loading" :rows="5" animated />
  <ElEmpty v-else-if="failed" :description="$t('monitor.settings.failed')"
    ><ElButton @click="load">{{ $t('monitor.common.reload') }}</ElButton></ElEmpty
  >
  <ElForm
    v-else-if="draft && limits"
    ref="form"
    :model="draft"
    :disabled="saving || !canUpdate"
    label-position="top"
    class="settings-form max-w-3xl py-2"
    :validate-on-rule-change="false"
    @submit.prevent="submit()"
  >
    <h3>{{ $t('monitor.settings.sampling') }}</h3>
    <div class="grid gap-x-5 sm:grid-cols-2">
      <ElFormItem :label="$t('monitor.settings.active')" prop="active_minutes" :rules="required">
        <ElInputNumber v-model="draft.active_minutes" v-bind="numberProps(limits.active_minutes)" />
        <p class="hint w-full">{{ $t('monitor.settings.activeHint') }}</p>
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.delay')" prop="delay_minutes" :rules="required">
        <ElInputNumber v-model="draft.delay_minutes" v-bind="numberProps(limits.delay_minutes)" />
        <p class="hint w-full">{{ $t('monitor.settings.delayHint') }}</p>
      </ElFormItem>
    </div>
    <ElFormItem :label="$t('monitor.settings.interval')">
      <div class="flex flex-wrap gap-x-8">
        <ElSwitch
          v-for="item in samplers"
          :key="item.key"
          v-model="draft[item.key]"
          :active-text="item.label"
          :aria-label="$t('monitor.settings.sample', { label: item.label })"
        />
      </div>
      <p class="hint w-full">{{ $t('monitor.settings.pauseHint') }}</p>
    </ElFormItem>

    <h3>{{ $t('monitor.settings.alerts') }}</h3>
    <div class="grid grid-cols-[auto_1fr_1fr] gap-x-3 sm:gap-x-5">
      <span></span><span class="column">{{ $t('monitor.settings.warning') }}</span
      ><span class="column">{{ $t('monitor.settings.critical') }}</span>
      <template v-for="row in resources" :key="row.warning">
        <span class="pt-1 text-sm">{{ row.label }}</span>
        <ElFormItem :prop="row.warning" :rules="required">
          <ElInputNumber
            v-model="draft[row.warning]"
            :aria-label="$t('monitor.settings.warningLabel', { label: row.label })"
            v-bind="numberProps(limits[row.warning])"
          />
        </ElFormItem>
        <ElFormItem :prop="row.critical" :rules="required">
          <ElInputNumber
            v-model="draft[row.critical]"
            :aria-label="$t('monitor.settings.criticalLabel', { label: row.label })"
            v-bind="numberProps(limits[row.critical])"
          />
        </ElFormItem>
      </template>
    </div>
    <h3>{{ $t('monitor.settings.cache') }}</h3>
    <div class="grid gap-x-5 sm:grid-cols-3">
      <ElFormItem
        v-for="item in cacheFields"
        :key="item.key"
        :label="item.label"
        :prop="item.key"
        :rules="required"
      >
        <ElInputNumber v-model="draft[item.key]" v-bind="numberProps(limits[item.key])" />
      </ElFormItem>
    </div>
    <p class="hint mb-6">{{ $t('monitor.settings.redis') }}</p>

    <h3>{{ $t('monitor.navigation.security') }}</h3>
    <div class="grid gap-x-5 sm:grid-cols-2">
      <ElFormItem :label="$t('monitor.settings.scan')" prop="auto_audit">
        <ElSwitch v-model="draft.auto_audit" :aria-label="$t('monitor.settings.scan')" />
        <p class="hint w-full">{{ $t('monitor.settings.pauseScan') }}</p>
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.backlog')" prop="backlog_minutes" :rules="required">
        <ElInputNumber
          v-model="draft.backlog_minutes"
          :disabled="!draft.auto_audit || undefined"
          v-bind="numberProps(limits.backlog_minutes)"
        />
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.initial')" prop="initial_hours" :rules="required">
        <ElInputNumber
          v-model="draft.initial_hours"
          :disabled="!draft.auto_audit || undefined"
          v-bind="numberProps(limits.initial_hours)"
        />
        <p class="hint w-full">{{ $t('monitor.settings.initialHint') }}</p>
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.manual')" prop="analysis_hours" :rules="required">
        <ElInputNumber v-model="draft.analysis_hours" v-bind="numberProps(limits.analysis_hours)" />
        <p class="hint w-full">{{ $t('monitor.settings.manualHint') }}</p>
      </ElFormItem>
    </div>

    <h3>{{ $t('monitor.settings.retentionTitle') }}</h3>
    <div class="grid gap-x-5 sm:grid-cols-2">
      <ElFormItem :label="$t('monitor.settings.cleanup')" prop="prune_samples">
        <ElSwitch v-model="draft.prune_samples" :aria-label="$t('monitor.settings.cleanup')" />
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.samples')" prop="retention_days" :rules="required">
        <ElInputNumber
          v-model="draft.retention_days"
          :disabled="!draft.prune_samples || undefined"
          v-bind="numberProps(limits.retention_days)"
        />
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.events')" prop="event_days" :rules="required">
        <ElInputNumber v-model="draft.event_days" v-bind="numberProps(limits.event_days)" />
        <p class="hint w-full">{{
          $t('monitor.settings.eventsHint', { value: limits.min_event_days })
        }}</p>
      </ElFormItem>
      <ElFormItem :label="$t('monitor.settings.evidence')" prop="evidence_days" :rules="required">
        <ElInputNumber v-model="draft.evidence_days" v-bind="numberProps(limits.evidence_days)" />
        <p class="hint w-full">{{ $t('monitor.settings.evidenceHint') }}</p>
      </ElFormItem>
      <ElFormItem
        :label="$t('monitor.settings.schedule', { timeZone })"
        prop="prune_at"
        :rules="{ required: true, message: $t('monitor.settings.selectTime') }"
      >
        <ElTimePicker
          v-model="draft.prune_at"
          format="HH:mm"
          value-format="HH:mm"
          :clearable="false"
        />
      </ElFormItem>
    </div>
    <div v-if="canUpdate" class="flex flex-wrap items-center pt-2">
      <ElButton type="primary" native-type="submit" v-ripple :loading="saving" :disabled="!dirty">{{
        $t('monitor.settings.save')
      }}</ElButton>
      <ElButton v-if="dirty" @click="undo">{{ $t('monitor.settings.undo') }}</ElButton>
    </div>
  </ElForm>
</template>

<style scoped>
  .hint {
    margin-top: 6px;
    color: var(--admin-gray-600);
    font-size: 13px;
    line-height: 1.6;
  }
  h3 {
    margin-bottom: 16px;
    font-size: 15px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  h3:not(:first-child) {
    padding-top: 22px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .column {
    margin-bottom: 8px;
    font-size: 14px;
    color: var(--el-text-color-regular);
  }
  :deep(.el-input-number),
  :deep(.el-date-editor.el-input) {
    width: 100%;
  }
</style>
