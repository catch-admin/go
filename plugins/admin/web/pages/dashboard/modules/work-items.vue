<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onMounted, reactive, shallowRef, watch, watchEffect } from 'vue'
  import { useDocumentVisibility } from '@vueuse/core'
  import { ElButton, ElDialog, ElEmpty, ElMessageBox, ElSkeleton, ElTag } from 'element-plus'
  import { getExcelTasks, type ExcelTask } from '@/api/excel'
  import { getNotifications, type NotificationItem } from '@/api/notification'
  import ExcelRecords from '@/components/core/forms/excel-records/index.vue'
  import type { DashboardAlertSummary, DashboardWidget } from '@/types/dashboard'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useHeaderBar } from '@/hooks/core/useHeaderBar'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useNotificationStore } from '@/store/modules/notification'
  import { mittBus } from '@/utils/sys'
  import { notificationAction } from '@/utils/notification'
  import { displayTime, formatTime } from '@/utils/time'
  import Widget from './dashboard-widget.vue'
  import SummaryIcon from './summary-icon.vue'
  import { initialSection, pendingTasks } from './workbench'

  const props = defineProps<{ refreshAt: number; alertWidget?: DashboardWidget }>()
  const { shouldShowNotification } = useHeaderBar()
  const inbox = useNotificationStore()
  const visible = useDocumentVisibility()
  const chosen = shallowRef<'tasks' | 'messages' | 'events'>()
  const selected = shallowRef<NotificationItem>()
  const attachment = computed(() => selected.value && notificationAction(selected.value))
  const { run, pending: downloading } = useRowAction<number>()
  const alerts = shallowRef<DashboardAlertSummary>()

  onMounted(() => {
    if (!shouldShowNotification.value) void inbox.refreshSummary()
  })

  const tasks = reactive(
    useAsyncList<ReturnType<typeof pendingTasks> | null>(
      async (signal) => {
        const page = await getExcelTasks({ current: 1, size: 10 }, signal)
        return pendingTasks(page.data)
      },
      null,
      { clearOnError: true }
    )
  )

  watchEffect((cleanup) => {
    if (!tasks.data?.running || tasks.loading || visible.value !== 'visible') return
    const timer = window.setTimeout(tasks.load, 3000)
    cleanup(() => window.clearTimeout(timer))
  })

  const tab = computed(() => chosen.value ?? 'tasks')

  const messages = reactive(
    useAsyncList(
      async (signal) => {
        if (tab.value !== 'messages') return null
        return getNotifications(true, undefined, signal)
      },
      null,
      { clearOnError: true }
    )
  )

  // 只决定初次展示的内容，此后的轮询和已读操作不打断用户。
  const loadingAlerts = computed(() => !!props.alertWidget && (alerts.value?.loading ?? true))
  watch([() => tasks.loading, loadingAlerts, () => inbox.summaryReady], () => {
    if (chosen.value || tasks.loading || loadingAlerts.value) return
    const initial = initialSection({
      urgent: alerts.value?.urgent ?? false,
      followUp: tasks.data?.followUp ?? 0,
      unread: inbox.unreadCount,
      running: !!tasks.data?.running,
      events: alerts.value?.total ?? 0
    })
    if (inbox.summaryReady || alerts.value?.urgent || tasks.data?.followUp) chosen.value = initial
  })
  watch(tab, messages.load)
  watch([() => inbox.latestId, () => inbox.unreadCount, () => inbox.saving], () => {
    if (tab.value === 'messages' && !inbox.saving) void messages.load()
  })

  const tabs = computed(() => {
    const items = [
      { key: 'tasks', title: $t('admin.tasks.pending'), count: tasks.data?.tasks.length },
      {
        key: 'messages',
        title: $t('admin.tasks.messages'),
        count: messages.data?.total ?? (inbox.summaryReady ? inbox.unreadCount : undefined)
      },
      { key: 'events', title: $t('admin.tasks.alerts'), count: alerts.value?.total }
    ] as const
    return items.filter((item) => item.key !== 'events' || props.alertWidget)
  })
  const current = computed(() => (tab.value === 'tasks' ? tasks : messages))
  const isEmpty = computed(() =>
    tab.value === 'tasks' ? !tasks.data?.recent.length : !messages.data?.data.length
  )
  const empty = computed(() =>
    tab.value === 'tasks' ? $t('admin.tasks.none') : $t('admin.tasks.no_messages')
  )

  watch(
    () => props.refreshAt,
    () => {
      void tasks.load()
      void inbox.refreshSummary()
      if (tab.value === 'messages') void messages.load()
    }
  )

  function taskLabel(row: ExcelTask) {
    if (row.status === 4) {
      return {
        text: $t('admin.tasks.failed'),
        type: 'danger',
        detail: row.error || $t('admin.tasks.failure')
      } as const
    }
    if (row.status === 3 && (row.type === 'export' || !row.failed))
      return {
        text: $t('admin.tasks.done'),
        type: 'success',
        detail: $t('admin.tasks.processed', { count: row.total })
      } as const
    if (row.status === 3)
      return {
        text: $t('admin.tasks.fix'),
        type: 'warning',
        detail: $t('admin.tasks.progress', { success: row.succeeded, failed: row.failed })
      } as const
    return {
      text: row.status === 1 ? $t('admin.tasks.waiting') : $t('admin.tasks.running'),
      type: 'primary',
      detail: $t('admin.tasks.processed', { count: row.total })
    } as const
  }
  const preview = computed(() =>
    (tasks.data?.tasks.length ? tasks.data.tasks.slice(0, 3) : tasks.data?.recent)?.map((row) => ({
      row,
      ...taskLabel(row)
    }))
  )

  watch(
    () => messages.data,
    (page) => {
      if (selected.value && !page?.data.some((item) => item.id === selected.value?.id)) {
        selected.value = undefined
      }
    }
  )
