<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import {
    computed,
    defineAsyncComponent,
    onActivated,
    onDeactivated,
    type Component,
    reactive,
    shallowReactive,
    shallowRef,
    useTemplateRef,
    watch
  } from 'vue'
  import { ArrowDown, View } from '@element-plus/icons-vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    ElButton,
    ElEmpty,
    ElForm,
    ElCard,
    ElMessage,
    ElMessageBox,
    ElSkeleton,
    ElTabPane,
    ElTabs
  } from 'element-plus'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import { ComponentLoader } from '@/router/core/ComponentLoader'
  import { useUserStore } from '@/store/modules/user'
  import { setPageTitle } from '@/utils/router'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import {
    getSettings,
    updateSettings,
    type SystemSettings,
    type SettingsResponse
  } from '../../api'

  defineOptions({ name: 'SystemSetting' })

  type Group = keyof SystemSettings
  const loader = new ComponentLoader()
  const logPreview = shallowRef(false)
  const route = useRoute()
  const router = useRouter()
  const user = useUserStore()
  const config = useSystemConfigStore()
  const { hasAction } = useAction()
  const StorageManager = defineAsyncComponent(() => import('./components/storage/index.vue'))
  const canViewSettings = computed(() => hasAction('permission.settings.index'))
  const canUpdateSettings = computed(() => hasAction('permission.settings.update'))
  const canViewStorage = computed(() => hasAction('permission.file-storages.index'))
  function showStorage() {
    document.getElementById('storage')?.scrollIntoView({ block: 'start' })
  }
  const form = useTemplateRef<InstanceType<typeof ElForm>>('form')
  const pluginDirty = reactive(new Set<string>())
  const pluginSaving = shallowRef(false)
  const { data, loading, failed, load } = useAsyncList<{
    saved: SettingsResponse
    draft: SystemSettings
  } | null>(async (signal) => {
    if (!canViewSettings.value) return null
    const saved = await getSettings(signal)
    const { tabs, basic, login, security, operation_log, upload } = saved
    const values = { basic, login, security, operation_log, upload }
    if (!tabs?.length) throw new Error($t('system.settings.missing_tabs'))
    return { saved: shallowReactive(saved), draft: reactive(structuredClone(values)) }
  }, null)

  const views = new Map<string, Component>()
  function viewFor(path: string) {
    if (!ComponentLoader.has(path)) return null
    if (!views.has(path)) views.set(path, defineAsyncComponent(loader.load(path)))
    return views.get(path)
  }
  const tabs = computed(() => {
    const state = data.value
    if (!state) return []
    return state.saved.tabs.map((tab) => ({
      ...tab,
      title: formatMenuTitle(tab.title),
      group: Object.hasOwn(state.draft, tab.name) ? (tab.name as Group) : undefined,
      view: viewFor(tab.component)
    }))
  })
  const current = computed(
    () => tabs.value.find((tab) => tab.name === route.query.tab) ?? tabs.value[0]
  )
  watch(
    () => current.value?.name,
    () => {
      logPreview.value = false
    }
  )
  function changeTab(tab: string | number) {
    router.replace({ query: { ...route.query, tab }, hash: '' })
  }

  const group = computed(() => current.value?.group)
  function changed(key: Group) {
    const state = data.value
    return state && JSON.stringify(state.draft[key]) !== JSON.stringify(state.saved[key])
  }
  const dirty = computed(() => group.value && changed(group.value))

  let refreshing: AbortController | undefined
  onDeactivated(() => refreshing?.abort())
  onActivated(async () => {
    if (loading.value || saving.value || pluginSaving.value) return
    const state = data.value
    if (
      !state ||
      (!pluginDirty.size && !tabs.value.some((tab) => tab.group && changed(tab.group)))
    ) {
      await load()
      return
    }
    // Refresh dynamic options without remounting a plugin that still has a draft.
    const controller = new AbortController()
    refreshing = controller
    try {
      const latest = await getSettings(controller.signal)
      if (controller.signal.aborted) return
      const names = new Set(latest.tabs.map((tab) => tab.name))
      for (const key of pluginDirty) {
        if (!names.has(key)) pluginDirty.delete(key)
      }
      state.saved.tabs = latest.tabs
      state.saved.log_actions = latest.log_actions
    } catch {
      if (!controller.signal.aborted) ElMessage.warning($t('system.settings.refresh_failed'))
    }
  })

  function undo() {
    if (!data.value || !group.value) return
    const { draft, saved } = data.value
    Object.assign(draft, { [group.value]: structuredClone(saved[group.value]) })
    form.value?.clearValidate()
  }

  function confirmRetention(title: string, message: string) {
    return ElMessageBox.confirm(message, title, {
      type: 'warning',
      confirmButtonText: $t('system.settings.confirm_save'),
      cancelButtonText: $t('system.ui.cancel')
    }).catch(() => false)
  }

  const { saving, submit } = useFormSubmit(form, async () => {
    const key = group.value
    if (!data.value || !key || !canUpdateSettings.value) return
    if (!dirty.value) {
      ElMessage.info($t('system.settings.unchanged'))
      return
    }
    const { draft, saved } = data.value
    if (key === 'operation_log') {
      const changes: string[] = []
      for (const field of ['login_retention_days', 'operation_retention_days'] as const) {
        const days = draft.operation_log[field]
        const previous = saved.operation_log[field]
        if (days && (!previous || days < previous)) {
          changes.push(
            field === 'login_retention_days'
              ? $t('system.settings.login_expiry', days)
              : $t('system.settings.operation_expiry', days)
          )
        }
      }
      if (changes.length) {
        const confirmed = await confirmRetention(
          $t('system.settings.shorten_logs'),
          $t('system.settings.log_cleanup', { changes: changes.join($t('system.ui.separator')) })
        )
        if (!confirmed) return
      }
    } else if (key === 'upload') {
      const days = draft.upload.excel_retention_days
      const previous = saved.upload.excel_retention_days
      if (days && (!previous || days < previous)) {
        const confirmed = await confirmRetention(
          $t('system.settings.shorten_excel'),
          $t('system.settings.excel_cleanup', days)
        )
        if (!confirmed) return
      }
    }
    const token = user.accessToken
    const result = await updateSettings(key, draft[key])
    if (user.accessToken !== token) return
    Object.assign(saved, { [key]: result })
    Object.assign(draft, { [key]: structuredClone(result) })
    if (key !== 'operation_log') {
      try {
        await config.refresh()
      } catch {
        if (user.accessToken === token) ElMessage.warning($t('system.settings.sync_failed'))
        return
      }
      if (user.accessToken !== token) return
      if (key === 'basic') setPageTitle(route)
    }
    ElMessage.success($t('system.settings.saved', { title: current.value?.title }))
  })
