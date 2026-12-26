<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onMounted, reactive, shallowRef } from 'vue'
  import { ElMessage, type FormRules, type TreeOptionProps } from 'element-plus'
  import { textField } from '@/utils/form/fields'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useUserStore } from '@/store/modules/user'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import {
    loginPolicy,
    passwordPolicy,
    maxPasswordBytes,
    newPasswordField,
    statusOptions
  } from '../../components/formFields'
  import {
    createAdmin,
    getPositionOptions,
    getRoles,
    updateAdmin,
    type Admin,
    type AdminInput,
    type DepartmentNode,
    type PositionOptions
  } from '../../api'
  import Assignment from '../../components/Assignment.vue'
  import { accountFields, accountInput } from './account'

  const props = defineProps<{ account: Admin | null; departments?: DepartmentNode[] }>()
  const emit = defineEmits<{ close: []; saved: []; refresh: [] }>()
  const user = useUserStore()
  const config = useSystemConfigStore()
  const policy = computed(() => passwordPolicy(config.security))
  const { hasAction } = useAction()
  const self = !!props.account && props.account.id === user.info.id
  const canLoadRoles = computed(() => hasAction('permission.roles.index'))
  const departmentProps: TreeOptionProps = {
    label: (node) =>
      node.status === 2 ? $t('admin.common.disabled_name', { name: node.name }) : node.name
  }
  const positions = shallowRef<PositionOptions>()
  const fields = reactive(accountFields(props.account))
  const login = computed(() => loginPolicy(config.login?.methods, fields))
  const rules = computed<FormRules<AdminInput>>(() => ({
    ...login.value.rules,
    password: [
      { required: !props.account, message: $t('admin.account.enter_password'), trigger: 'blur' },
      policy.value.rule,
      maxPasswordBytes
    ]
  }))

  onMounted(async () => {
    if (!hasAction('permission.positions.index')) return
    if (props.account && !props.account.position_ids) return
    try {
      positions.value = await getPositionOptions()
      fields.position_ids = props.account?.position_ids?.slice() ?? []
    } catch {
      // 岗位加载失败时省略 position_ids，保留原有关联。
    }
  })

  async function loadRoles() {
    return { nodes: await getRoles(), ids: props.account ? props.account.role_ids : [] }
  }

  const items = computed<FormItem[]>(() => [
    textField('username', $t('admin.login.username'), $t('admin.account.enter_username'), 255, {
      autocomplete: 'off'
    }),
    newPasswordField(
      'password',
      props.account ? $t('admin.password.new') : $t('admin.account.password'),
      props.account ? $t('admin.account.keep_password') : policy.value.hint
    ),
    textField('email', $t('admin.login.email'), login.value.emailHint, 255),
    textField('mobile', $t('admin.login.mobile'), login.value.mobileHint, 11),
    {
      key: 'department_id',
      label: $t('admin.account.department'),
      type: 'treeselect',
      hidden: !props.departments,
      props: {
        disabled: self && !user.info.is_super_admin,
        nodeKey: 'id',
        data: props.departments,
        props: departmentProps,
        placeholder: $t('admin.account.choose_department'),
        checkStrictly: true,
        clearable: true,
        filterable: true
      }
    },
    {
      key: 'position_ids',
      label: $t('admin.account.position'),
      type: 'select',
      hidden: !positions.value,
      props: {
        placeholder: $t('admin.account.choose_position'),
        multiple: true,
        clearable: true,
        filterable: true,
        options: positions.value?.map(({ id, name, status }) => ({
          value: id,
          label: status === 2 ? $t('admin.common.disabled_name', { name }) : name
        }))
      }
    },
    {
      key: 'status',
      label: $t('admin.common.status'),
      type: 'radiogroup',
      props: { disabled: self || undefined, options: statusOptions }
    }
  ])

  async function save(roleIds?: number[]) {
    const input = accountInput(fields, props.account, props.departments, roleIds)
    const result = props.account
      ? await updateAdmin(props.account.id, input)
      : await createAdmin({ ...input, password: fields.password })
    if (self && input.password) {
      ElMessage.success($t('admin.password.updated'))
      user.logOut()
    } else {
      if (self) Object.assign(user.info, { username: result.username, email: result.email })
      ElMessage.success(props.account ? $t('admin.account.updated') : $t('admin.account.created'))
      if (self && roleIds) window.location.reload()
      else emit('saved')
    }
  }
</script>

<template>
  <Assignment
    kind="roles"
    :editing="!!account"
    :title="account ? $t('admin.account.edit') : $t('admin.account.new')"
    :form="fields"
    :items="items"
    :rules="rules"
    :load="canLoadRoles ? loadRoles : undefined"
    :submit="save"
    @refresh="emit('refresh')"
    @closed="emit('close')"
  />
</template>