</script>

<template>
  <section class="admin-card flex flex-col">
    <div class="summaries flex">
      <button
        v-for="item in tabs"
        :key="item.key"
        type="button"
        :aria-pressed="tab === item.key"
        class="summary"
        @click="chosen = item.key"
      >
        <span class="labels">
          <span class="label">{{ item.title }}</span>
          <span class="flex-c gap-2"
            ><strong>{{ item.count ?? '—' }}</strong>
            <small v-if="item.key === 'events' && alerts?.risk" class="risk text-danger">{{
              alerts.risk
            }}</small></span
          >
        </span>
        <SummaryIcon :kind="item.key" class="illustration" />
      </button>
    </div>
    <ExcelRecords v-if="tab === 'tasks'" v-slot="{ open, download, pending, isPending }">
      <div class="toolbar">
        <div class="flex-c gap-3"
          ><h2>{{ $t('admin.tasks.all') }}</h2>
          <span v-if="tasks.data?.tasks.length">{{
            $t('admin.tasks.follow_up', { count: tasks.data.followUp })
          }}</span>
          <span v-else-if="tasks.data?.recent.length">{{ $t('admin.tasks.recent') }}</span>
        </div>
        <button type="button" class="more" @click="open"
          >{{ $t('admin.tasks.records') }} <SvgIcon icon="ri:arrow-right-s-line"
        /></button>
      </div>
      <ul v-if="preview?.length" class="rows">
        <li v-for="{ row, text, type, detail } in preview" :key="row.id">
          <span class="tile" :class="row.type === 'import' ? 'text-success' : 'text-theme'">
            <SvgIcon
              :icon="row.type === 'import' ? 'ri:file-upload-fill' : 'ri:file-download-fill'"
            />
          </span>
          <div class="min-w-0 flex-1">
            <p class="truncate font-medium"
              >{{
                $t(row.type === 'import' ? 'admin.tasks.import' : 'admin.tasks.export', {
                  name: row.name
                })
              }}
              <ElTag :type="type" size="small" effect="light" :disable-transitions="true">{{
                text
              }}</ElTag></p
            >
            <p class="caption" :title="detail">#{{ row.id }}&ensp;·&ensp;{{ detail }}</p>
          </div>

          <time :title="formatTime(row.created_at)">{{
            displayTime(row.created_at, refreshAt)
          }}</time>
          <div class="action">
            <ElButton
              v-if="row.can_download && !row.file_expired"
              link
              type="primary"
              :disabled="pending"
              :loading="isPending(row.id)"
              @click="download(row)"
              ><SvgIcon icon="ri:download-2-line" class="download" />{{
                row.type === 'import'
                  ? $t('admin.tasks.download_corrections')
                  : $t('admin.tasks.download_results')
              }}</ElButton
            >
            <ElButton
              v-else-if="row.error"
              link
              type="primary"
              @click="ElMessageBox.alert(row.error, $t('admin.tasks.reason'))"
              >{{ $t('admin.tasks.view_reason') }}</ElButton
            >
            <span v-else-if="row.file_expired" class="text-xs text-g-600">{{
              $t('admin.tasks.expired')
            }}</span>
            <ElButton v-else link type="primary" @click="open">{{
              row.status < 3 ? $t('admin.tasks.view_progress') : $t('admin.tasks.view_record')
            }}</ElButton>
          </div>
        </li>
      </ul>
    </ExcelRecords>

    <template v-else-if="tab === 'messages'">
      <div class="toolbar">
        <h2>{{ $t('admin.tasks.messages') }}</h2>
        <button
          type="button"
          class="more"
          v-if="shouldShowNotification"
          @click.stop="mittBus.emit('openNotifications')"
          >{{ $t('admin.tasks.all_messages') }} <SvgIcon icon="ri:arrow-right-s-line"
        /></button>
      </div>
      <ul v-if="messages.data?.data.length" class="rows">
        <li v-for="item in messages.data.data.slice(0, 3)" :key="item.id">
          <span class="tile text-theme"><SvgIcon icon="ri:mail-fill" /></span>
          <button type="button" class="min-w-0 flex-1 text-left" @click="selected = item">
            <p class="truncate font-medium">{{ item.title }}</p>
            <p class="caption">{{ item.content }}</p>
          </button>
          <time :title="formatTime(item.created_at)">{{
            displayTime(item.created_at, refreshAt)
          }}</time>
          <ElButton link type="primary" :disabled="inbox.saving" @click="inbox.read(item)">{{
            $t('admin.tasks.read')
          }}</ElButton>
        </li>
      </ul>
      <ElDialog
        v-if="selected"
        :model-value="true"
        width="min(510px, 94vw)"
        append-to-body
        :title="selected.title"
        @close="selected = undefined"
      >
        <p class="whitespace-pre-wrap [overflow-wrap:anywhere]">{{ selected.content }}</p>
        <p class="mt-3 text-xs text-g-600">{{ formatTime(selected.created_at) }}</p>
        <template #footer>
          <ElButton @click="selected = undefined">{{ $t('admin.common.close') }}</ElButton>
          <ElButton
            v-if="attachment"
            :loading="downloading"
            @click="run(selected.id, { request: attachment.run })"
            >{{ $t(attachment.label) }}</ElButton
          >
          <ElButton type="primary" :loading="inbox.saving" @click="inbox.read(selected)">{{
            $t('admin.tasks.read')
          }}</ElButton>
        </template>
      </ElDialog>
    </template>

    <Widget
      v-if="alertWidget"
      :key="alertWidget.key"
      :widget="alertWidget"
      :active="tab === 'events'"
      :refresh-at="refreshAt"
      @summary="alerts = $event"
    />
    <template v-if="tab !== 'events'">
      <ElSkeleton v-if="!current.data && current.loading" animated :rows="3" class="p-5" />
      <div v-else-if="current.failed" class="flex-cc flex-1 gap-3 py-10 text-sm text-g-600">
        {{ $t('admin.common.loading_error') }}
        <ElButton size="small" @click="current.load()">{{ $t('admin.common.retry') }}</ElButton>
      </div>
      <ElEmpty v-else-if="isEmpty" :image-size="64" :description="empty" class="flex-1" />
    </template>
  </section>
