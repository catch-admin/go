<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive, ref, useTemplateRef } from 'vue'
  import {
    ElAlert,
    ElButton,
    ElDrawer,
    ElMessage,
    ElRadioButton,
    ElRadioGroup,
    ElTreeSelect
  } from 'element-plus'
  import AdminForm, { type FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { editorFormProps, preventImplicitSubmit } from '@/components/core/forms/admin-form/editor'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import { useAction } from '@/hooks/core/useAction'
  import { textField } from '@/utils/form/fields'
  import { countCodePoints, labelOptions } from '../../fields'
  import { adminRequest } from '@/utils/http'
  import type { Operations } from '../../types/api.generated'
  import { levels } from '../security-audit/types'
  import {
    allActions,
    conditions,
    groups,
    results,
    url,
    type Option,
    type RuleEditor
  } from './types'
  import Preview from './preview.vue'

  const { row, plugins, editable } = defineProps<{
    row: RuleEditor
    plugins: Option[]
    editable: boolean
  }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const { hasAction } = useAction()
  const visible = ref(true)
  const formRef = useTemplateRef<InstanceType<typeof AdminForm>>('formRef')
  const { policy, id, critical_multiplier, ...draft } = row
  // 启停状态由列表单独提交。
  Reflect.deleteProperty(draft, 'enabled')
  const form = reactive(draft)
  const custom = form.type === 'operation'
  const newIP = form.type === 'new_ip'
  const plugin = computed(() => plugins.find((item) => item.value === form.plugin_id))
  const actions = computed<Option[]>(() => [allActions, ...(plugin.value?.children || [])])
  const action = computed({
    get: () => form.action || allActions.value,
    set: (value: string) => {
      form.action = value === allActions.value ? '' : value
    }
  })
  const aggregate = ref(form.threshold > 1)
  function setMode() {
    Object.assign(
      form,
      aggregate.value ? policy.aggregate : { threshold: 1, window_minutes: 0, group_by: '' }
    )
  }
  function restore() {
    if (form.type !== 'operation') Object.assign(form, policy.defaults[form.type])
  }
  const items = computed<FormItem[]>(() => {
    const name = textField(
      'name',
      $t('monitor.rules.name'),
      $t('monitor.rules.nameHint'),
      policy.max_name_length,
      {
        countGraphemes: countCodePoints,
        disabled: custom ? undefined : true
      }
    )
    const hasWindow = !newIP && (!custom || aggregate.value)
    return [
      { ...name, span: 24 },
      {
        key: 'plugin_id',
        label: $t('monitor.rules.module'),
        type: 'select',
        hidden: !custom,
        props: {
          filterable: true,
          options: plugins,
          placeholder: $t('monitor.rules.selectModule'),
          onChange: () => {
            form.action = ''
          }
        }
      },
      { key: 'action', label: $t('monitor.rules.scope'), hidden: !custom },
      {
        key: 'result',
        label: $t('monitor.rules.result'),
        type: 'select',
        hidden: !custom,
        props: { options: labelOptions(results) }
      },
      {
        key: 'level',
        label: $t('monitor.audit.level'),
        type: 'select',
        props: { options: labelOptions(levels) }
      },
      {
        key: 'history_days',
        label: $t('monitor.rules.historyDays'),
        type: 'number',
        hidden: !newIP,
        props: { min: 1, max: policy.max_history_days, precision: 0 }
      },
      { key: 'mode', label: $t('monitor.rules.mode'), hidden: !custom },
      {
        key: 'group_by',
        label: $t('monitor.rules.group'),
        type: 'select',
        hidden: !custom || !aggregate.value,
        props: { options: labelOptions(groups) }
      },
      {
        key: 'window_minutes',
        label: $t('monitor.rules.window'),
        type: 'select',
        hidden: !hasWindow,
        props: {
          options: policy.window_minutes.map((value) => ({
            value,
            label: $t('monitor.time.minutes', { minutes: value })
          }))
        }
      },
      {
        key: 'threshold',
        label: $t('monitor.rules.threshold'),
        type: 'number',
        hidden: !hasWindow,
        props: { min: custom ? 2 : 1, max: policy.max_threshold, precision: 0 }
      }
    ]
  })
  const ready = computed(
    () =>
      !!form.name?.trim() &&
      (!custom || !!form.plugin_id) &&
      (newIP ? form.history_days > 0 : form.threshold > 0)
  )

  const { saving, submit: save } = useFormSubmit(formRef, async () => {
    if (!formRef.value || !editable || !ready.value) return
    if (id) {
      type Update = Operations['monitor.audit-rules.update']
      await adminRequest.put<Update['response']['data']>({
        url: url + '/' + id,
        data: form satisfies Update['body']
      })
    } else {
      type Store = Operations['monitor.audit-rules.store']
      await adminRequest.post<Store['response']['data']>({
        url,
        data: form satisfies Store['body']
      })
    }
    if (!formRef.value) return
    ElMessage.success($t('monitor.rules.saved'))
    visible.value = false
    emit('saved')
  })
</script>

<template>
  <ElDrawer
    v-model="visible"
    :title="
      !id ? $t('monitor.rules.add') : editable ? $t('monitor.rules.edit') : $t('monitor.rules.view')
    "
    size="min(640px, 100vw)"
    append-to-body
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
    @closed="emit('closed')"
  >
    <AdminForm
      ref="formRef"
      v-bind="editorFormProps"
      :model-value="form"
      :items="items"
      :span="12"
      :disabled="!editable || saving"
      @keydown.enter="preventImplicitSubmit"
      @submit="save"
    >
      <template #action>
        <ElTreeSelect
          v-model="action"
          :data="actions"
          filterable
          :disabled="plugin ? undefined : true"
          :placeholder="$t('monitor.rules.selectAction')"
        />
      </template>
      <template #mode>
        <ElRadioGroup v-model="aggregate" @change="setMode">
          <ElRadioButton :value="false">{{ $t('monitor.rules.each') }}</ElRadioButton>
          <ElRadioButton :value="true">{{ $t('monitor.rules.cumulative') }}</ElRadioButton>
        </ElRadioGroup>
      </template>
    </AdminForm>
    <ElAlert
      v-if="ready"
      :title="conditions(form, plugins, critical_multiplier)"
      :closable="false"
      show-icon
    />
    <p v-if="custom" class="mt-3 text-sm">{{ $t('monitor.rules.logsOnly') }}</p>
    <Preview
      v-if="ready && hasAction('monitor.audit-rules.preview')"
      :draft="form"
      :policy="policy"
    />
    <template #footer>
      <ElButton v-if="!custom && editable" :disabled="saving" @click="restore">{{
        $t('monitor.common.defaults')
      }}</ElButton>
      <ElButton :disabled="saving" @click="visible = false">{{
        $t('monitor.common.close')
      }}</ElButton>
      <ElButton v-if="editable" :disabled="!ready" type="primary" :loading="saving" @click="save">{{
        $t('monitor.common.save')
      }}</ElButton>
    </template>
  </ElDrawer>
</template>
