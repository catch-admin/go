<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, ref, shallowRef } from 'vue'
  import { ElAlert, ElButton, ElEmpty, ElMessage, ElTag } from 'element-plus'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import MoreActionsMenu from '@/components/core/forms/more-actions-menu/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTable } from '@/hooks/core/useTable'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { formatDateTime } from '@/utils/date'
  import { searchInput, searchSelect } from '@/utils/form/fields'
  import { ApiStatus } from '@/utils/http/status'
  import EnabledStatus from '@plugins/admin/web/components/EnabledStatus.vue'
  import { statusSearchField } from '@plugins/admin/web/components/formFields'
  import {
    deleteSchedule,
    getScheduleHandlers,
    getSchedules,
    runSchedule,
    setScheduleStatus,
    type Schedule,
    type ScheduleFilters,
    type ScheduleHandlers
  } from '../../api'
  import ScheduleForm from './form.vue'
  import ScheduleRuns from './runs.vue'
  import { describe } from './cron'

  defineOptions({ name: 'Schedule' })

  const { hasAction } = useAction()
  const system = useSystemConfigStore()
  const offset = computed(() => (system.config?.timezone === 'Asia/Shanghai' ? 8 : 0))
  const canList = computed(() => hasAction('permission.schedules.index'))
  const canViewRuns = computed(() => hasAction('permission.schedule-runs.index'))
  const { visible, data: editing, isEdit, openCreate, openEdit, close } = useFormDialog<Schedule>()
  const { run, pending, isPending } = useRowAction<number>()
  const history = shallowRef<{ schedule?: Schedule }>()
  const filters = ref<ScheduleFilters>({})
  const {
    data: handlers,
    loading,
    failed,
    load
  } = useAsyncList<ScheduleHandlers>(
    (signal) => (canList.value ? getScheduleHandlers(signal) : Promise.resolve({})),
    {},
    { clearOnError: true }
  )
  const options = computed(() =>
    Object.entries(handlers.value).map(([value, title]) => ({
      label: `${formatMenuTitle(title)} (${value})`,
      value
    }))
  )
  const searchItems = computed(() => [
    searchInput('keyword', $t('system.schedule.name'), $t('system.schedule.enter_name')),
    searchSelect(
      'handler',
      $t('system.schedule.handler'),
      $t('system.schedule.all_handlers'),
      options.value
    ),
    statusSearchField
  ])
  const {
    tableProps,
    columnChecks,
    search,
    resetSearchParams,
    refreshData,
    refreshCreate,
    refreshRemove
  } = useTable({
    core: {
      apiFn: getSchedules,
      immediate: canList.value,
      apiParams: { size: 20 },
      columnsFactory: () => [
        {
          prop: 'name',
          label: $t('system.schedule.name'),
          minWidth: 160,
          showOverflowTooltip: true
        },
        { prop: 'handler', label: $t('system.schedule.handler'), minWidth: 195, useSlot: true },
        {
          prop: 'cron',
          label: $t('system.schedule.period'),
          minWidth: 210,
          useSlot: true,
          showOverflowTooltip: true
        },
        { prop: 'status', label: $t('system.ui.status'), width: 90, useSlot: true },
        {
          prop: 'created_at',
          label: $t('system.ui.created_at'),
          width: 180,
          formatter: (row) => formatDateTime(row.created_at)
        },
        {
          prop: 'operation',
          label: $t('system.ui.actions'),
          width: 176,
          fixed: 'right',
          useSlot: true,
          visible:
            canViewRuns.value ||
            hasAction('permission.schedules.update') ||
            hasAction('permission.schedule-runs.store') ||
            hasAction('permission.schedules.destroy')
        }
      ]
    }
  })

  function refresh() {
    return Promise.all([load(), refreshData()])
  }

  function toggle(row: Schedule) {
    const status = row.status === 1 ? 2 : 1
    return run(row.id, {
      name: 'toggle',
      request: (id) => setScheduleStatus(id, status),
      success: status === 1 ? $t('system.schedule.enabled') : $t('system.schedule.disabled'),
      onSuccess: refreshRemove
    })
  }

  function execute(row: Schedule) {
    return run(row.id, {
      name: 'run',
      confirm: {
        title: $t('system.navigation.run'),
        action: $t('system.schedule.run_confirm'),
        message: $t('system.schedule.confirm_run', { name: row.name })
      },
      request: runSchedule,
      success: $t('system.schedule.ran'),
      onError: (error) => {
        if (
          error.code === ApiStatus.requestTimeout ||
          error.code === ApiStatus.gatewayTimeout ||
          (error.code === ApiStatus.error && error.url && !error.data)
        ) {
          ElMessage.warning($t('system.schedule.unknown'))
        } else {
          ElMessage.error(error.message)
        }
      }
    })
  }

  function remove(row: Schedule) {
    return run(row.id, {
      name: 'delete',
      confirm: {
        title: $t('system.schedule.delete'),
        action: $t('system.ui.confirm_delete'),
        message: $t('system.schedule.confirm_delete', { name: row.name })
      },
      request: deleteSchedule,
      success: $t('system.schedule.deleted'),
      onSuccess: refreshRemove
    })
  }
