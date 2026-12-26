<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onActivated, onDeactivated, shallowRef, useTemplateRef, watch } from 'vue'
  import {
    ElButton,
    ElEmpty,
    ElIcon,
    ElMessage,
    ElMessageBox,
    ElOption,
    ElSelect,
    ElSkeleton,
    ElTag
  } from 'element-plus'
  import { CircleCheckFilled, CircleCloseFilled, Plus } from '@element-plus/icons-vue'
  import { useRoute } from 'vue-router'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import {
    getStorageSettings,
    providerLabel,
    regionLabel,
    setDefault,
    type StorageRow,
    type Action
  } from './storage'
  import ProviderIcon from './provider-icon.vue'
  import StorageForm from './form.vue'

  defineOptions({ name: 'StorageManager' })
  const route = useRoute()
  const section = useTemplateRef<HTMLElement>('section')
  function revealStorage() {
    if (route.hash !== '#storage') return
    requestAnimationFrame(() => {
      const el = section.value
      if (el && el.getBoundingClientRect().top > window.innerHeight / 2) {
        el.scrollIntoView({ block: 'start' })
      }
    })
  }
  onActivated(revealStorage)
  watch(() => route.hash, revealStorage, { flush: 'post' })
  const { hasAction } = useAction()
  const canCheck = computed(() => hasAction('permission.file-storage-checks.store'))
  const canDirect = computed(() => hasAction('permission.file-storage-checks.complete'))
  const canSwitch = computed(() => hasAction('permission.file-storages.default'))
  const canStatus = computed(() => hasAction('permission.file-storages.status'))
  const {
    data: settings,
    loading,
    failed,
    load
  } = useAsyncList(getStorageSettings, { rows: [], providers: [] })
  const rows = computed(() => settings.value.rows)
  const providers = computed(() => settings.value.providers)
  const current = computed(() => rows.value.find((row) => row.default))
  const defaultId = computed(() => current.value?.id ?? 0)
  const switching = shallowRef(false)
  onActivated(() => {
    if (!loading.value) load()
  })
  const filter = shallowRef<'all' | 'enabled' | 'disabled'>('all')
  const filters = computed(() => [
    { key: 'all', title: $t('system.storage.all'), rows: rows.value },
    {
      key: 'enabled',
      title: $t('system.ui.enabled'),
      rows: rows.value.filter((row) => row.enabled)
    },
    {
      key: 'disabled',
      title: $t('system.ui.disabled'),
      rows: rows.value.filter((row) => !row.enabled)
    }
  ])
  const visible = computed(() => filters.value.find((tab) => tab.key === filter.value)!.rows)
  const panel = shallowRef<{ action: Action; row?: StorageRow }>()
  onDeactivated(() => {
    panel.value = undefined
  })

  function canTest(row: StorageRow) {
    return canCheck.value && (!row.direct || canDirect.value)
  }

  function defaultButtonState(row: StorageRow) {
    if (!canSwitch.value || !row.enabled || row.id === defaultId.value) return 'hidden'
    return !row.passed || switching.value || loading.value ? 'disabled' : 'enabled'
  }

  async function makeDefault(row: StorageRow) {
    const from = current.value
    if (!from || defaultButtonState(row) !== 'enabled') return
    let message = $t('system.storage.switch_hint', {
      from: from.name,
      source: providerLabel(from.provider, providers.value),
      to: row.name,
      target: providerLabel(row.provider, providers.value)
    })
    if (row.provider === 'local' && row.is_public) message += $t('system.storage.public_warning')
    const ok = await ElMessageBox.confirm(message, $t('system.storage.confirm_switch'), {
      customClass: 'storage-switch-confirm',
      confirmButtonText: $t('system.storage.switch'),
      cancelButtonText: $t('system.ui.cancel'),
      type: 'warning'
    }).catch(() => false)
    if (!ok) return
    switching.value = true
    try {
      await setDefault(row, from)
      ElMessage.success($t('system.storage.switched', { name: row.name }))
    } catch {
      // The request client reports the server message.
    } finally {
      switching.value = false
      await load()
    }
  }

  function update(action: Action) {
    if (action === 'create') filter.value = 'all'
    if (action !== 'check') {
      ElMessage.success(
        action === 'disable'
          ? $t('system.ui.disabled')
          : action === 'enable'
            ? $t('system.storage.reenabled')
            : $t('system.storage.saved')
      )
    }
    load()
  }
