<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive } from 'vue'
  import { Lock } from '@element-plus/icons-vue'
  import { ElMessage, type FormRules } from 'element-plus'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import { textField } from '@/utils/form/fields'
  import { descriptionField } from '@plugins/admin/web/components/formFields'
  import { createDict, updateDict, type Dict, type DictInput } from '../../api'

  const { dict } = defineProps<{ dict: Dict | null }>()
  const emit = defineEmits<{ saved: [id: number]; closed: [] }>()
  const form = reactive<DictInput>({
    name: dict?.name ?? '',
    code: dict?.code ?? '',
    description: dict?.description ?? null
  })

  const rules = computed<FormRules<DictInput>>(() => ({
    name: [
      { required: true, whitespace: true, message: $t('system.dict.enter_name'), trigger: 'blur' }
    ],
    code: dict
      ? []
      : [
          { required: true, message: $t('system.dict.enter_code'), trigger: 'blur' },
          {
            pattern: /^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/,
            message: $t('system.dict.code_format'),
            trigger: 'blur'
          }
        ]
  }))
  const items = computed<FormItem[]>(() => [
    textField('name', $t('system.dict.name'), $t('system.dict.name_example'), 128),
    textField(
      'code',
      dict ? $t('system.dict.code') : $t('system.dict.new_code'),
      $t('system.dict.code_example'),
      64,
      {
        readonly: !!dict,
        suffixIcon: dict ? Lock : undefined
      }
    ),
    descriptionField($t('system.ui.notes'), 2)
  ])

  async function save() {
    const input = {
      name: form.name,
      description: form.description || null
    }
    const saved = dict
      ? await updateDict(dict.id, input)
      : await createDict({ ...input, code: form.code })
    ElMessage.success(dict ? $t('system.dict.updated') : $t('system.dict.created'))
    emit('saved', saved.id)
  }
</script>

<template>
  <AdminFormDialog
    :title="dict ? $t('system.navigation.edit_dict') : $t('system.navigation.add_dict')"
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @closed="emit('closed')"
  />
</template>
