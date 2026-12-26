<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, onDeactivated, ref, shallowRef, useTemplateRef, watch } from 'vue'
  import { useDropZone, useFileDialog, useMediaQuery, useTimeoutFn } from '@vueuse/core'
  import {
    ElButton,
    ElIcon,
    ElDrawer,
    ElEmpty,
    ElAlert,
    ElRadioGroup,
    ElRadioButton,
    ElDropdown,
    ElDropdownItem,
    ElDropdownMenu,
    ElMessage,
    ElMessageBox
  } from 'element-plus'
  import {
    Upload,
    ArrowDown,
    Close,
    Download,
    Link,
    Lock,
    MoreFilled,
    FolderOpened,
    Folder,
    Delete,
    EditPen,
    View
  } from '@element-plus/icons-vue'
  import FileSaver from 'file-saver'
  import { kinds } from '@/api/file'
  import type { FileFilters, FileRow } from '@/types/api/file'
  import { formatDateTime } from '@/utils/date'
  import { bytes } from '@/utils/format'
  import { textField, parentField, searchInput, searchSelect } from '@/utils/form/fields'
  import { useAction } from '@/hooks/core/useAction'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { uploadError } from '@/utils/upload'
  import { useTable } from '@/hooks/core/useTable'
  import { useFormDialog } from '@/hooks/core/useFormDialog'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import AdminTablePanel from '@/components/core/tables/admin-table-panel/index.vue'
  import AdminSearchBar from '@/components/core/forms/admin-search-bar/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import Folders from './folders.vue'
  import FileIcon from './file-icon.vue'
  import UploadBatchRows, { type UploadBatch } from './upload.vue'
  import {
    defaultProviders,
    providerLabel,
    content,
    getFile,
    getSummary,
    listFiles,
    moveFiles,
    renameFile,
    shareFile,
    removeFiles,
    type Summary
  } from './files'

  defineOptions({ name: 'FileCenter' })
  const { hasAction } = useAction()
  const can = (action: string) => hasAction('permission.files.' + action)
  const compact = useMediaQuery('(max-width:1199px)')
  const mobile = useMediaQuery('(max-width:639px)')
  const drawer = ref(false)
  const selection = shallowRef<FileRow[]>([])
  const filters = ref<Partial<FileFilters>>({})
  const applied = shallowRef<FileFilters>({ scope: 'self' })
  const folderId = ref<number>()
  const {
    data: summary,
    load: reloadSummary,
    failed
  } = useAsyncList<Summary | undefined>(
    (signal) => (can('summary') ? getSummary(applied.value, signal) : Promise.resolve(undefined)),
    undefined,
    { clearOnError: true }
  )
  const searchItems = computed(() =>
    [
      searchInput('keyword', $t('system.file.name'), $t('system.file.search')),
      searchSelect(
        'kind',
        $t('system.file.type'),
        $t('system.file.all_types'),
        Object.entries(kinds).map(([value, label]) => ({ value, label }))
      ),
      searchSelect(
        'provider',
        $t('system.storage.provider'),
        $t('system.file.all_providers'),
        summary.value?.providers.map(({ value, label }) => ({
          value,
          label: formatMenuTitle(label)
        })) ?? defaultProviders
      )
    ].map((item) => (mobile.value ? { ...item, span: 24 } : item))
  )
  const { tableProps, columnChecks, search, refreshRemove, refreshData, pagination } = useTable({
    core: {
      apiFn: listFiles,
      immediate: can('index'),
      apiParams: { size: 20, scope: 'self' },
      columnsFactory: () => [
        ...(can('move') || can('destroy') ? [{ type: 'selection' as const, width: 42 }] : []),
        { prop: 'display_name', label: $t('system.file.name'), minWidth: 205, useSlot: true },
        {
          prop: 'kind',
          label: $t('system.ui.type'),
          width: 78,
          formatter: (row) => kinds[row.kind]
        },
        {
          prop: 'size_bytes',
          label: $t('system.ui.size'),
          width: 100,
          formatter: (row) => bytes(row.size_bytes)
        },
        {
          prop: 'provider',
          label: $t('system.storage.provider'),
          minWidth: 116,
          formatter: (row) => providerLabel(row.provider, summary.value)
        },
        {
          prop: 'creator_name',
          label: $t('system.file.uploader'),
          width: 98,
          showOverflowTooltip: true
        },
        {
          prop: 'created_at',
          label: $t('system.file.uploaded_at'),
          width: 172,
          formatter: (row) => formatDateTime(row.created_at)
        },
        {
          prop: 'operation',
          label: $t('system.ui.actions'),
          width: 94,
          fixed: 'right',
          useSlot: true,
          visible: ['download', 'update', 'move', 'destroy', 'show'].some(can)
        }
      ]
    },
    hooks: {
      onSuccess: () => {
        selection.value = []
      }
    }
  })
  const columns = computed(() =>
    mobile.value
      ? tableProps.value.columns
          .filter(
            (col: { prop?: string }) =>
              !col.prop || ['display_name', 'operation'].includes(col.prop)
          )
          .map((col: { prop?: string }) =>
            col.prop === 'display_name' ? { ...col, minWidth: 130 } : col
          )
      : tableProps.value.columns
  )
  const folderName = computed(() => {
    if (folderId.value === undefined) return $t('system.file.all')
    if (folderId.value === 0) return $t('system.folder.root')
    return (
      findFolder(summary.value?.folders ?? [], folderId.value)?.name ?? $t('system.folder.current')
    )
  })
  function findFolder(
    rows: Summary['folders'],
    id: number
  ): Summary['folders'][number] | undefined {
    for (const row of rows) {
      const found = row.id === id ? row : findFolder(row.children, id)
      if (found) return found
    }
  }
  const displayedCount = computed(() => {
    if (can('index')) return pagination.total
    const data = summary.value
    if (!data || folderId.value === undefined) return data?.total ?? 0
    if (folderId.value === 0) return data.root_count
    return findFolder(data.folders, folderId.value)?.count ?? 0
  })
  function selectFolder(id?: number) {
    drawer.value = false
    folderId.value = id
    selection.value = []
    if (!can('index')) return
    return search({ ...applied.value, folder_id: id?.toString() })
  }
  function apply(scope = applied.value.scope) {
    applied.value = { ...filters.value, scope }
    reloadSummary()
    selectFolder(folderId.value)
  }
  function changed(id?: number) {
    reloadSummary()
    selectFolder(id)
  }
  function refresh() {
    refreshData()
    reloadSummary()
  }

  const list = useTemplateRef<HTMLElement>('list')
  const config = useSystemConfigStore()
  const uploadEnabled = computed(() => can('index') && !!config.upload)
  const destination = computed(() =>
    folderId.value === undefined ? $t('system.folder.root') : folderName.value
  )
  const batches = ref<UploadBatch[]>([])
  const folded = ref(false)
  const activeId = computed(() => batches.value.find((batch) => batch.busy)?.id)
  const done = computed(() => batches.value.reduce((n, batch) => n + batch.done, 0))
  const total = computed(() => batches.value.reduce((n, batch) => n + batch.total, 0))
  let serial = 0

  function clearUploads() {
    batches.value = []
  }
  onDeactivated(clearUploads)
  const dismiss = useTimeoutFn(clearUploads, 1600, { immediate: false })
  watch([done, total], ([count, size]) => {
    dismiss.stop()
    if (!size) clearUploads()
    else if (count === size) dismiss.start()
  })
  watch(activeId, (id) => {
    if (!id && done.value) refresh()
  })

  function enqueue(files: FileList | File[] | null) {
    const policy = config.upload
    if (!files || !uploadEnabled.value || !policy) return
    const groups = new Map<boolean, File[]>()
    for (const file of Array.from(files)) {
      const ext = file.name.slice(file.name.lastIndexOf('.') + 1).toLowerCase()
      const image = policy.image_extensions.includes(ext)
      const error = uploadError(file, policy, image)
      if (error) {
        ElMessage.warning({ message: error, grouping: true })
        continue
      }
      if (!groups.has(image)) groups.set(image, [])
      groups.get(image)!.push(file)
    }
    // 每批固定目录和上传接口，切换目录不影响等待中的文件和重试。
    for (const [image, group] of groups) {
      folded.value = false
      batches.value.push({
        id: ++serial,
        image,
        files: group,
        folderId: folderId.value ?? 0,
        folderName: folderId.value ? destination.value : '',
        busy: true,
        done: 0,
        total: group.length
      })
    }
  }

  const { open, onChange } = useFileDialog({
    reset: true,
    accept: computed(() => config.upload?.extensions.map((ext) => '.' + ext).join(',') ?? '')
  })
  onChange(enqueue)
  const { isOverDropZone } = useDropZone(list, enqueue)

  const { data: detail, openEdit: showDetail, close: closeDetail } = useFormDialog<FileRow>()
  const { run, pending } = useRowAction<number>()
  function download(row: FileRow) {
    run(row.id, {
      request: (id) => content(id, false),
      onSuccess: (blob) => FileSaver.saveAs(blob, row.display_name)
    })
  }
  const canShare = (row: FileRow) =>
    can('download') && row.provider === 'local' && row.is_public === false

  async function share(row: FileRow) {
    const result = await ElMessageBox.prompt(
      $t('system.file.share_prompt', { name: row.display_name }),
      $t('system.file.share'),
      {
        inputValue: '60',
        inputPattern: /^[1-9]\d*$/,
        inputErrorMessage: $t('system.file.enter_minutes'),
        confirmButtonText: $t('system.file.copy_link'),
        cancelButtonText: $t('system.ui.cancel')
      }
    ).catch(() => null)
    if (!result) return
    const minutes = Number(result.value)
    await run(row.id, {
      request: (id) => shareFile(id, minutes),
      onSuccess: async (url) => {
        try {
          await navigator.clipboard.writeText(url)
          ElMessage.success($t('system.file.link_copied', minutes))
        } catch {
          await ElMessageBox.alert(url, $t('system.file.copy_failed'))
        }
      }
    })
  }
  function remove(rows: FileRow[]) {
    const ids = rows.map((r) => r.id)
    run(ids[0], {
      confirm: {
        title: $t('system.navigation.delete_file'),
        action: $t('system.ui.confirm_delete'),
        message:
          ids.length === 1
            ? $t('system.file.confirm_delete', { name: rows[0].display_name })
            : $t('system.file.confirm_multiple', ids.length)
      },
      request: () => removeFiles(ids),
      success: $t('system.file.deleted'),
      onSuccess: saved
    })
  }
  const rename = shallowRef<FileRow>()
  const form = ref({ display_name: '' })
  const extension = computed(() => rename.value?.original_name.match(/\.[^.]+$/)?.[0] ?? '')
  const nameField = computed(() => ({
    ...textField(
      'display_name',
      $t('system.file.name'),
      $t('system.file.enter_name'),
      255 - extension.value.length
    ),
    slots: extension.value ? { append: () => extension.value } : undefined
  }))
  function edit(row: FileRow) {
    rename.value = row
    form.value = {
      display_name: row.display_name.slice(0, row.display_name.length - extension.value.length)
    }
  }
  async function saveName() {
    await renameFile(rename.value!.id, form.value.display_name.trim() + extension.value)
    ElMessage.success($t('system.file.renamed'))
  }
  const moveIds = shallowRef<number[]>([])
  const target = ref({ folder_id: 0 })
  function move(rows: FileRow[]) {
    moveIds.value = rows.map((r) => r.id)
    target.value = { folder_id: folderId.value ?? 0 }
  }
  async function saveMove() {
    await moveFiles(moveIds.value, target.value.folder_id)
    ElMessage.success($t('system.file.moved'))
  }
  function saved() {
    closeDetail()
    refreshRemove()
    reloadSummary()
  }
