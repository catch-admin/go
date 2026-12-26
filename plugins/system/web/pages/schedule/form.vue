<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive, shallowRef } from 'vue'
  import { useNow } from '@vueuse/core'
  import {
    ElButton,
    ElInputNumber,
    ElMessage,
    ElOption,
    ElSelect,
    ElSwitch,
    ElTimePicker,
    ElTooltip,
    type FormRules
  } from 'element-plus'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import { textField } from '@/utils/form/fields'
  import { createSchedule, updateSchedule, type Schedule, type ScheduleInput } from '../../api'
  import CronEditor from './CronEditor.vue'
  import ParamsEditor from './ParamsEditor.vue'
  import { forecast, shiftTime } from './cron'

  const { schedule, options, offset } = defineProps<{
    schedule: Schedule | null
    options: { label: string; value: string }[]
    offset: number
  }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const saved = schedule?.options
  const limit = shallowRef(!!saved?.between?.length)
  const range = reactive(
    saved?.between?.length ? saved.between.map((t) => shiftTime(t, offset)) : ['09:00', '18:00']
  )
  const between = computed(() => (limit.value ? range.map((t) => shiftTime(t, -offset)) : []))
  const form = reactive({
    name: schedule?.name ?? '',
    handler: schedule?.handler ?? '',
    cron: schedule?.cron ?? `0 ${9 - offset} * * *`,
    params: schedule?.params ?? '',
    options: {
      without_overlapping: saved?.without_overlapping ?? true,
      overlap_expire: saved?.overlap_expire ?? 1440,
      on_one_runner: saved?.on_one_runner ?? true,
      blocking: saved?.blocking ?? false,
      environments: [...(saved?.environments ?? [])]
    }
  })
  const settings = form.options
  const paramsValid = shallowRef(true)
  const ttlError = computed(() => settings.without_overlapping && !(settings.overlap_expire > 0))
  const rules = computed<FormRules<ScheduleInput>>(() => ({
    name: [
      {
        required: true,
        whitespace: true,
        message: $t('system.schedule.enter_name'),
        trigger: 'blur'
      }
    ],
    handler: [
      { required: true, message: $t('system.schedule.choose_handler'), trigger: 'change' },
      {
        type: 'enum',
        enum: options.map((option) => option.value),
        message: $t('system.schedule.available_handler'),
        trigger: 'change'
      }
    ]
  }))
  const items = computed<FormItem[]>(() => [
    textField('name', $t('system.schedule.name'), $t('system.schedule.enter_name'), 128),
    {
      key: 'handler',
      label: $t('system.schedule.handler'),
      type: 'select',
      props: {
        options,
        filterable: true,
        placeholder: options.length
          ? $t('system.schedule.choose_handler')
          : $t('system.schedule.no_handler'),
        noDataText: $t('system.schedule.enable_provider')
      }
    },
    { key: 'cron', label: $t('system.schedule.period') },
    { key: 'options', label: '' }
  ])
  const now = useNow({ interval: 1000 })
  const minute = computed(() => Math.floor(+now.value / 60000) * 60000)
  const plan = computed(() => forecast(form.cron, between.value, minute.value))
  const valid = computed(() => !plan.value.error && paramsValid.value && !ttlError.value)

  async function save() {
    const { name, handler, cron, params } = form
    const input: ScheduleInput = {
      name,
      handler,
      cron: cron.trim(),
      params: params.trim(),
      options: {
        ...settings,
        overlap_expire: settings.without_overlapping ? settings.overlap_expire : undefined,
        between: between.value
      }
    }
    if (schedule) await updateSchedule(schedule.id, input)
    else await createSchedule(input)
    ElMessage.success(schedule ? $t('system.schedule.updated') : $t('system.schedule.created'))
  }
</script>