</template>

<style scoped>
  @reference '@styles/core/tailwind.css';

  .summaries {
    overflow: hidden;
    border-bottom: 1px solid var(--admin-line-soft);
    border-radius: inherit;
    border-bottom-right-radius: 0;
    border-bottom-left-radius: 0;
  }

  .summary {
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: space-between;
    min-width: 0;
    padding: 23px 2.6cqi 21px 3.6cqi;
    text-align: left;
    transition: background-color 0.2s;
  }

  .label {
    display: block;
    margin-bottom: 4px;
    font-size: 14px;
    font-weight: 500;
    color: var(--admin-gray-700);
  }

  .summary strong {
    font-size: 32px;
    font-weight: 650;
    line-height: 1.15;
    color: var(--admin-gray-900);
    letter-spacing: -0.8px;
  }

  .risk {
    font-size: 12px;
    white-space: nowrap;
  }

  .illustration {
    width: clamp(52px, 10cqi, 84px);
    transition: transform 0.22s;
  }

  .summary:hover .illustration {
    transform: translateY(-3px) rotate(4deg);
  }

  .summary:hover {
    background: var(--admin-gray-100);
  }

  .summary[aria-pressed='true'] {
    background: color-mix(in srgb, var(--admin-accent-soft) 57%, transparent);
  }

  .summary[aria-pressed='true'] .label {
    font-weight: 600;
    color: var(--admin-accent);
  }

  .summary[aria-pressed='true']::after {
    position: absolute;
    inset: auto 0 0;
    height: 3px;
    content: '';
    background: var(--admin-accent);
  }

  .summary + .summary::before {
    position: absolute;
    left: 0;
    height: 50%;
    content: '';
    border-left: 1px solid var(--admin-line-soft);
  }

  :deep(.toolbar) {
    @apply flex items-center justify-between gap-2 text-[13px] text-g-600;

    padding: 14px var(--gutter) 3px;
  }

  :deep(.toolbar h2) {
    @apply font-semibold text-g-900;

    font-size: 17px;
  }

  :deep(.rows) {
    padding: 0 var(--gutter) 10px;
  }

  :deep(.rows li) {
    @apply flex min-h-18 items-center gap-3.5 text-sm text-g-900;

    border-bottom: 1px solid var(--admin-line-soft);
  }

  :deep(.rows li:last-child) {
    border: 0;
  }

  :deep(.rows .tile) {
    @apply flex size-10 shrink-0 items-center justify-center rounded-xl text-[21px];

    background: color-mix(in srgb, currentcolor 9%, transparent);
  }

  :deep(.rows .el-tag) {
    margin-inline-start: 6px;
    font-weight: 500;
    vertical-align: 1px;
    border: none;
  }

  :deep(.rows .el-button) {
    font-size: 13px;
    font-weight: 500;
    color: var(--admin-accent);
  }

  :deep(.caption) {
    @apply mt-1 truncate text-[13px] text-g-600;
  }

  .action {
    width: 118px;
    text-align: right;
  }

  .download {
    margin-right: 4px;
    font-size: 15px;
  }

  :deep(time) {
    @apply ml-3 text-[13px] text-g-600;
  }

  @container (max-width: 615px) {
    .risk {
      display: none;
    }

    .summary {
      padding: 18px 3cqi;
    }

    :deep(.rows li) {
      gap: 10px;
    }

    :deep(.toolbar div span),
    :deep(time) {
      display: none;
    }

    .action {
      width: auto;
    }

    :deep(.toolbar h2) {
      font-size: 16px;
    }
  }

  @container (max-width: 455px) {
    .summary {
      padding: 16px 3.5cqi;
    }

    .summary strong {
      font-size: 25px;
    }

    .label {
      font-size: 13px;
    }

    .illustration {
      position: absolute;
      right: 1.5cqi;
      bottom: 13px;
      width: 10cqi;
    }

    :deep(.rows .tile),
    .download {
      display: none;
    }

    :deep(.rows li) {
      min-height: 67px;
    }

    :deep(.rows .el-button),
    :deep(.caption) {
      font-size: 12px;
    }
  }

  @container (max-width:330px) {
    :deep(.rows li) {
      gap: 4px;
    }

    :deep(.rows .el-tag) {
      margin-inline-start: 2px;
    }

    .illustration {
      display: none;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .summary:hover .illustration {
      transform: none;
    }
  }
</style>