</script>

<template>
  <div class="admin-full-height">
    <ElEmpty v-if="!canList" :description="$t('system.schedule.forbidden')" class="admin-card">
      <ElButton v-if="canViewRuns" @click="history = {}">{{
        $t('system.schedule.all_runs')
      }}</ElButton>
    </ElEmpty>
    <template v-else>
      <ElAlert
        v-if="failed"
        type="warning"
        :title="$t('system.schedule.handlers_failed')"
        :closable="false"
      >
        <ElButton link type="primary" @click="load">{{ $t('system.ui.reload') }}</ElButton>
      </ElAlert>
      <AdminSearchBar
        v-model="filters"
        :items="searchItems"
        search-on-enter
        @search="search"
        @reset="resetSearchParams"
      />
      <AdminTablePanel
        v-bind="tableProps"
        v-model:column-checks="columnChecks"
        :pagination-options="{ layout: 'total, prev, pager, next, sizes', pagerCount: 5 }"
        :error-text="$t('system.schedule.load_failed')"
        :empty-text="$t('system.schedule.empty')"
        @refresh="refresh"
      >
        <template #toolbar>
          <ElButton
            v-if="hasAction('permission.schedules.store')"
            v-ripple
            type="primary"
            :disabled="loading || failed"
            @click="openCreate()"
          >
            {{ $t('system.navigation.add_task') }}
          </ElButton>
          <ElButton v-if="canViewRuns" v-ripple @click="history = {}">{{
            $t('system.schedule.all_runs')
          }}</ElButton>
        </template>
        <template #handler="{ row }">
          <div
            v-if="handlers[row.handler]"
            class="truncate"
            :title="formatMenuTitle(handlers[row.handler])"
          >
            {{ formatMenuTitle(handlers[row.handler]) }}
          </div>
          <ElTag v-else-if="!loading && !failed" type="warning" size="small">{{
            $t('system.schedule.unavailable')
          }}</ElTag>
          <code class="block truncate text-xs text-g-600" :title="row.handler">{{
            row.handler
          }}</code>
        </template>
        <template #cron="{ row }">
          <div class="truncate">
            {{ describe(row.cron, offset) }}
            <span class="text-xs text-g-600">{{ offset ? $t('system.cron.beijing') : 'UTC' }}</span>
          </div>
          <code class="block truncate text-xs text-g-600">UTC · {{ row.cron }}</code>
        </template>
        <template #status="{ row }">
          <EnabledStatus
            :editable="hasAction('permission.schedules.enable')"
            :status="row.status"
            :label="$t('system.ui.enabled_state', { name: row.name })"
            :disabled="pending || (row.status !== 1 && !handlers[row.handler])"
            :loading="isPending(row.id, 'toggle')"
            @toggle="toggle(row)"
          />
        </template>
        <template #operation="{ row }">
          <div class="inline-flex items-center gap-1">
            <TableActionButton
              v-if="hasAction('permission.schedules.update')"
              type="edit"
              :title="$t('system.navigation.edit_task')"
              compact
              :disabled="pending || loading || failed"
              @click="openEdit(row)"
            />
            <TableActionButton
              v-if="hasAction('permission.schedule-runs.store')"
              type="view"
              icon="ri:play-circle-line"
              :title="$t('system.navigation.run')"
              compact
              :disabled="pending || !handlers[row.handler]"
              :loading="isPending(row.id, 'run')"
              @click="execute(row)"
            />
            <TableActionButton
              v-if="canViewRuns"
              type="view"
              icon="ri:history-line"
              :title="$t('system.schedule.runs')"
              compact
              @click="history = { schedule: row }"
            />
            <MoreActionsMenu
              v-if="hasAction('permission.schedules.destroy')"
              :list="[
                {
                  key: 'delete',
                  label: $t('system.navigation.delete_task'),
                  icon: 'ri:delete-bin-line',
                  disabled: pending,
                  color: 'var(--el-color-danger)'
                }
              ]"
              @click="remove(row)"
            />
          </div>
        </template>
      </AdminTablePanel>
      <ScheduleForm
        v-if="visible"
        :schedule="editing"
        :offset="offset"
        :options="options"
        @closed="close"
        @saved="isEdit ? refreshRemove() : refreshCreate()"
      />
    </template>
    <ScheduleRuns
      v-if="canViewRuns && history"
      :schedule="history.schedule"
      @closed="history = undefined"
    />
  </div>
</template>
