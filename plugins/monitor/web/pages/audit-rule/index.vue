<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, ref, useTemplateRef } from 'vue'
  import { ElAlert, ElButton, ElMessage, ElSwitch, ElTabs, ElTabPane, ElTag } from 'element-plus'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import TableActionButton from '@/components/core/forms/table-action-button/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useTable } from '@/hooks/core/useTable'
  import { searchInput, searchSelect } from '@/utils/form/fields'
  import { adminRequest } from '@/utils/http'
  import { useMonitorSnapshot } from '../../useMonitorSnapshot'
  import { useMonitorIdentity } from '../../useMonitorIdentity'
  import { defaultPageSize, pageLoader } from '../../api'
  import AuditLevelTag from '../../components/AuditLevelTag.vue'
  import MonitorPage from '../../components/MonitorPage.vue'
  import type { Operations } from '../../types/api.generated'
  import {
    conditions,
    operationScope,
    url,
    type Option,
    type RuleOptions,
    type RuleFilters,
    type Rule,
    type RuleEditor
  } from './types'
  import RuleForm from './form.vue'

  defineOptions({ name: 'MonitorAuditRules' })
  const { hasAction } = useAction()
  const can = (action: string) => hasAction('monitor.audit-rules.' + action)
  const canList = computed(() => can('index'))
  const filters = ref<RuleFilters>({ source: '' })
  const searchBar = useTemplateRef<InstanceType<typeof AdminSearchBar>>('searchBar')
  const searchItems = computed(() => {
    const nameField = searchInput('name', $t('monitor.rules.name'), $t('monitor.rules.search'))
    const enabledField = searchSelect(
      'enabled',
      $t('monitor.rules.enabledState'),
      $t('monitor.common.allStates'),
      [
        { label: $t('monitor.common.enabled'), value: '1' },
        { label: $t('monitor.common.disabled'), value: '0' }
      ]
    )
    nameField.props = { ...nameField.props, modelModifiers: { trim: true }, onClear: search }
    enabledField.props = { ...enabledField.props, onChange: search }
    return [nameField, enabledField]
  })
  const {
    data: options,
    failed: optionsFailed,
    load: loadOptions,
    reset: resetOptions
  } = useMonitorSnapshot<RuleOptions>(url + '/options', {
    enabled: () => can('options'),
    clearOnError: true
  })
  function translateOption(option: Option): Option {
    return {
      ...option,
      label: formatMenuTitle(option.label),
      children: option.children?.map(translateOption)
    }
  }
  const plugins = computed(() => options.value?.plugins.map(translateOption) ?? [])

  function unavailable(row: Rule) {
    return row.type === 'operation' && !!options.value && !operationScope(row, plugins.value)
  }

  const { data: editing, isEdit, openCreate, openEdit, close } = useFormDialog<RuleEditor>()
  const { run, pending, isPending } = useRowAction<string>()
  const table = useTable({
    core: {
      immediate: canList.value,
      apiFn: pageLoader<Rule, RuleFilters>(url, close),
      apiParams: { size: defaultPageSize, ...filters.value },
      columnsFactory: () => [
        {
          prop: 'name',
          label: $t('monitor.rules.name'),
          minWidth: 180,
          useSlot: true,
          disabled: true
        },
        {
          prop: 'type',
          label: $t('monitor.rules.conditions'),
          minWidth: 285,
          formatter: (row) => conditions(row, plugins.value, row.critical_multiplier)
        },
        { prop: 'level', label: $t('monitor.audit.level'), width: 118, useSlot: true },
        { prop: 'enabled', label: $t('monitor.common.enable'), width: 90, useSlot: true },
        {
          prop: 'operation',
          label: $t('monitor.common.actions'),
          fixed: 'right',
          width: 112,
          useSlot: true
        }
      ]
    }
  })
  const { tableProps, columnChecks } = table
  const identity = useMonitorIdentity(close, table.cancelRequest, table.clearData, () => {
    if (canList.value) void table.refreshCreate()
    void resetOptions()
  })

  function search() {
    return table.search(searchBar.value?.getOutput() ?? filters.value)
  }

  function saved() {
    if (!canList.value) return
    if (isEdit.value) return table.refreshData()
    filters.value = { source: 'custom' }
    return table.search(filters.value)
  }

  function editable(row: Rule | null) {
    if (!row) return can('store') && can('options')
    return can('update') && (row.type !== 'operation' || can('options'))
  }

  function open(row: Rule) {
    if (!row.id) return
    return openEdit((signal) => adminRequest.get<RuleEditor>({ url: url + '/' + row.id, signal }))
  }

  function change(row: Rule, remove = false) {
    const id = row.id
    if (!id) return
    const startedFor = identity()
    const isCurrent = () => identity() === startedFor
    return run(id, {
      name: remove ? 'delete' : 'toggle',
      confirm: remove
        ? {
            title: $t('monitor.rules.delete'),
            action: $t('monitor.navigation.delete'),
            message: $t('monitor.rules.deletePrompt', { name: row.name })
          }
        : undefined,
      request: async () => {
        if (!isCurrent()) return
        const path = url + '/' + id
        if (remove) {
          await adminRequest.del<Operations['monitor.audit-rules.destroy']['response']['data']>({
            url: path
          })
        } else {
          type Enable = Operations['monitor.audit-rules.enable']
          await adminRequest.put<Enable['response']['data']>({
            url: path + '/enabled',
            data: { enabled: !row.enabled } satisfies Enable['body']
          })
        }
      },
      onSuccess: () => {
        if (!isCurrent()) return
        ElMessage.success(
          remove
            ? $t('monitor.rules.deleted')
            : row.enabled
              ? $t('monitor.rules.disabled')
              : $t('monitor.rules.enabled')
        )
        return table.refreshData()
      }
    })
  }

  function refresh() {
    if (canList.value) void table.refreshData()
    void loadOptions()
  }
