<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import {
    ElButton,
    ElDescriptions,
    ElDescriptionsItem,
    ElDialog,
    ElSkeleton,
    ElEmpty
  } from 'element-plus'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { getMyLoginLogs } from '../../../api'
  import { getOperationLogs } from '@plugins/system/web/api'
  import LoginRecords from '../../user-center/login-records.vue'
  import { displayTime, formatTime } from '@/utils/time'
  import { maskAddress, operationTitle } from './workbench'

  const props = defineProps<{ refreshAt: number }>()
  const { hasAction } = useAction()
  const router = useRouter()
  const canOperate = computed(() => hasAction('permission.operation-logs.index'))
  const login = shallowRef(!canOperate.value)
  const showLogins = shallowRef(false)

  async function recent(signal: AbortSignal) {
    const page = { current: 1, size: 4 }
    if (login.value || !canOperate.value) {
      const response = await getMyLoginLogs(page, signal)
      return response.data.map((row) => ({
        id: row.id,
        get title() {
          return (
            [row.browser, row.platform].filter(Boolean).join(' · ') ||
            $t('admin.profile.unknown_device')
          )
        },
        context: maskAddress(row.ip),
        extra: row.location && row.location !== row.ip ? row.location : '—',
        slow: false,
        success: row.status === 1,
        at: row.login_at,
        details: {
          'admin.activity.location': row.location && row.location !== row.ip ? row.location : '—',
          'admin.tasks.reason': row.message || '—'
        }
      }))
    }
    const response = await getOperationLogs({ ...page, scope: 'self' }, signal)
    return response.data.map((row) => ({
      id: row.id,
      get title() {
        return operationTitle(row.action)
      },
      get context() {
        return row.plugin_id === 'admin'
          ? $t('admin.activity.admin')
          : row.plugin_id === 'monitor'
            ? $t('admin.activity.monitor')
            : row.plugin_id
      },
      slow: row.slow,
      extra: row.duration + ' ms',
      success:
        row.http_code >= 200 && row.http_code < 400 && (row.code === null || row.code === 200),
      at: row.created_at,
      details: {
        'admin.activity.route': row.action,
        'admin.activity.method': row.method,
        'admin.activity.http_status': row.http_code,
        'admin.activity.code': row.code ?? '—',
        'admin.activity.duration': row.duration + ' ms'
      }
    }))
  }
  type Activity = Awaited<ReturnType<typeof recent>>[number]
  const selected = shallowRef<Activity>()
  const { data, loading, failed, load } = useAsyncList(recent, [], { clearOnError: true })
  watch([login, () => props.refreshAt], () => {
    selected.value = undefined
    data.value = []
    void load()
  })
  function more() {
    if (login.value) showLogins.value = true
    else if (canOperate.value && router.hasRoute('OperationLog'))
      void router.push({ name: 'OperationLog' })
  }
</script>

