<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive } from 'vue'
  import { ElMessage, type FormRules } from 'element-plus'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import { sortField, textField } from '@/utils/form/fields'
  import { descriptionField, statusField } from '../../components/formFields'
  import {
    createPosition,
    updatePosition,
    type Position,
    type PositionInput,
    type UpdatePositionInput
  } from '../../api'

  const { position } = defineProps<{ position: Position | null }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const form = reactive<PositionInput>({
    name: position?.name ?? '',
    code: position?.code ?? null,
    description: position?.description ?? null,
    sort: position?.sort ?? 0,
    status: position?.status ?? 1
  })

  const rules = computed<FormRules<PositionInput>>(() => ({
    name: [
      {
        required: true,
        whitespace: true,
        message: $t('admin.position.enter_name'),
        trigger: 'blur'
      }
    ]
  }))
  const items = computed<FormItem[]>(() => [
    textField('name', $t('admin.position.label'), $t('admin.position.enter_name'), 128),
    textField('code', $t('admin.position.code_label'), $t('admin.common.unique_code'), 128),
    { ...statusField, hidden: !!position },
    sortField,
    descriptionField($t('admin.position.description_label'))
  ])

  async function save() {
    const input: UpdatePositionInput = {
      name: form.name,
      code: form.code || null,
      description: form.description || null,
      sort: form.sort ?? 0
    }
    if (position) await updatePosition(position.id, input)
    else await createPosition({ ...input, status: form.status })
    ElMessage.success(position ? $t('admin.position.updated') : $t('admin.position.created'))
  }
</script>

<template>
  <AdminFormDialog
    :title="position ? $t('admin.position.edit') : $t('admin.position.new')"
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @saved="emit('saved')"
    @closed="emit('closed')"
  />
</template>