</script>

<template>
  <MonitorPage
    :title="$t('monitor.navigation.rules')"
    :subtitle="$t('monitor.rules.info')"
    :loading="tableProps.loading"
    @refresh="refresh"
  >
    <template #actions>
      <ElButton
        v-if="editable(null)"
        type="primary"
        :disabled="!options"
        @click="options && openCreate(options.template)"
      >
        {{ $t('monitor.rules.add') }}
      </ElButton>
      <ElButton @click="$router.push('/monitor/security-audit')">{{
        $t('monitor.rules.back')
      }}</ElButton>
    </template>
    <ElTabs v-if="canList" v-model="filters.source" @tab-change="search">
      <ElTabPane :label="$t('monitor.rules.all')" name="" />
      <ElTabPane :label="$t('monitor.rules.builtIn')" name="builtin" />
      <ElTabPane :label="$t('monitor.rules.custom')" name="custom" />
    </ElTabs>
    <AdminSearchBar
      v-if="canList"
      ref="searchBar"
      v-model="filters"
      :items="searchItems"
      :show-reset="false"
      search-on-enter
      @submit.prevent
      @search="table.search"
    />
    <ElAlert
      v-if="optionsFailed"
      :title="$t('monitor.rules.optionsError')"
      type="warning"
      :closable="false"
    />
    <ElAlert
      v-if="options?.operation_log_enabled === false"
      :title="$t('monitor.rules.loggingDisabled')"
      type="warning"
      show-icon
      :closable="false"
    />
    <AdminTablePanel
      v-if="canList"
      v-bind="tableProps"
      v-model:column-checks="columnChecks"
      height="auto"
      empty-height="auto"
      :error-text="$t('monitor.rules.loadError')"
      :empty-text="$t('monitor.rules.empty')"
      @refresh="refresh"
    >
      <template #name="{ row }">
        <ElTag v-if="row.type !== 'operation'" class="mr-2" size="small" type="info">{{
          $t('monitor.rules.builtInTag')
        }}</ElTag
        >{{ row.name }}
        <ElTag v-if="unavailable(row)" size="small" type="warning">{{
          $t('monitor.rules.sourceMissing')
        }}</ElTag>
      </template>
      <template #level="{ row }">
        <AuditLevelTag :level="row.level" />
      </template>
      <template #enabled="{ row }">
        <ElSwitch
          :model-value="row.enabled"
          :aria-label="row.name"
          :disabled="!can('enable') || pending || (!row.enabled && unavailable(row))"
          :loading="isPending(row.id, 'toggle')"
          @change="change(row)"
        />
      </template>
      <template #operation="{ row }">
        <div class="inline-flex items-center gap-2">
          <TableActionButton
            v-if="can('show')"
            :type="editable(row) ? 'edit' : 'view'"
            :title="editable(row) ? $t('monitor.navigation.edit') : $t('monitor.common.view')"
            compact
            :disabled="pending"
            @click="open(row)"
          />
          <TableActionButton
            v-if="row.type === 'operation' && can('destroy')"
            type="delete"
            :title="$t('monitor.navigation.delete')"
            compact
            :disabled="pending"
            :loading="isPending(row.id, 'delete')"
            @click="change(row, true)"
          />
        </div>
      </template>
    </AdminTablePanel>
    <RuleForm
      v-if="editing"
      :key="editing.id"
      :row="editing"
      :editable="editable(isEdit ? editing : null)"
      :plugins="plugins"
      @closed="close"
      @saved="saved"
    />
  </MonitorPage>
</template>
