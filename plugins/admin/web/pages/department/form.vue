<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive } from 'vue'
  import { ElMessage, type FormRules } from 'element-plus'
  import { excludeSubtree } from '@/utils/tree'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import { parentField, sortField, textField } from '@/utils/form/fields'
  import { accountRules } from '../../components/formFields'
  import {
    createDepartment,
    updateDepartment,
    type DepartmentInput,
    type DepartmentNode
  } from '../../api'

  const props = defineProps<{
    nodes: DepartmentNode[]
    department?: DepartmentNode
    parentId?: number
  }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const { department, parentId } = props
  const form = reactive<DepartmentInput>({
    parent_id: department?.parent_id ?? parentId ?? 0,
    name: department?.name ?? '',
    principal: department?.principal ?? null,
    mobile: department?.mobile ?? null,
    email: department?.email ?? null,
    sort: department?.sort ?? 0
  })
  const rules = computed<FormRules<DepartmentInput>>(() => ({
    name: [
      {
        required: true,
        whitespace: true,
        message: $t('admin.department.name_input'),
        trigger: 'blur'
      }
    ],
    email: accountRules.email
  }))

  const parents = computed(() => [
    { id: 0, name: $t('admin.department.root') },
    ...excludeSubtree(props.nodes, department?.id)
  ])

  const items = computed<FormItem[]>(() => [
    parentField($t('admin.department.parent'), parents.value),
    textField('name', $t('admin.department.name'), $t('admin.department.name_input'), 128),
    textField('principal', $t('admin.department.principal'), $t('admin.common.optional'), 64),
    textField('mobile', $t('admin.common.phone'), $t('admin.common.optional'), 30, { type: 'tel' }),
    textField('email', $t('admin.login.email'), $t('admin.common.optional'), 255),
    sortField
  ])

  async function save() {
    const input: DepartmentInput = {
      ...form,
      principal: form.principal ?? null,
      mobile: form.mobile ?? null,
      email: form.email ?? null,
      sort: form.sort ?? 0
    }
    if (department) await updateDepartment(department.id, input)
    else await createDepartment(input)
    ElMessage.success(department ? $t('admin.department.updated') : $t('admin.department.created'))
  }
</script>

<template>
  <AdminFormDialog
    :title="
      department
        ? $t('admin.department.edit')
        : parentId
          ? $t('admin.department.child')
          : $t('admin.department.new')
    "
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @saved="emit('saved')"
    @closed="emit('closed')"
  />
</template>
