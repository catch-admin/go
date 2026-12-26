<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive } from 'vue'
  import { ElMessage, type FormRules } from 'element-plus'
  import { parentField } from '@/utils/form/fields'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import {
    createRole,
    getMenus,
    getRole,
    updateRole,
    type RoleInput,
    type RoleNode
  } from '../../api'
  import Assignment from '../../components/Assignment.vue'
  import { permissionOptions } from './permissions'

  const props = defineProps<{ roles: RoleNode[]; role?: RoleNode; parent?: RoleNode }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()

  const { hasAction } = useAction()
  const form = reactive<RoleInput>({
    name: props.role?.name ?? '',
    code: props.role?.code ?? '',
    parent_id: props.role?.parent_id ?? props.parent?.id ?? 0
  })
  const canGrant = computed(
    () =>
      hasAction('permission.menus.index') &&
      ((!props.role && !form.parent_id) || hasAction('permission.roles.show'))
  )
  const rules = computed<FormRules<RoleInput>>(() => ({
    name: [
      {
        required: true,
        whitespace: true,
        max: 128,
        message: $t('admin.role.name_length'),
        trigger: 'blur'
      }
    ],
    code: [
      {
        required: true,
        whitespace: true,
        max: 128,
        message: $t('admin.role.code_length'),
        trigger: 'blur'
      }
    ]
  }))
  const title = computed(() =>
    props.role
      ? $t('admin.role.edit')
      : props.parent
        ? $t('admin.role.child')
        : $t('admin.role.new')
  )

  const parents = computed(() => [{ id: 0, name: $t('admin.role.root') }, ...props.roles])

  async function loadRoleOptions() {
    const [data, role] = await Promise.all([getMenus(), props.role && getRole(props.role.id)])
    return { nodes: data.menus, ids: role ? role.permission_ids : [] }
  }

  let allOptions: ReturnType<typeof loadRoleOptions> | undefined
  const loadPermissions = computed(() => {
    const parentId = form.parent_id
    return async (retry: boolean) => {
      if (!allOptions || retry) allOptions = loadRoleOptions()
      const [options, parent] = await Promise.all([
        allOptions,
        parentId ? getRole(parentId) : undefined
      ])
      return permissionOptions(options, parent?.permission_ids)
    }
  })

  const items = computed<FormItem[]>(() => [
    parentField($t('admin.role.parent'), parents.value, !!props.role),
    {
      key: 'name',
      label: $t('admin.role.name'),
      type: 'input',
      props: { placeholder: $t('admin.role.enter_name') }
    },
    {
      key: 'code',
      label: $t('admin.role.code'),
      type: 'input',
      props: { placeholder: $t('admin.role.enter_code') }
    }
  ])

  async function save(permissionIds?: number[]) {
    const input: RoleInput = { ...form }
    if (permissionIds) input.permission_ids = permissionIds
    if (props.role) await updateRole(props.role.id, input)
    else await createRole(input)
    ElMessage.success(props.role ? $t('admin.role.updated') : $t('admin.role.created'))
    emit('saved')
  }
</script>

<template>
  <Assignment
    kind="permissions"
    :editing="!!role"
    :title="title"
    :form="form"
    :items="items"
    :rules="rules"
    :load="canGrant ? loadPermissions : undefined"
    :submit="save"
    @closed="emit('closed')"
  >
    <p v-if="form.parent_id" class="text-xs text-[var(--el-text-color-secondary)]">
      {{ $t('admin.role.inheritance') }}
      <template v-if="role">{{ $t('admin.role.replace') }}</template>
    </p>
  </Assignment>
</template>