</script>

<template>
  <ElCard shadow="never">
    <ElEmpty
      v-if="!canViewSettings && !canViewStorage"
      :description="$t('system.settings.view_required')"
    />
    <template v-else-if="!canViewSettings">
      <ElTabs model-value="upload">
        <ElTabPane :label="$t('system.navigation.upload')" name="upload">
          <StorageManager class="max-w-3xl" />
        </ElTabPane>
      </ElTabs>
    </template>
    <ElSkeleton v-else-if="loading" :rows="5" animated />
    <ElEmpty v-else-if="failed" :description="$t('system.settings.load_failed')">
      <ElButton @click="load">{{ $t('system.ui.reload') }}</ElButton>
    </ElEmpty>
    <template v-else-if="data">
      <ElTabs :model-value="current?.name" @tab-change="changeTab">
        <ElTabPane
          v-for="tab in tabs"
          :key="tab.name"
          :name="tab.name"
          lazy
          :disabled="saving || pluginSaving"
        >
          <template #label>
            {{ tab.title }}
            <span
              v-if="tab.group ? changed(tab.group) : pluginDirty.has(tab.name)"
              class="ml-1 size-1.5 rounded-full bg-theme"
              :aria-label="$t('system.settings.unsaved')"
            ></span>
          </template>
          <component
            v-if="tab.view && !tab.group"
            :is="tab.view"
            @dirty="
              (dirty: boolean) => (dirty ? pluginDirty.add(tab.name) : pluginDirty.delete(tab.name))
            "
            @saving="(pending: boolean) => (pluginSaving = pending)"
          />
        </ElTabPane>
      </ElTabs>
      <ElEmpty v-if="!current?.view" :description="$t('system.settings.missing_view')" />
      <div v-else class="settings-body">
        <div :class="{ 'upload-layout': group === 'upload' && canViewStorage }">
          <ElForm
            v-if="group"
            :key="group"
            ref="form"
            :model="data.draft[group]"
            :disabled="saving || !canUpdateSettings"
            :validate-on-rule-change="false"
            label-position="top"
            class="settings-form max-w-3xl py-2"
            @submit.prevent="submit()"
          >
            <header v-if="group === 'upload'" class="upload-heading">
              <h2 class="text-base font-semibold">{{ $t('system.settings.upload_rules') }}</h2>
              <ElButton
                v-if="canViewStorage"
                :disabled="saving"
                link
                type="primary"
                :icon="ArrowDown"
                @click="showStorage"
              >
                {{ $t('system.storage.manage') }}
              </ElButton>
            </header>
            <component
              v-if="group === 'operation_log'"
              :is="current.view"
              v-model="data.draft"
              v-model:preview="logPreview"
              :saved="data.saved"
            />
            <component v-else :is="current.view" v-model="data.draft" />
            <div class="flex flex-wrap items-center gap-y-2 pt-2">
              <ElButton
                v-if="canUpdateSettings"
                type="primary"
                native-type="submit"
                v-ripple
                :loading="saving"
              >
                {{
                  group === 'upload'
                    ? $t('system.settings.save_upload')
                    : $t('system.navigation.save_settings')
                }}
              </ElButton>
              <ElButton
                v-if="group === 'operation_log'"
                :icon="View"
                :disabled="saving"
                @click="logPreview = true"
                >{{ $t('system.ui.preview') }}</ElButton
              >
              <ElButton v-if="canUpdateSettings && dirty" @click="undo">{{
                $t('system.settings.undo')
              }}</ElButton>
            </div>
          </ElForm>
          <KeepAlive>
            <StorageManager v-if="group === 'upload' && canViewStorage" />
          </KeepAlive>
        </div>
      </div>
    </template>
  </ElCard>