</script>

<template>
  <ElEmpty v-if="!can('index') && !can('summary')" :description="$t('system.file.forbidden')" />
  <div v-else class="flex min-w-0 gap-3">
    <component
      :is="compact ? ElDrawer : 'aside'"
      v-if="summary && can('index')"
      v-bind="
        compact
          ? { modelValue: drawer, direction: 'ltr', size: 'min(328px,90vw)', withHeader: false }
          : { class: 'admin-full-height admin-card w-60 shrink-0 p-4' }
      "
      @close="drawer = false"
    >
      <Folders :summary="summary" :selected="folderId" @select="selectFolder" @changed="changed" />
    </component>
    <div ref="list" class="admin-full-height relative min-w-0 flex-1">
      <div
        v-if="uploadEnabled && isOverDropZone"
        class="pointer-events-none absolute inset-0 z-50 grid place-items-center rounded-xl border-2 border-dashed border-theme bg-box/90 px-4 text-theme"
      >
        {{ $t('system.file.drop', { destination }) }}
      </div>
      <header class="flex-cb mb-3 min-h-9 gap-2">
        <div class="flex-c min-w-0 gap-2">
          <ElButton
            v-if="compact && summary && can('index')"
            :icon="FolderOpened"
            :aria-label="$t('system.folder.choose')"
            @click="drawer = true"
          />
          <h2 class="truncate font-semibold">{{ folderName }}</h2>
          <span v-if="!mobile || !can('index')" class="shrink-0 text-sm text-g-500">{{
            $t('system.file.count', displayedCount)
          }}</span>
        </div>
        <ElRadioGroup
          :model-value="applied.scope"
          size="small"
          :aria-label="$t('system.file.scope')"
          @change="(value) => apply(value === 'all' ? 'all' : 'self')"
        >
          <ElRadioButton value="self">{{ $t('system.ui.mine') }}</ElRadioButton
          ><ElRadioButton value="all">{{ $t('system.ui.all_visible') }}</ElRadioButton>
        </ElRadioGroup>
      </header>
      <ElAlert v-if="failed" type="warning" :closable="false"
        >{{ $t('system.file.summary_failed') }}
        <ElButton link @click="reloadSummary">{{ $t('system.ui.reload') }}</ElButton></ElAlert
      >
      <AdminSearchBar
        v-model="filters"
        :items="searchItems"
        :span="mobile ? 12 : 6"
        search-on-enter
        @search="apply()"
        @reset="apply()"
      />
      <div v-if="!can('index')" class="admin-card p-4">
        <Folders
          v-if="summary"
          :summary="summary"
          :selected="folderId"
          @select="selectFolder"
          @changed="changed"
        />
      </div>
      <AdminTablePanel
        v-else
        v-bind="tableProps"
        :columns="columns"
        v-model:column-checks="columnChecks"
        :pagination-options="{
          layout: mobile ? 'prev, pager, next' : 'total, prev, pager, next, sizes',
          pagerCount: 5
        }"
        :empty-text="$t('system.file.empty')"
        :error-text="$t('system.file.load_failed')"
        @refresh="refresh"
        @selection-change="(rows: FileRow[]) => (selection = rows)"
      >
        <template #toolbar>
          <div class="flex-c flex-wrap gap-2 [&_.el-button+.el-button]:ml-0!">
            <template v-if="selection.length">
              <span class="mr-1 text-sm text-primary">{{
                $t('system.file.selected', selection.length)
              }}</span>
              <ElButton v-if="can('move') && summary" :icon="Folder" @click="move(selection)">{{
                $t('system.file.move')
              }}</ElButton>
              <ElButton
                v-if="can('destroy')"
                :icon="Delete"
                type="danger"
                plain
                :disabled="pending"
                @click="remove(selection)"
                >{{ $t('system.ui.delete') }}</ElButton
              >
            </template>
            <template v-else>
              <ElButton type="primary" :icon="Upload" :disabled="!uploadEnabled" @click="open()">
                {{ $t('system.file.upload') }}
              </ElButton>
              <span
                v-if="uploadEnabled && !mobile"
                class="max-w-60 truncate text-xs text-g-500"
                :title="destination"
              >
                {{ $t('system.file.drag', { destination }) }}
              </span>
            </template>
          </div>
        </template>
        <template #display_name="{ row }">
          <div class="flex-c gap-3 py-1">
            <FileIcon :key="row.id" :file="row" />
            <div class="min-w-0">
              <button
                v-if="can('show')"
                class="block max-w-full cursor-pointer truncate font-medium hover:text-primary"
                :title="row.display_name"
                @click="showDetail((signal) => getFile(row.id, signal))"
                >{{ row.display_name }}</button
              >
              <span v-else class="block truncate">{{ row.display_name }}</span>
              <div class="flex-c gap-1.5 text-xs text-g-500">
                <span
                  v-if="row.is_public === false"
                  class="flex-c shrink-0 gap-0.5 rounded bg-warning/10 px-1 font-medium text-warning"
                >
                  <ElIcon aria-hidden="true"><Lock /></ElIcon>{{ $t('system.storage.private') }}
                </span>
                <span class="truncate">{{ row.folder_name || $t('system.folder.root') }}</span>
                <span v-if="mobile" class="shrink-0">· {{ bytes(row.size_bytes) }}</span>
              </div>
            </div>
          </div>
        </template>
        <template #operation="{ row }">
          <div class="flex-c">
            <ElButton
              v-if="can('download')"
              text
              circle
              :icon="Download"
              :title="$t('system.file.download')"
              :aria-label="$t('system.file.download')"
              :disabled="pending"
              @click="download(row)"
            />
            <ElDropdown
              v-if="
                canShare(row) ||
                can('show') ||
                can('update') ||
                (can('move') && summary) ||
                can('destroy')
              "
              trigger="click"
            >
              <ElButton text circle :icon="MoreFilled" :aria-label="$t('system.ui.more')" />
              <template #dropdown>
                <ElDropdownMenu>
                  <ElDropdownItem
                    v-if="can('show')"
                    :icon="View"
                    @click="showDetail((signal) => getFile(row.id, signal))"
                    >{{ $t('system.file.details') }}</ElDropdownItem
                  >
                  <ElDropdownItem
                    v-if="canShare(row)"
                    :icon="Link"
                    :disabled="pending"
                    @click="share(row)"
                    >{{ $t('system.file.share') }}</ElDropdownItem
                  >
                  <ElDropdownItem v-if="can('update')" :icon="EditPen" @click="edit(row)">{{
                    $t('system.file.rename')
                  }}</ElDropdownItem>
                  <ElDropdownItem
                    v-if="can('move') && summary"
                    :icon="Folder"
                    @click="move([row])"
                    >{{ $t('system.file.move_to') }}</ElDropdownItem
                  >
                  <ElDropdownItem
                    v-if="can('destroy')"
                    :icon="Delete"
                    :disabled="pending"
                    @click="remove([row])"
                    ><span class="text-danger">{{ $t('system.ui.delete') }}</span></ElDropdownItem
                  >
                </ElDropdownMenu>
              </template>
            </ElDropdown>
          </div>
        </template>
      </AdminTablePanel>
    </div>
    <Teleport to="body">
      <aside
        v-if="total"
        class="fixed right-4 bottom-4 z-[1900] w-90 max-w-[calc(100vw-2rem)] overflow-hidden rounded-xl border border-g-300 bg-box text-sm text-g-800 shadow-xl"
      >
        <header class="flex-c gap-2 pr-3">
          <button
            type="button"
            class="flex-cb h-11 flex-1 cursor-pointer pl-4 font-medium"
            :aria-expanded="!folded"
            @click="folded = !folded"
          >
            <span aria-live="polite">
              {{ activeId ? $t('system.file.uploading') : $t('system.file.uploaded') }} {{ done }} /
              {{ total }}
              <span v-if="!activeId && total > done" class="text-danger">
                · {{ $t('system.file.failures', total - done) }}</span
              >
            </span>
            <ElIcon :class="{ 'rotate-180': folded }"><ArrowDown /></ElIcon>
          </button>
          <ElButton
            v-if="!activeId"
            link
            :icon="Close"
            :aria-label="$t('system.ui.close')"
            @click="clearUploads"
          />
        </header>
        <div
          v-show="!folded"
          class="max-h-[40vh] divide-y divide-g-200 overflow-auto border-t border-g-300"
        >
          <template v-for="(batch, i) in batches" :key="batch.id">
            <UploadBatchRows
              v-if="!batch.busy || batch.id === activeId"
              :batch="batch"
              :can-retry="uploadEnabled && (!activeId || batch.id === activeId)"
              @change="Object.assign(batch, $event)"
            />
            <div v-else class="flex-cb gap-2 px-4 py-3 text-xs text-g-500">
              <span class="truncate"
                >{{ batch.folderName || $t('system.folder.root') }} ·
                {{ $t('system.file.waiting', batch.total) }}</span
              >
              <ElButton
                link
                :icon="Close"
                :aria-label="$t('system.file.cancel_queue')"
                @click="batches.splice(i, 1)"
              />
            </div>
          </template>
        </div>
      </aside>
    </Teleport>
    <ElDrawer
      :model-value="!!detail"
      size="min(440px,100vw)"
      :title="$t('system.file.details')"
      @closed="closeDetail"
    >
      <template v-if="detail">
        <div class="flex-cc overflow-hidden rounded-lg bg-g-100"
          ><FileIcon :file="detail" large
        /></div>
        <h3 class="my-5 font-semibold break-all">{{ detail.display_name }}</h3>
        <dl class="grid grid-cols-[5rem_1fr] gap-4 text-sm">
          <template
            v-for="(value, key) in {
              [$t('system.file.original')]: detail.original_name,
              [$t('system.file.folder')]: detail.folder_name || $t('system.folder.root'),
              [$t('system.file.type')]: kinds[detail.kind],
              [$t('system.file.size')]: bytes(detail.size_bytes),
              MIME: detail.mime_type,
              [$t('system.storage.provider')]: providerLabel(detail.provider, summary),
              [$t('system.storage.name')]: detail.storage_name,
              [$t('system.file.uploader')]: detail.creator_name,
              [$t('system.file.uploaded_at')]: formatDateTime(detail.created_at)
            }"
            :key="key"
          >
            <dt class="text-g-500">{{ key }}</dt
            ><dd class="break-all">{{ value }}</dd>
          </template>
        </dl>
      </template>
      <template v-if="detail" #footer>
        <div class="flex-c flex-wrap gap-y-2">
          <ElButton
            v-if="can('download')"
            type="primary"
            :disabled="pending"
            @click="download(detail)"
            >{{ $t('system.file.download') }}</ElButton
          >
          <ElButton v-if="can('update')" @click="edit(detail)">{{
            $t('system.file.rename')
          }}</ElButton>
          <ElButton v-if="can('move') && summary" @click="move([detail])">{{
            $t('system.file.move')
          }}</ElButton>
          <ElButton
            v-if="can('destroy')"
            type="danger"
            text
            :disabled="pending"
            @click="remove([detail])"
            >{{ $t('system.ui.delete') }}</ElButton
          >
        </div>
      </template>
    </ElDrawer>
    <AdminFormDialog
      v-if="rename"
      :title="$t('system.file.rename')"
      :form="form"
      :items="[nameField]"
      :rules="{
        display_name: [{ required: true, whitespace: true, message: $t('system.file.enter_name') }]
      }"
      :submit="saveName"
      @saved="saved"
      @closed="rename = undefined"
    />
    <AdminFormDialog
      v-if="moveIds.length && summary"
      :title="$t('system.file.move_count', moveIds.length)"
      :form="target"
      :items="[
        {
          ...parentField($t('system.folder.destination'), [
            { id: 0, name: $t('system.folder.root') },
            ...summary.folders
          ]),
          key: 'folder_id'
        }
      ]"
      :submit="saveMove"
      @saved="saved"
      @closed="moveIds = []"
    />
  </div>
</template>
