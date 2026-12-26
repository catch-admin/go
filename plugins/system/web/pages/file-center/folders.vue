<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref } from 'vue'
  import {
    ElButton,
    ElTree,
    ElDropdown,
    ElDropdownMenu,
    ElDropdownItem,
    ElIcon,
    ElInput
  } from 'element-plus'
  import {
    Files,
    Folder as FolderIcon,
    FolderAdd,
    FolderOpened,
    MoreFilled,
    Search,
    Coin
  } from '@element-plus/icons-vue'
  import { useAction } from '@/hooks/core/useAction'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import type { Folder } from '@/types/api/file'
  import { bytes } from '@/utils/format'
  import { filterTree, excludeSubtree } from '@/utils/tree'
  import { textField, parentField } from '@/utils/form/fields'
  import { uploadLocation, createFolder, updateFolder, removeFolder, type Summary } from './files'

  const { summary, selected } = defineProps<{ summary: Summary; selected?: number }>()
  const emit = defineEmits<{ select: [id?: number]; changed: [id?: number] }>()
  const { hasAction } = useAction()
  const canCreate = computed(() => hasAction('permission.file-folders.store'))
  const canEdit = computed(() => hasAction('permission.file-folders.update'))
  const canRemove = computed(() => hasAction('permission.file-folders.destroy'))
  const query = ref('')
  const tree = computed(() =>
    filterTree(summary.folders, (n) =>
      n.name.toLowerCase().includes(query.value.trim().toLowerCase())
    )
  )
  const { run } = useRowAction<number>()
  const { visible, data, openEdit, openCreate, close } = useFormDialog<Folder>()
  const form = ref({ name: '', parent_id: 0 })
  const fields = computed(() => [
    parentField($t('system.folder.parent'), [
      { id: 0, name: $t('system.folder.root') },
      ...excludeSubtree(summary.folders, data.value?.id)
    ]),
    textField('name', $t('system.folder.name'), $t('system.folder.enter_name'), 128)
  ])
  function edit(folder?: Folder, parent = 0) {
    form.value = { name: folder?.name ?? '', parent_id: folder?.parent_id ?? parent }
    if (folder) openEdit(folder)
    else openCreate()
  }
  async function save() {
    if (data.value) {
      await updateFolder(data.value.id, form.value)
      emit('changed', selected)
    } else {
      const folder = await createFolder(form.value)
      query.value = ''
      emit('changed', folder.id)
    }
  }
  function remove(folder: Folder) {
    run(folder.id, {
      confirm: {
        title: $t('system.navigation.delete_folder'),
        action: $t('system.ui.delete'),
        message: $t('system.folder.confirm_delete', { name: folder.name })
      },
      request: removeFolder,
      success: $t('system.folder.deleted'),
      onSuccess: () => emit('changed', selected === folder.id ? undefined : selected)
    })
  }
</script>
<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <header class="flex-cb">
      <h2 class="font-semibold">{{ $t('system.folder.list') }}</h2>
      <ElButton
        v-if="canCreate"
        :icon="FolderAdd"
        type="primary"
        link
        @click="edit(undefined, selected)"
        >{{ $t('system.navigation.add_folder') }}</ElButton
      >
    </header>
    <ElInput
      v-model="query"
      :prefix-icon="Search"
      :placeholder="$t('system.folder.search')"
      clearable
      :aria-label="$t('system.folder.search')"
    />
    <nav class="space-y-1">
      <button
        type="button"
        :aria-current="selected === undefined"
        @click="emit('select', undefined)"
      >
        <ElIcon :size="17"><Files /></ElIcon>{{ $t('system.file.all')
        }}<span>{{ summary.total }}</span>
      </button>
      <button type="button" :aria-current="selected === 0" @click="emit('select', 0)">
        <ElIcon :size="17"><FolderOpened /></ElIcon>{{ $t('system.folder.root')
        }}<span>{{ summary.root_count }}</span>
      </button>
    </nav>
    <div class="flex-1 overflow-auto border-t border-g-300 pt-3">
      <ElTree
        node-key="id"
        default-expand-all
        :data="tree"
        :props="{ label: 'name' }"
        :expand-on-click-node="false"
        :indent="14"
        :empty-text="$t('system.folder.empty')"
        @node-click="(f: Folder) => emit('select', f.id)"
      >
        <template #default="{ data: folder }">
          <div
            class="folder flex-c min-w-0 flex-1 gap-2 pr-2"
            :class="{ active: selected === folder.id }"
          >
            <ElIcon :size="17"><FolderIcon /></ElIcon>
            <span class="min-w-0 flex-1 truncate" :title="folder.name">{{ folder.name }}</span>
            <span class="text-xs tabular-nums text-g-500">{{ folder.count }}</span>
            <ElDropdown v-if="canCreate || canEdit || canRemove" trigger="click" @click.stop>
              <button
                type="button"
                :aria-label="$t('system.folder.actions', { name: folder.name })"
                class="flex-cc size-6 cursor-pointer rounded hover:bg-g-200"
                @click.stop
                ><ElIcon><MoreFilled /></ElIcon
              ></button>
              <template #dropdown>
                <ElDropdownMenu>
                  <ElDropdownItem v-if="canCreate" @click="edit(undefined, folder.id)">{{
                    $t('system.folder.add_child')
                  }}</ElDropdownItem>
                  <ElDropdownItem v-if="canEdit" @click="edit(folder)">{{
                    $t('system.navigation.edit_folder')
                  }}</ElDropdownItem>
                  <ElDropdownItem v-if="canRemove" @click="remove(folder)"
                    ><span class="text-danger">{{
                      $t('system.navigation.delete_folder')
                    }}</span></ElDropdownItem
                  >
                </ElDropdownMenu>
              </template>
            </ElDropdown>
          </div>
        </template>
      </ElTree>
    </div>
    <p class="text-xs text-g-500">
      {{ $t('system.file.summary_size', { size: bytes(summary.total_bytes) }) }}
    </p>
    <div class="border-t border-g-300 pt-3 text-sm">
      <div class="flex-c gap-2 text-xs text-g-500"
        ><ElIcon><Coin /></ElIcon>{{ $t('system.file.location') }}</div
      >
      <div class="mt-2 truncate font-medium">{{ uploadLocation(summary) }}</div>
    </div>
    <AdminFormDialog
      v-if="visible"
      :title="data ? $t('system.navigation.edit_folder') : $t('system.navigation.add_folder')"
      :form="form"
      :items="fields"
      :rules="{
        name: [{ required: true, whitespace: true, message: $t('system.folder.enter_name') }]
      }"
      :submit="save"
      @closed="close"
    />
  </div>
</template>
<style scoped>
  nav button {
    display: flex;
    align-items: center;
    width: 100%;
    height: 38px;
    padding: 0 12px;
    gap: 9px;
    font-size: 14px;
    border-radius: 6px;
    cursor: pointer;
    color: var(--admin-gray-700);
  }
  nav span {
    margin-left: auto;
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  nav button:hover {
    background: var(--admin-gray-100);
  }
  :deep(.el-tree-node__content) {
    height: 38px;
    border-radius: 6px;
  }
  :deep(.el-tree-node__content:has(.folder.active)),
  nav button[aria-current='true'] {
    background: var(--admin-accent-soft);
    color: var(--admin-accent);
    font-weight: 600;
  }
  .folder > :first-child {
    color: #c79436;
  }
</style>
