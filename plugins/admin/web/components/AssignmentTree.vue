<script setup lang="ts">
  import { formatMenuTitle } from '@/locales'
  import { computed, useTemplateRef } from 'vue'
  import {
    ElButton,
    ElIcon,
    ElTree,
    type CheckedInfo,
    type TreeInstance,
    type TreeNodeData,
    type TreeOptionProps
  } from 'element-plus'
  import { InfoFilled } from '@element-plus/icons-vue'
  import { MenuType } from '@/types/menu'
  import { branchIds } from '@/utils/tree'
  import { menuTypes, type MenuNode, type RoleNode } from '../api'

  type Option = RoleNode | MenuNode
  const selected = defineModel<number[]>({ required: true })
  const props = defineProps<{ nodes: Option[]; roles: boolean; disabled: boolean }>()
  const tree = useTemplateRef<TreeInstance>('tree')
  const treeProps: TreeOptionProps = {
    label: (item) => (props.roles ? item.name : formatMenuTitle(item.title)),
    disabled: () => props.disabled,
    class: (item) => (item.type === MenuType.Page ? 'menu-page' : '')
  }

  const branches = computed(() => branchIds(props.nodes))
  const expanded = computed(() => branches.value.every((id) => tree.value?.getNode(id)?.expanded))

  function toggleAll() {
    const collapse = expanded.value
    for (const id of branches.value) {
      const node = tree.value?.getNode(id)
      if (collapse) node?.collapse()
      else node?.expand()
    }
  }

  function check(_item: TreeNodeData, { checkedNodes }: CheckedInfo) {
    selected.value = checkedNodes
      .filter((item) => props.roles || !item.children.length)
      .map((item) => item.id)
  }

  function getPermissionIds() {
    return tree.value?.getCheckedNodes(false, true).map((item) => item.id)
  }

  defineExpose({ getPermissionIds })

  function detail(item: Option) {
    return 'type' in item ? menuTypes[item.type] : item.code
  }
</script>

<template>
  <div class="mb-4 flex flex-wrap items-center gap-x-2 gap-y-1">
    <h3 class="font-semibold">{{
      roles ? $t('admin.assignment.assign_roles') : $t('admin.assignment.menu_permissions')
    }}</h3>
    <span class="text-xs text-[var(--el-color-primary)]">{{
      $t('admin.assignment.selected', { count: selected.length })
    }}</span>
    <ElButton
      v-if="!roles"
      class="ml-auto"
      link
      size="small"
      type="primary"
      :disabled="disabled || !branches.length"
      @click="toggleAll"
    >
      {{ expanded ? $t('admin.assignment.collapse') : $t('admin.assignment.expand') }}
    </ElButton>
  </div>
  <ElTree
    ref="tree"
    class="assignment-tree"
    node-key="id"
    :data="nodes"
    :props="treeProps"
    :default-checked-keys="selected"
    :expand-on-click-node="false"
    show-checkbox
    :check-strictly="roles"
    check-on-click-node
    default-expand-all
    :empty-text="roles ? $t('admin.assignment.no_roles') : $t('admin.assignment.no_permissions')"
    @check="check"
  >
    <template #default="{ node, data }">
      <span class="flex min-w-0 flex-1 items-center justify-between gap-2 pr-2">
        <span
          class="truncate"
          :title="data.type === MenuType.Action ? data.permission_key : node.label"
          >{{ node.label }}</span
        >
        <span v-if="data.status === 2" class="inactive text-xs">{{
          $t('admin.common.disabled')
        }}</span>
        <span
          v-else-if="data.type !== MenuType.Action || !data.parent_id"
          class="detail truncate text-xs"
          :class="{ 'font-mono': roles }"
          :title="detail(data)"
        >
          {{ detail(data) }}
        </span>
      </span>
    </template>
  </ElTree>
  <p
    v-if="!roles"
    class="mt-3 flex items-start gap-1.5 text-xs text-[var(--el-text-color-secondary)]"
  >
    <ElIcon :size="14"><InfoFilled /></ElIcon>
    {{ $t('admin.assignment.explain') }}
  </p>
</template>

<style scoped>
  .assignment-tree {
    height: min(330px, 42vh);
    overflow: auto;
    background: transparent;
  }

  .assignment-tree :deep(.el-tree-node__content) {
    min-height: 33px;
    height: auto;
    margin-bottom: 0;
  }

  .assignment-tree :deep(.is-checked > .el-tree-node__content) {
    color: var(--el-color-primary);
  }

  .assignment-tree :deep(.menu-page > .el-tree-node__children) {
    display: flex;
    flex-wrap: wrap;
    padding-inline-start: 24px;
  }

  .assignment-tree :deep(.menu-page .el-tree-node) {
    max-width: 100%;
  }

  .assignment-tree :deep(.menu-page > .el-tree-node__children .is-leaf) {
    display: none;
  }

  .detail {
    max-width: 46%;
    color: var(--el-text-color-secondary);
  }

  .inactive {
    color: var(--el-color-warning);
  }

  @media (max-width: 720px) {
    .assignment-tree {
      height: auto;
      overflow: visible;
    }

    .assignment-tree :deep(.el-tree-node__content) {
      min-height: 40px;
    }
  }
</style>