</script>

<template>
  <section ref="section" id="storage" class="storages" :aria-label="$t('system.storage.manage')">
    <ElEmpty
      v-if="!hasAction('permission.file-storages.index')"
      :description="$t('system.storage.forbidden')"
    />
    <ElEmpty v-else-if="failed" :description="$t('system.storage.load_failed')">
      <ElButton @click="load">{{ $t('system.ui.reload') }}</ElButton>
    </ElEmpty>
    <ElSkeleton v-else-if="loading && !rows.length" :rows="4" animated />
    <template v-else>
      <header class="intro">
        <h2>{{ $t('system.storage.manage') }}</h2>
        <ElSelect v-model="filter" :aria-label="$t('system.storage.status')" class="filter">
          <ElOption
            v-for="option in filters"
            :key="option.key"
            :value="option.key"
            :label="option.title + ' (' + option.rows.length + ')'"
          />
        </ElSelect>
        <ElButton
          v-if="providers.length && hasAction('permission.file-storages.store') && canCheck"
          type="primary"
          plain
          :icon="Plus"
          @click="panel = { action: 'create' }"
          >{{ $t('system.navigation.add_storage') }}</ElButton
        >
      </header>
      <p v-if="current" class="summary"
        >{{ $t('system.storage.summary_start') }}<strong>{{ current.name }}</strong
        >{{ $t('system.storage.summary_end') }}</p
      >
      <ul class="storage-list" :aria-label="$t('system.storage.list')">
        <li v-for="row in visible" :key="row.id">
          <span class="mark"><ProviderIcon :provider="row.provider" /></span>
          <div class="details">
            <div class="name">
              <strong>{{ row.name }}</strong>
              <ElTag :type="row.is_public ? 'warning' : 'info'" size="small">
                {{ row.is_public ? $t('system.storage.public') : $t('system.storage.private') }}
              </ElTag>
              <ElTag v-if="row.id === defaultId" size="small">{{
                $t('system.storage.default')
              }}</ElTag>
              <ElTag v-else-if="!row.enabled" type="info" size="small">{{
                $t('system.ui.disabled')
              }}</ElTag>
              <span
                v-if="row.enabled && row.checked_at"
                class="status"
                :class="{ failed: !row.passed }"
              >
                <ElIcon><CircleCheckFilled v-if="row.passed" /><CircleCloseFilled v-else /></ElIcon>
                {{ row.passed ? $t('system.storage.pass') : $t('system.storage.fail') }}
                {{ new Date(row.checked_at).toLocaleString($i18n.locale, { hour12: false }) }}
              </span>
            </div>
            <p class="meta"
              >{{ providerLabel(row.provider, providers) }} · {{ regionLabel(row, providers) }} ·
              {{
                !row.enabled
                  ? $t('system.storage.history')
                  : row.direct
                    ? $t('system.storage.server_direct')
                    : $t('system.storage.server')
              }}</p
            >
            <p class="bucket">{{ row.bucket || row.code }}</p>
            <div class="actions">
              <ElButton
                v-if="defaultButtonState(row) !== 'hidden'"
                link
                type="primary"
                :disabled="defaultButtonState(row) === 'disabled'"
                @click="makeDefault(row)"
                >{{ $t('system.navigation.set_default') }}</ElButton
              >
              <ElButton
                v-if="hasAction('permission.file-storages.update')"
                link
                type="primary"
                @click="panel = { action: 'edit', row }"
                >{{ $t('system.ui.edit') }}</ElButton
              >
              <ElButton
                v-if="row.enabled && canTest(row)"
                link
                type="primary"
                @click="panel = { action: 'check', row }"
                >{{ $t('system.storage.check') }}</ElButton
              >
              <ElButton
                v-if="!row.enabled && canStatus && canTest(row)"
                link
                type="primary"
                @click="panel = { action: 'enable', row }"
                >{{ $t('system.storage.reenable') }}</ElButton
              >
              <ElButton
                v-if="
                  row.enabled &&
                  row.id !== defaultId &&
                  canStatus &&
                  !hasAction('permission.file-storages.update')
                "
                link
                type="danger"
                @click="panel = { action: 'disable', row }"
                >{{ $t('system.navigation.disable') }}</ElButton
              >
            </div>
          </div>
        </li>
      </ul>
      <ElEmpty v-if="!visible.length" :description="$t('system.storage.empty')" />
      <StorageForm
        v-if="panel"
        v-bind="panel"
        :rows="rows"
        :providers="providers"
        :default-id="defaultId"
        :can-direct="canDirect"
        :can-check="canCheck"
        :can-status="canStatus"
        @update="update"
        @refresh="load"
        @closed="panel = undefined"
      />
    </template>
  </section>