<template>
  <AdminFormDialog
    :title="schedule ? $t('system.schedule.edit') : $t('system.schedule.add')"
    width="min(872px, 96vw)"
    class="schedule-dialog"
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @saved="emit('saved')"
    @closed="emit('closed')"
  >
    <template #cron>
      <CronEditor v-model="form.cron" :offset="offset" :error="plan.error" :next="plan.times[0]" />
    </template>
    <template #options>
      <div class="settings-pane">
        <h3 class="text-sm font-medium text-g-800">{{ $t('system.schedule.advanced') }}</h3>
        <div class="advanced">
          <div class="setting">
            <ElTooltip :content="$t('system.schedule.overlap_hint')" placement="top">
              <span tabindex="0">{{ $t('system.schedule.overlap') }}</span>
            </ElTooltip>
            <ElSwitch
              v-model="settings.without_overlapping"
              :aria-label="$t('system.schedule.overlap')"
            />
          </div>
          <div v-if="settings.without_overlapping" class="setting">
            <ElTooltip :content="$t('system.schedule.lock_hint')" placement="top">
              <span tabindex="0">{{ $t('system.schedule.lock') }}</span>
            </ElTooltip>
            <div class="flex items-center gap-2">
              <ElInputNumber
                v-model="settings.overlap_expire"
                :min="1"
                :precision="0"
                controls-position="right"
                :aria-label="$t('system.schedule.lock_minutes')"
                class="w-30!"
              />
              {{ $t('system.cron.minute') }}
            </div>
          </div>
          <p v-if="ttlError" class="error">{{ $t('system.schedule.enter_minutes') }}</p>
          <div class="setting">
            <ElTooltip :content="$t('system.schedule.single_hint')" placement="top">
              <span tabindex="0">{{ $t('system.schedule.single') }}</span>
            </ElTooltip>
            <ElSwitch v-model="settings.on_one_runner" :aria-label="$t('system.schedule.single')" />
          </div>
          <div class="setting">
            <ElTooltip :content="$t('system.schedule.block_hint')" placement="top">
              <span tabindex="0">{{ $t('system.schedule.block') }}</span>
            </ElTooltip>
            <ElSwitch v-model="settings.blocking" :aria-label="$t('system.schedule.block')" />
          </div>
          <div class="setting">
            <span>{{ $t('system.schedule.window') }}</span>
            <ElSwitch v-model="limit" :aria-label="$t('system.schedule.window')" />
          </div>
          <div v-if="limit" class="flex flex-wrap items-center gap-2">
            <span class="w-full text-xs text-g-600">
              {{ $t('system.schedule.zone', { zone: offset ? $t('system.cron.beijing') : 'UTC' }) }}
            </span>
            <ElTimePicker
              v-model="range[0]"
              :aria-label="$t('system.schedule.start')"
              class="min-w-0! flex-1!"
              format="HH:mm"
              value-format="HH:mm"
              :clearable="false"
            />
            <span>{{
              range[1] < range[0] ? $t('system.schedule.next_day') : $t('system.schedule.to')
            }}</span>
            <ElTimePicker
              v-model="range[1]"
              :aria-label="$t('system.schedule.end')"
              class="min-w-0! flex-1!"
              format="HH:mm"
              value-format="HH:mm"
              :clearable="false"
            />
          </div>
          <div>
            <div class="mb-1">{{ $t('system.schedule.environment') }}</div>
            <ElSelect
              v-model="settings.environments"
              multiple
              filterable
              allow-create
              default-first-option
              clearable
              :aria-label="$t('system.schedule.environment')"
              :placeholder="$t('system.schedule.env_hint')"
            >
              <ElOption
                v-for="env in ['production', 'staging', 'testing', 'local']"
                :key="env"
                :label="env"
                :value="env"
              />
            </ElSelect>
          </div>
          <ParamsEditor v-model="form.params" @valid="paramsValid = $event" />
        </div>
      </div>
    </template>
    <template #footer="{ formId, saving, cancel }">
      <ElButton :disabled="saving" @click="cancel">{{ $t('system.ui.cancel') }}</ElButton>
      <ElButton
        type="primary"
        :disabled="!valid"
        :loading="saving"
        native-type="submit"
        :form="formId"
        >{{ $t('system.ui.save') }}</ElButton
      >
    </template>
  </AdminFormDialog>
</template>

<style scoped>
  :global(.el-dialog.schedule-dialog) {
    display: flex;
    flex-direction: column;
    max-height: calc(100dvh - 32px);
  }

  :global(.schedule-dialog .el-dialog__body) {
    padding-block: 4px 0 !important;
    padding-inline: 10px !important;
    margin-inline: -10px;
    overflow: hidden auto;
  }

  :global(.schedule-dialog .el-dialog__footer) {
    padding-block-start: 12px;
  }

  :global(.schedule-dialog .el-col:last-child > .el-form-item) {
    margin-bottom: 0;
  }

  :global(.schedule-dialog .el-select__wrapper) {
    min-height: var(--el-component-custom-height);
  }

  :global(.schedule-dialog .el-form-item__label) {
    height: 22px !important;
    line-height: 22px !important;
  }

  .settings-pane {
    width: 100%;
    min-width: 0;
    line-height: 22px;
  }

  @container (width >= 700px) {
    :global(.schedule-dialog .admin-editor-form > .el-row) {
      display: grid;
      grid-template-rows: auto auto 1fr;
      grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
      column-gap: 18px;
    }

    :global(.schedule-dialog .admin-editor-form > .el-row > .el-col:last-child) {
      grid-area: 1 / 2 / -1;
    }

    .settings-pane {
      padding-left: 28px;
      border-left: 1px solid var(--admin-line-soft);
    }
  }

  .advanced {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 9px;
    margin-top: 10px;
    line-height: 1.6;
  }

  .setting {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    justify-content: space-between;
  }

  .setting > span[tabindex] {
    cursor: help;
  }

  .error {
    font-size: 12px;
    color: var(--el-color-danger);
  }
</style>