</template>

<style scoped>
  .settings-body {
    container-type: inline-size;
  }
  .upload-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 28px;
  }
  .upload-heading {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 36px;
    margin-bottom: 12px;
  }
  .upload-layout .settings-form {
    max-width: none;
  }
  .upload-layout .settings-form :deep(.el-form-item) {
    margin-bottom: 18px;
  }
  .upload-layout .storages {
    border-top: 1px solid var(--el-border-color-lighter);
    padding-top: 24px;
  }
  @container (min-width: 920px) {
    .upload-heading .el-button {
      display: none;
    }
    .upload-layout {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      gap: clamp(24px, 3cqw, 48px);
    }
    .upload-layout .storages {
      border-top: 0;
      border-left: 1px solid var(--el-border-color-lighter);
      padding: 8px 0 0 clamp(24px, 3cqw, 48px);
    }
  }
  @container (min-width: 1680px) {
    .upload-layout {
      grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
    }
  }
  .settings-form :deep(.grid .el-input-number) {
    width: 100%;
  }
  .settings-form :deep(.el-switch + span) {
    flex: 1;
    line-height: 1.6;
  }
  .settings-form :deep(.el-form-item) {
    margin-bottom: 24px;
  }
  .settings-form :deep(.el-form-item__label) {
    margin-bottom: 4px;
  }
  .settings-form :deep(.hint) {
    margin-top: 6px;
    color: var(--admin-gray-600);
    font-size: 13px;
    line-height: 1.6;
  }
</style>