</template>

<style scoped>
  :global(.el-message-box.storage-switch-confirm) {
    max-width: min(500px, 92vw);
  }
  :global(.storage-switch-confirm .el-message-box__container) {
    align-items: flex-start;
  }
  :global(.storage-switch-confirm .el-message-box__message p) {
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  .storages {
    scroll-margin-top: 106px;
    font-size: 14px;
    container-type: inline-size;
  }
  .intro,
  .name,
  .actions,
  .status {
    display: flex;
    align-items: center;
  }
  .intro {
    gap: 12px;
    flex-wrap: wrap;
  }
  h2 {
    margin-right: auto;
    font-size: 16px;
    font-weight: 600;
  }
  .filter {
    width: 136px;
  }
  .summary {
    margin: 12px 0 18px;
    color: var(--el-text-color-regular);
  }
  strong {
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
  .storage-list li {
    display: flex;
    gap: 14px;
    padding: 12px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
  .storage-list li:first-child {
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .details {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .mark {
    display: grid;
    place-items: center;
    flex: none;
    border-radius: 8px;
    width: 40px;
    height: 40px;
    font-size: 23px;
    background: var(--el-fill-color-light);
  }
  .mark:has(.oss) {
    background: rgba(237, 121, 36, 0.09);
  }
  .mark:has(.cos) {
    background: rgba(57, 131, 232, 0.09);
  }
  .mark:has(.kodo) {
    background: rgba(25, 163, 153, 0.09);
  }
  .name {
    gap: 8px;
    flex-wrap: wrap;
  }
  .meta,
  .bucket,
  .status {
    font-size: 13px;
    color: var(--el-text-color-regular);
  }
  .meta {
    margin: 5px 0;
  }
  .bucket {
    color: var(--el-text-color-secondary);
  }
  .status {
    margin-left: auto;
    gap: 5px;
    font-variant-numeric: tabular-nums;
  }
  .status .el-icon {
    color: var(--el-color-success);
  }
  .status.failed .el-icon {
    color: var(--el-color-danger);
  }
  .actions {
    flex-wrap: wrap;
    gap: 0 16px;
  }
  .actions .el-button {
    margin: 8px 0 0;
    height: auto;
    padding: 0;
    font-size: 13px;
  }
  @container (min-width: 640px) {
    .details {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
    }
    .name {
      grid-column: 1 / -1;
    }
    .actions {
      grid-column: 2;
      grid-row: 2 / 4;
      margin-left: 16px;
    }
    .storage-list li {
      padding-block: 22px;
    }
  }
  @container (max-width: 400px) {
    .intro {
      gap: 10px;
    }
    .filter {
      order: 1;
      width: 100%;
    }
    .mark {
      width: 32px;
      height: 32px;
    }
    .storage-list li {
      gap: 10px;
    }
    .status {
      margin-left: 0;
    }
  }
</style>
