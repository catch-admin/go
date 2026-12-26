<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { refreshNavigation } from '@/router'
  import { useAction } from '@/hooks/core/useAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useUserStore } from '@/store/modules/user'
  import { deleteRole, getRoles, type RoleNode } from '../../api'
  import { affectsUserRoles } from './permissions'
  import DataRangeDialog from './data-range.vue'
  import RoleForm from './form.vue'
  import RoleTable from './table.vue'

  defineOptions({ name: 'Role' })

  const user = useUserStore()
  const { hasAction } = useAction()
  const { data: roles, loading, failed, load } = useAsyncList(getRoles, [], { clearOnError: true })
  const {
    data: target,
    openCreate,
    openEdit,
    close
  } = useFormDialog<{
    role?: RoleNode
    parent?: RoleNode
  }>()
  const { data: scopeRole, openEdit: openScope, close: closeScope } = useFormDialog<RoleNode>()
  const { run, pendingId } = useRowAction<number>()

  const visibleRoles = computed(() => {
    if (user.info.is_super_admin) return roles.value

    const codes = new Set(user.info.role_codes)
    const select = (nodes: RoleNode[]): RoleNode[] =>
      nodes.flatMap((node) => (codes.has(node.code) ? [node] : select(node.children)))

    return select(roles.value)
  })

  async function onRoleChanged(role?: RoleNode) {
    if (role && affectsUserRoles(role, user.info.role_codes)) {
      await refreshNavigation()
      if (!hasAction('permission.roles.index')) {
        roles.value = []
        return
      }
    }
    await load()
  }

  function removeRole(role: RoleNode) {
    return run(role.id, {
      confirm: {
        title: $t('admin.role.delete'),
        action: $t('admin.navigation.delete'),
        message: $t('admin.role.confirm', { name: role.name })
      },
      request: deleteRole,
      success: $t('admin.role.deleted'),
      onSuccess: () => onRoleChanged(role)
    })
  }
</script>

<template>
  <div class="admin-full-height">
    <RoleTable
      :roles="visibleRoles"
      :loading="loading"
      :load-failed="failed"
      :deleting-id="pendingId"
      @refresh="load"
      @create="openCreate({})"
      @create-child="openCreate({ parent: $event })"
      @edit="openEdit({ role: $event })"
      @data-range="openScope"
      @remove="removeRole"
    />

    <DataRangeDialog
      v-if="scopeRole && hasAction('permission.roles.data-range')"
      :role="scopeRole"
      @saved="load"
      @closed="closeScope"
    />

    <RoleForm
      v-if="target"
      :roles="roles"
      v-bind="target"
      @saved="onRoleChanged(target?.role)"
      @closed="close"
    />
  </div>
</template>