<template>
  <section class="admin-card">
    <div class="section-head">
      <div class="flex-c gap-4">
        <h2 :class="{ optional: canOperate }">{{
          canOperate ? $t('admin.activity.mine') : $t('admin.activity.logins')
        }}</h2>
        <div v-if="canOperate" class="segments">
          <button type="button" :aria-pressed="!login" @click="login = false">{{
            $t('admin.activity.actions')
          }}</button>
          <button type="button" :aria-pressed="login" @click="login = true">{{
            $t('admin.account.last_login')
          }}</button>
        </div>
      </div>
      <button
        v-if="login || router.hasRoute('OperationLog')"
        class="more"
        type="button"
        @click="more"
        >{{ $t('admin.tasks.records') }} <SvgIcon icon="ri:arrow-right-s-line"
      /></button>
    </div>
    <ElSkeleton v-if="loading" class="px-6 py-4" :rows="4" animated />
    <div v-else-if="failed" class="flex-cc gap-3 py-12 text-sm text-g-600">
      {{ $t('admin.activity.failed') }}
      <ElButton size="small" @click="load">{{ $t('admin.common.retry') }}</ElButton>
    </div>
    <ElEmpty
      v-else-if="!data.length"
      :image-size="60"
      :description="login ? $t('admin.profile.logins_empty') : $t('admin.activity.empty')"
    />
    <ol v-else class="timeline">
      <li v-for="row in data" :key="row.id">
        <button type="button" :class="{ error: !row.success }" @click="selected = row">
          <time :datetime="row.at" :title="formatTime(row.at)">{{
            displayTime(row.at, refreshAt)
          }}</time>
          <span class="point"></span>
          <span class="truncate font-medium text-g-900" :title="row.title">{{ row.title }}</span>
          <span class="context truncate">{{ row.context }}</span>
          <span class="extra truncate" :class="{ 'text-warning': row.slow }">{{ row.extra }}</span>
          <span class="result"
            ><SvgIcon :icon="row.success ? 'ri:checkbox-circle-line' : 'ri:close-circle-line'" />{{
              row.success ? $t('admin.common.success') : $t('admin.common.failed')
            }}</span
          >
          <SvgIcon icon="ri:arrow-right-s-line" class="text-g-500" />
        </button>
      </li>
    </ol>
    <ElDialog
      v-if="selected"
      :model-value="true"
      append-to-body
      width="min(490px, 94vw)"
      :title="login ? $t('admin.activity.login_details') : $t('admin.activity.action_details')"
      @close="selected = undefined"
    >
      <ElDescriptions :column="1" border>
        <ElDescriptionsItem
          :label="login ? $t('admin.activity.device') : $t('admin.activity.action')"
          >{{ selected.title }}</ElDescriptionsItem
        >
        <ElDescriptionsItem
          :label="login ? $t('admin.activity.address') : $t('admin.common.plugin')"
          >{{ selected.context }}</ElDescriptionsItem
        >
        <ElDescriptionsItem :label="$t('admin.common.result')">{{
          selected.success ? $t('admin.common.success') : $t('admin.common.failed')
        }}</ElDescriptionsItem>
        <ElDescriptionsItem :label="$t('admin.common.time')">{{
          formatTime(selected.at)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem
          v-for="(value, label) in selected.details"
          :key="label"
          :label="$t(String(label))"
          >{{ value }}</ElDescriptionsItem
        >
      </ElDescriptions>
    </ElDialog>
    <ElDialog
      v-model="showLogins"
      :title="$t('admin.activity.login_history')"
      append-to-body
      destroy-on-close
      width="min(680px, 94vw)"
    >
      <LoginRecords />
    </ElDialog>
  </section>
</template>

<style scoped>
  .segments {
    display: inline-flex;
    padding: 3px;
    background: var(--admin-gray-200);
    border-radius: 9px;
  }

  .segments button {
    padding: 5px 12px;
    font-size: 13px;
    line-height: 18px;
    color: var(--admin-gray-600);
    transition: color 0.18s;
  }

  .segments [aria-pressed='true'] {
    font-weight: 600;
    color: var(--admin-accent);
    background: var(--default-box-color);
    border-radius: 7px;
    box-shadow: 0 1px 4px rgb(12 23 43 / 8%);
  }

  .timeline {
    padding: 0 var(--gutter) 13px;
  }

  .timeline button {
    display: flex;
    gap: 14px;
    align-items: center;
    width: 100%;
    min-height: 51px;
    font-size: 13px;
    color: var(--admin-gray-600);
    text-align: left;
  }

  .timeline button:hover .font-medium {
    color: var(--admin-accent);
  }

  time {
    width: 76px;
    white-space: nowrap;
  }

  .point {
    position: relative;
    display: grid;
    flex: none;
    place-items: center;
    align-self: stretch;
    width: 12px;
  }

  li:not(:last-child) .point::before {
    position: absolute;
    top: 50%;
    bottom: -50%;
    width: 1px;
    content: '';
    background: var(--default-border);
  }

  .point::after {
    position: relative;
    width: 10px;
    height: 10px;
    content: '';
    background: var(--default-box-color);
    border: 2px solid var(--admin-gray-400);
    border-radius: 50%;
    box-shadow: 0 0 0 4px var(--default-box-color);
  }

  li:first-child .point::after {
    border-color: var(--admin-accent);
    box-shadow: 0 0 0 4px var(--admin-accent-soft);
  }

  .timeline .font-medium {
    flex: 1;
    font-size: 14px;
  }

  .context {
    width: 19%;
  }

  .extra {
    width: 14%;
  }

  .result {
    display: flex;
    gap: 5px;
    align-items: center;
    color: var(--admin-success);
  }

  .error .result {
    color: var(--admin-danger);
  }

  .error .point::after {
    border-color: var(--admin-danger);
  }

  @container (max-width:560px) {
    .extra {
      display: none;
    }

    .timeline button {
      gap: 10px;
    }
  }

  @container (max-width:460px) {
    .context,
    .optional {
      display: none;
    }

    .segments button {
      padding-inline: 9px;
    }

    .timeline button {
      gap: 8px;
      min-height: 49px;
      font-size: 12px;
    }

    .timeline .font-medium {
      font-size: 13px;
    }

    time {
      width: auto;
    }
  }
</style>
