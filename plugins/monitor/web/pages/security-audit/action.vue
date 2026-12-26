<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onScopeDispose, reactive } from 'vue'
  import { ElButton, type FormRules } from 'element-plus'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { textField } from '@/utils/form/fields'
  import { adminRequest } from '@/utils/http'
  import { isHttpError } from '@/utils/http/error'
  import { countCodePoints } from '../../fields'
  import type { Operations } from '../../types/api.generated'
  import { actions, eventUrl, type Detail } from './types'

  type Handle = Operations['monitor.audit.handle']
  const { detail, remark } = defineProps<{ detail: Detail; remark: string }>()
  const emit = defineEmits<{
    refresh: [row: Detail, result: 'saved' | 'conflict', remark?: string]
    closed: []
  }>()
  const form = reactive({ action: detail.allowed_actions[0], remark })
  const items = computed<FormItem[]>(() => [
    { key: 'event', label: '' },
    {
      key: 'action',
      label: $t('monitor.audit.action'),
      type: 'radiogroup',
      props: { options: detail.allowed_actions.map((value) => ({ value, label: actions[value] })) }
    },
    textField(
      'remark',
      $t('monitor.audit.remark'),
      $t('monitor.audit.remarkHint'),
      detail.remark_max_length,
      {
        type: 'textarea',
        rows: 4,
        modelModifiers: {},
        countGraphemes: countCodePoints,
        showWordLimit: true
      }
    )
  ])
  const needsRemark = computed(() => detail.remark_required[form.action])
  const rules = computed<FormRules>(() => ({
    action: {
      type: 'enum',
      enum: detail.allowed_actions,
      required: true,
      message: $t('monitor.audit.chooseAction')
    },
    remark: needsRemark.value
      ? [
          {
            required: true,
            whitespace: true,
            message: $t('monitor.event.remark_required'),
            trigger: 'submit'
          }
        ]
      : []
  }))

  let disposed = false
  onScopeDispose(() => {
    disposed = true
  })

  async function save() {
    if (disposed) return
    try {
      await adminRequest.post<Handle['response']['data']>({
        url: eventUrl(detail.event_no) + '/actions',
        data: {
          action: form.action,
          remark: form.remark?.trim() ?? '',
          version: detail.version
        } satisfies Handle['body']
      })
    } catch (error) {
      if (isHttpError(error) && error.code === 409) emit('refresh', detail, 'conflict', form.remark)
      throw error
    }
  }
</script>

<template>
  <AdminFormDialog
    :title="$t('monitor.navigation.handle')"
    width="min(520px, 94vw)"
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @saved="emit('refresh', detail, 'saved')"
    @closed="emit('closed')"
  >
    <template #event>
      <div class="w-full leading-normal wrap-anywhere">
        <strong>{{ detail.title }}</strong>
        <p class="text-xs text-g-600">{{ detail.event_no }}</p>
      </div>
    </template>
    <template #footer="{ formId, saving, cancel }">
      <ElButton :disabled="saving" @click="cancel">{{ $t('monitor.common.cancel') }}</ElButton>
      <ElButton
        type="primary"
        native-type="submit"
        :form="formId"
        :loading="saving"
        :disabled="needsRemark && !form.remark?.trim()"
        >{{ $t('monitor.audit.save') }}</ElButton
      >
    </template>
  </AdminFormDialog>
</template>
