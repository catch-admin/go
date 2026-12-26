<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import {
    ElButton,
    ElDialog,
    ElDrawer,
    ElMessage,
    ElRadioButton,
    ElRadioGroup,
    ElTag
  } from 'element-plus'
  import AdminSearchBar, {
    type SearchFormItem
  } from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { formatDateTime } from '@/utils/date'
  import { searchSelect } from '@/utils/form/fields'
  import { getScheduleRuns, type Schedule, type ScheduleRun } from '../../api'

  const { schedule } = defineProps<{ schedule?: Schedule }>()
  const emit = defineEmits<{ closed: [] }>()
  const failure = shallowRef<ScheduleRun>()
  const filters = ref<{
    status: '' | 'failed'
    trigger?: ScheduleRun['trigger']
    from?: number
    to?: number
  }>({ status: '' })
  const searchItems = computed<SearchFormItem[]>(() => [
    searchSelect('trigger', $t('system.runs.trigger'), $t('system.runs.all_triggers'), [
      { label: $t('system.runs.auto'), value: 'auto' },
      { label: $t('system.runs.manual'), value: 'manual' }
    ]),
    {
      key: 'from',
      label: $t('system.runs.start_date'),
      type: 'date',
      props: { valueFormat: 'x', placeholder: $t('system.runs.choose_date') }
    },
    {
      key: 'to',
      label: $t('system.runs.end_date'),
      type: 'date',
      props: { valueFormat: 'x', placeholder: $t('system.runs.choose_date') }
    }
  ])
  const { tableProps, columnChecks, search, resetSearchParams, refreshData } = useTable({
    core: {
      apiFn: getScheduleRuns,
      apiParams: { size: 20, schedule_id: schedule?.id },
      columnsFactory: () => [
        { prop: 'name', label: $t('system.schedule.name'), minWidth: 146, useSlot: true },
        { prop: 'status', label: $t('system.runs.result'), width: 106, useSlot: true },
        {
          prop: 'trigger',
          label: $t('system.runs.trigger'),
          minWidth: 120,
          formatter: (row) =>
            row.trigger === 'auto'
              ? $t('system.runs.auto')
              : $t('system.runs.manual_by', { id: row.admin_id })
        },
        {
          prop: 'started_at',
          label: $t('system.schedule.start'),
          width: 175,
          formatter: (row) => formatDateTime(row.started_at)
        },
        {
          prop: 'finished_at',
          label: $t('system.schedule.end'),
          width: 175,
          formatter: (row) => formatDateTime(row.finished_at)
        },
        {
          prop: 'duration',
          label: $t('system.logs.duration'),
          width: 105,
          formatter: (row) => (row.status === 'running' ? '—' : String(row.duration))
        }
      ]
    }
  })

  function applyFilters(status = filters.value.status) {
    const { trigger, from, to } = filters.value
    if (from != null && to != null && Number(from) > Number(to)) {
      ElMessage.warning($t('system.runs.invalid_dates'))
      return
    }
    filters.value.status = status
    const end = to != null ? new Date(Number(to)) : undefined
    return search({
      schedule_id: schedule?.id,
      status: status || undefined,
      trigger,
      started_from: from != null ? from / 1000 : undefined,
      started_to: end && end.setDate(end.getDate() + 1) / 1000
    })
  }
</script>

<template>
  <ElDrawer
    :model-value="true"
    :title="
      schedule ? $t('system.runs.history', { name: schedule.name }) : $t('system.schedule.all_runs')
    "
    size="min(1024px, 100vw)"
    @closed="emit('closed')"
  >
    <div class="admin-full-height h-full! min-h-[480px]">
      <AdminSearchBar
        v-model="filters"
        :items="searchItems"
        @search="applyFilters()"
        @reset="resetSearchParams"
      />
      <AdminTablePanel
        v-bind="tableProps"
        v-model:column-checks="columnChecks"
        :pagination-options="{ layout: 'total, prev, pager, next, sizes', pagerCount: 5 }"
        :error-text="$t('system.runs.load_failed')"
        :empty-text="
          filters.status === 'failed' ? $t('system.runs.no_failures') : $t('system.runs.empty')
        "
        @refresh="refreshData"
      >
        <template #toolbar>
          <ElRadioGroup
            :model-value="filters.status"
            :aria-label="$t('system.runs.result')"
            @update:model-value="applyFilters($event === 'failed' ? 'failed' : '')"
          >
            <ElRadioButton value="">{{ $t('system.ui.all') }}</ElRadioButton>
            <ElRadioButton value="failed">{{ $t('system.runs.failures') }}</ElRadioButton>
          </ElRadioGroup>
        </template>
        <template #name="{ row }">
          <div class="truncate" :title="row.name">{{ row.name }}</div>
          <code class="block truncate text-xs text-g-600" :title="row.handler">{{
            row.handler
          }}</code>
        </template>
        <template #status="{ row }">
          <ElButton
            v-if="row.status === 'failed'"
            type="danger"
            link
            :title="$t('system.runs.view_reason')"
            @click="failure = row"
          >
            {{ $t('system.runs.failure_details') }}
          </ElButton>
          <ElTag v-else-if="row.status === 'success'" type="success">{{
            $t('system.ui.success')
          }}</ElTag>
          <ElTag v-else type="primary">{{ $t('system.runs.running') }}</ElTag>
        </template>
      </AdminTablePanel>
    </div>
    <ElDialog
      :model-value="!!failure"
      :title="$t('system.logs.reason')"
      width="min(540px, 92vw)"
      append-to-body
      @closed="failure = undefined"
    >
      <div class="mb-2 break-all">
        {{ failure?.name }} · {{ formatDateTime(failure?.started_at) }}
      </div>
      <pre class="max-h-[50vh] overflow-auto whitespace-pre-wrap break-all">{{
        failure?.error || $t('system.runs.no_reason')
      }}</pre>
    </ElDialog>
  </ElDrawer>
</template>
