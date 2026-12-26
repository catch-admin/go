<script setup lang="ts">
  import { useId, useTemplateRef } from 'vue'
  import { ElButton, ElDialog, type FormRules } from 'element-plus'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import AdminForm, { type FormItem } from '../admin-form/index.vue'
  import { editorFormProps, preventImplicitSubmit } from '../admin-form/editor'

  defineOptions({ name: 'AdminFormDialog' })
  const visible = defineModel<boolean>({ default: true })
  const props = defineProps<{
    title: string
    width?: string | number
    form: Record<string, unknown>
    items: FormItem[]
    rules?: FormRules
    submit: () => Promise<void>
  }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const formId = useId()
  const formRef = useTemplateRef<InstanceType<typeof AdminForm>>('formRef')
  const { saving, submit: save } = useFormSubmit(formRef, async () => {
    await props.submit()
    visible.value = false
    emit('saved')
  })

  function cancel() {
    if (!saving.value) visible.value = false
  }
</script>

<template>
  <ElDialog
    v-model="visible"
    :title="title"
    :width="width ?? 'min(480px, 96vw)'"
    align-center
    destroy-on-close
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
    :show-close="!saving"
    @closed="emit('closed')"
  >
    <AdminForm
      ref="formRef"
      v-bind="editorFormProps"
      :form-id="formId"
      :model-value="form"
      :items="items"
      :rules="rules"
      :disabled="saving"
      @keydown.enter="preventImplicitSubmit"
      @submit="save"
    >
      <template v-for="key in Object.keys($slots).filter((key) => key !== 'footer')" #[key]="scope">
        <slot :name="key" v-bind="scope" />
      </template>
    </AdminForm>
    <template #footer>
      <slot name="footer" v-bind="{ formId, saving, uploading: formRef?.uploading, cancel }">
        <ElButton :disabled="saving" @click="cancel">{{ $t('common.cancel') }}</ElButton>
        <ElButton
          type="primary"
          :loading="saving"
          :disabled="formRef?.uploading"
          native-type="submit"
          :form="formId"
        >
          {{ $t('common.save') }}
        </ElButton>
      </slot>
    </template>
  </ElDialog>
</template>
