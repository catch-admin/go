<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive, shallowRef, watch } from 'vue'
  import { useClipboard } from '@vueuse/core'
  import { Check, CopyDocument } from '@element-plus/icons-vue'
  import { ElButton, ElInput, ElOption, ElSelect, ElTimePicker } from 'element-plus'
  import {
    intervals,
    hourIntervals,
    readRule,
    weekdays,
    weekLabel,
    writeRule,
    type Period
  } from './cron'

  const cron = defineModel<string>({ required: true })
  const { offset, error, next } = defineProps<{ offset: number; error: string; next?: number }>()
  const periods = computed(() => ({
    每天: $t('system.cron.daily'),
    每周: $t('system.cron.weekly'),
    每月: $t('system.cron.monthly'),
    分钟: $t('system.cron.minutes'),
    小时: $t('system.cron.hours'),
    自定义: $t('system.cron.custom')
  }))
  const rule = reactive(readRule(cron.value, offset))
  const { copy, copied } = useClipboard({ legacy: true })
  const custom = shallowRef(rule.period === '自定义' ? cron.value : undefined)

  function choose(period: Period) {
    if (rule.period === '自定义') {
      const parsed = readRule(cron.value, offset)
      if (parsed.period === period) Object.assign(rule, parsed)
    }
    rule.period = period
    if (period === '自定义') cron.value = custom.value ?? cron.value
  }

  function edit(text: string) {
    custom.value = text
    cron.value = text
  }

  watch(
    () => (rule.period === '自定义' ? null : writeRule(rule, offset)),
    (value) => {
      if (value !== null) cron.value = value
    }
  )

  const issue = computed(() => {
    if (!cron.value && rule.period === '每周') return $t('system.cron.choose_day')
    if (!cron.value && rule.period === '每月') return $t('system.cron.month_end')
    return error
  })
  const nextTime = computed(() =>
    next ? new Date(next + offset * 3600000).toISOString().slice(0, 16).replace('T', ' ') : ''
  )
</script>

<template>
  <div class="w-full min-w-0">
    <div class="period">
      <ElSelect
        :model-value="rule.period"
        :aria-label="$t('system.schedule.period')"
        @change="choose"
      >
        <ElOption v-for="(label, period) in periods" :key="period" :label="label" :value="period" />
      </ElSelect>

      <ElSelect
        v-if="rule.period === '分钟'"
        v-model="rule.interval"
        :aria-label="$t('system.cron.minute_interval')"
      >
        <ElOption
          v-for="n in intervals"
          :key="n"
          :label="$t('system.cron.every_minutes', n)"
          :value="n"
        />
      </ElSelect>
      <template v-else-if="rule.period === '小时'">
        <ElSelect v-model="rule.hours" :aria-label="$t('system.cron.hour_interval')">
          <ElOption
            v-for="n in hourIntervals"
            :key="n"
            :label="$t('system.cron.every_hours', n)"
            :value="n"
          />
        </ElSelect>
        <ElSelect v-model="rule.minute" :aria-label="$t('system.cron.minute_of_hour')">
          <ElOption
            v-for="n in 60"
            :key="n"
            :label="
              n === 1 ? $t('system.cron.on_hour') : $t('system.cron.at_minute', { minute: n - 1 })
            "
            :value="n - 1"
          />
        </ElSelect>
      </template>
      <template v-else-if="rule.period !== '自定义'">
        <ElSelect
          v-if="rule.period === '每周'"
          v-model="rule.days"
          multiple
          :aria-label="$t('system.cron.days')"
          :placeholder="$t('system.cron.choose_weekday')"
        >
          <template #header>
            <ElButton link @click="rule.days = [1, 2, 3, 4, 5]">{{
              $t('system.cron.workdays')
            }}</ElButton>
            <ElButton link @click="rule.days = [6, 7]">{{ $t('system.cron.weekend') }}</ElButton>
          </template>
          <template #tag>
            <span v-if="rule.days.length" class="truncate pl-2" :title="weekLabel(rule.days)">{{
              weekLabel(rule.days)
            }}</span>
          </template>
          <ElOption
            v-for="(name, i) in weekdays()"
            :key="name"
            :label="$t('system.cron.weekday', { day: name })"
            :value="i + 1"
          />
        </ElSelect>
        <ElSelect
          v-if="rule.period === '每月'"
          v-model="rule.date"
          :aria-label="$t('system.cron.month_day')"
        >
          <ElOption :label="$t('system.cron.last_day')" value="L" />
          <ElOption
            v-for="n in 31"
            :key="n"
            :label="$t('system.cron.on_date', { date: n })"
            :value="String(n)"
          />
        </ElSelect>
        <ElTimePicker
          v-model="rule.time"
          :aria-label="$t('system.cron.run_time')"
          format="HH:mm"
          value-format="HH:mm"
          :clearable="false"
        />
      </template>
    </div>
    <div class="mt-4 mb-2 font-medium leading-[22px] text-g-800">
      {{ $t('system.cron.expression') }} <span class="text-xs font-normal text-g-600">UTC</span>
    </div>
    <ElInput
      class="expression"
      :model-value="cron"
      :readonly="rule.period !== '自定义'"
      :aria-label="$t('system.cron.utc_expression')"
      :maxlength="255"
      :placeholder="rule.period === '自定义' ? $t('system.cron.placeholder') : '—'"
      spellcheck="false"
      @input="edit"
    >
      <template #suffix>
        <ElButton
          link
          :icon="copied ? Check : CopyDocument"
          :disabled="!cron.trim()"
          :title="copied ? $t('system.ui.copied') : $t('system.cron.copy')"
          :aria-label="$t('system.cron.copy')"
          @click="copy(cron.trim())"
        />
      </template>
    </ElInput>
    <div class="mt-1.5 text-xs leading-5 text-g-600" aria-live="polite">
      <p v-if="issue" class="text-red-500" role="alert">{{ issue }}</p>
      <template v-else>
        <p v-if="rule.period === '自定义'">{{ $t('system.cron.syntax') }}</p>
        <p v-if="rule.period === '每月' && Number(rule.date) > 28">{{ $t('system.cron.skip') }}</p>
        <p>{{
          $t('system.cron.next_run', {
            time: nextTime,
            zone: offset ? $t('system.cron.beijing') : 'UTC'
          })
        }}</p>
      </template>
    </div>
  </div>
</template>

<style scoped>
  .period {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .period > * {
    flex: 1 1 118px;
    min-width: 0;
  }

  .period > :first-child:not(:only-child) {
    flex: 0 0 126px;
  }

  .period :deep(.el-date-editor) {
    width: auto;
  }

  .expression :deep(input) {
    font-family: var(--font-mono, monospace);
  }

  .expression:has(input[readonly]) {
    --el-input-bg-color: var(--admin-gray-100);
  }
</style>
