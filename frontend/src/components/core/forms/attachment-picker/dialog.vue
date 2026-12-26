<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onScopeDispose, ref, shallowRef, watch } from 'vue'
  import {
    ElButton,
    ElDialog,
    ElEmpty,
    ElIcon,
    ElInput,
    ElOption,
    ElPagination,
    ElRadioButton,
    ElRadioGroup,
    ElSelect,
    ElTag,
    ElTreeSelect
  } from 'element-plus'
  import { Check, FolderOpened, Search } from '@element-plus/icons-vue'
  import { kinds } from '@/api/file'
  import { bytes } from '@/utils/format'
  import {
    getSummary,
    listFiles,
    selectedAttachments,
    type Attachment,
    type SelectedAttachment,
    type Filters,
    type Summary
  } from './attachments'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useAction } from '@/hooks/core/useAction'
  import Thumbnail from './thumbnail.vue'

  const props = defineProps<{
    kind?: Attachment['kind']
    multiple?: boolean
    limit?: number
    existing: (number | undefined)[]
  }>()
  const emit = defineEmits<{ confirm: [files: SelectedAttachment[]]; closed: [] }>()
  const visible = shallowRef(true)
  const { hasAction } = useAction()
  const pending = shallowRef<AbortController>()
  onScopeDispose(() => pending.value?.abort())
  const scope = shallowRef<Filters['scope']>('self')
  const filterKind = shallowRef<Filters['kind']>()
  const image = computed(() => (props.kind ?? filterKind.value) === 'image')
  const folder = shallowRef<number>()
  const query = shallowRef('')
  const keyword = shallowRef('')
  const page = shallowRef(1)
  const pageSize = computed(() => (image.value ? 8 : 6))
  const picked = ref<Attachment[]>([])
  watch(
    () => props.kind,
    () => {
      picked.value = []
    }
  )
  const remaining = computed(() =>
    !props.multiple
      ? 1
      : props.limit == null
        ? Infinity
        : Math.max(0, props.limit - props.existing.length)
  )
  const selected = (file: Attachment) => picked.value.some((f) => f.id === file.id)
  const locked = (file: Attachment) =>
    props.existing.includes(file.id) ||
    (props.multiple && !selected(file) && picked.value.length >= remaining.value)
  const filters = computed<Filters>(() => ({
    scope: scope.value,
    kind: props.kind ?? filterKind.value,
    keyword: keyword.value || undefined,
    folder_id: folder.value?.toString()
  }))
  const { data: summary, load: reloadFolders } = useAsyncList<Summary | undefined>(
    (signal) =>
      hasAction('permission.files.summary')
        ? getSummary({ scope: scope.value }, signal)
        : Promise.resolve(undefined),
    undefined,
    { clearOnError: true }
  )
  const directories = computed(() => [
    { id: 0, name: $t('attachment.root'), children: [] },
    ...(summary.value?.folders ?? [])
  ])
  const {
    data: result,
    loading,
    failed,
    load
  } = useAsyncList<Api.Common.PaginatedResponse<Attachment> | undefined>(
    (signal) => listFiles({ ...filters.value, current: page.value, size: pageSize.value }, signal),
    undefined,
    { clearOnError: true }
  )
  watch(scope, () => reloadFolders())
  watch(query, (text, _, cleanup) => {
    const timer = setTimeout(() => (keyword.value = text.trim()), 220)
    cleanup(() => clearTimeout(timer))
  })
  watch(filters, () => {
    page.value = 1
    load()
  })
  function turn(current: number) {
    page.value = current
    load()
  }
  function choose(file: Attachment) {
    if (pending.value || locked(file)) return
    if (selected(file)) picked.value = picked.value.filter((f) => f.id !== file.id)
    else if (props.multiple) picked.value.push(file)
    else picked.value = [file]
  }
  async function confirm() {
    if (
      pending.value ||
      !picked.value.length ||
      picked.value.length > remaining.value ||
      picked.value.some(locked)
    )
      return
    const request = new AbortController()
    pending.value = request
    try {
      const files = await selectedAttachments(picked.value, request.signal)
      if (request.signal.aborted || !visible.value) return
      emit('confirm', files)
      visible.value = false
    } catch {
      // The request client reports the error. Keep the selection for retry.
    } finally {
      pending.value = undefined
    }
  }
</script>
<template>
  <ElDialog
    v-model="visible"
    append-to-body
    align-center
    width="min(880px, 95vw)"
    class="attachment-dialog"
    :title="$t('attachment.title')"
    :close-on-click-modal="false"
    @close="pending?.abort()"
    @closed="emit('closed')"
  >
    <template #header>
      <div class="heading"
        ><ElIcon :size="20"><FolderOpened /></ElIcon>{{ $t('attachment.title')
        }}<span
          >{{ kind ? $t('attachment.only', { kind: kinds[kind] }) + ' · ' : ''
          }}{{ multiple ? $t('attachment.multiple') : $t('attachment.single') }}</span
        ></div
      >
    </template>
    <div class="workspace">
      <div class="filters">
        <ElRadioGroup v-model="scope" :aria-label="$t('attachment.scope')">
          <ElRadioButton value="self">{{ $t('attachment.own') }}</ElRadioButton>
          <ElRadioButton value="all">{{ $t('attachment.all') }}</ElRadioButton>
        </ElRadioGroup>
        <ElTreeSelect
          v-if="summary"
          v-model="folder"
          class="dirs"
          :data="directories"
          :props="{ label: 'name' }"
          node-key="id"
          :placeholder="$t('attachment.allFolders')"
          check-strictly
          clearable
          filterable
          :aria-label="$t('attachment.folder')"
        />
        <ElSelect
          v-if="!kind"
          v-model="filterKind"
          class="types"
          :placeholder="$t('attachment.allTypes')"
          clearable
          :aria-label="$t('attachment.type')"
        >
          <ElOption v-for="(label, value) in kinds" :key="value" :label="label" :value="value" />
        </ElSelect>
        <ElInput
          v-model="query"
          class="search"
          clearable
          :prefix-icon="Search"
          maxlength="128"
          :placeholder="$t('attachment.search')"
          :aria-label="$t('attachment.search')"
          @keydown.enter.prevent="keyword = query.trim()"
        />
      </div>
      <div :key="page" class="scroll-area" :class="{ photos: image }">
        <div v-if="loading" class="state" role="status">{{ $t('attachment.loading') }}</div>
        <div v-else-if="failed" class="state"
          >{{ $t('attachment.failed') }}
          <ElButton link type="primary" @click="load">{{ $t('table.retry') }}</ElButton></div
        >
        <ElEmpty
          v-else-if="!result?.data.length"
          :image-size="86"
          :description="$t('attachment.empty')"
        />
        <div v-else :class="image ? 'gallery' : 'rows'">
          <div v-if="!image" class="columns file-line"
            ><span /><span>{{ $t('attachment.name') }}</span
            ><span>{{ $t('attachment.size') }}</span
            ><span>{{ $t('attachment.owner') }}</span
            ><span>{{ $t('attachment.uploaded') }}</span></div
          >
          <button
            type="button"
            v-for="file in result.data"
            :key="file.id"
            class="option"
            :class="{ active: selected(file), 'file-line': !image }"
            :aria-pressed="selected(file)"
            :disabled="!!pending || locked(file)"
            @click="choose(file)"
          >
            <span v-if="existing.includes(file.id)" class="added">{{
              multiple ? $t('attachment.added') : $t('attachment.current')
            }}</span>
            <span v-else class="tick" :class="{ radio: !multiple }"
              ><ElIcon v-if="selected(file)"><Check /></ElIcon
            ></span>
            <span class="main">
              <Thumbnail :file="file" class="art" />
              <span class="details">
                <span class="filename" :title="file.display_name">{{ file.display_name }}</span>
                <span class="sub"
                  >{{ file.folder_name
                  }}<template v-if="image"> · {{ bytes(file.size_bytes) }}</template></span
                >
              </span>
            </span>
            <template v-if="!image">
              <span class="size">{{ bytes(file.size_bytes) }}</span
              ><span class="creator">{{ file.creator_name }}</span>
              <span class="time">{{
                new Date(file.created_at).toLocaleDateString($i18n.locale)
              }}</span>
            </template>
          </button>
        </div>
      </div>
      <div class="pager">
        <span>{{ $t(image ? 'attachment.images' : 'attachment.files', result?.total ?? 0) }}</span>
        <ElPagination
          v-if="result && result.total > pageSize"
          :current-page="page"
          :page-size="pageSize"
          :pager-count="5"
          :total="result.total"
          layout="prev, pager, next"
          background
          @current-change="turn"
        />
      </div>
    </div>
    <template #footer>
      <div class="bottom">
        <div class="review" aria-live="polite">
          <span v-if="multiple" class="summary">{{
            $t('attachment.selected', {
              amount: limit == null ? picked.length : picked.length + ' / ' + remaining
            })
          }}</span>
          <span v-else-if="!picked.length">{{
            image ? $t('attachment.selectImage') : $t('attachment.selectFile')
          }}</span>
          <ElTag
            v-for="file in picked"
            :key="file.id"
            closable
            :title="file.display_name"
            @close="choose(file)"
            >{{ file.display_name }}</ElTag
          >
        </div>
        <div class="buttons"
          ><ElButton @click="visible = false">{{ $t('common.cancel') }}</ElButton>
          <ElButton
            type="primary"
            :loading="!!pending"
            :disabled="!picked.length"
            @click="confirm"
            >{{ $t('attachment.confirm') }}</ElButton
          ></div
        >
      </div>
    </template>
  </ElDialog>
</template>
<style scoped>
  .heading,
  .filters,
  .pager,
  .bottom,
  .review,
  .buttons,
  .rows .main {
    display: flex;
    align-items: center;
  }

  .heading {
    gap: 10px;
    font-size: 17px;
    font-weight: 600;
    color: var(--admin-gray-900);
  }

  .heading .el-icon,
  .summary {
    color: var(--admin-accent);
  }

  .heading span {
    font-size: 13px;
    font-weight: 400;
    color: var(--admin-gray-600);
  }

  .workspace {
    display: flex;
    flex-direction: column;
    gap: 15px;
  }

  .filters {
    gap: 12px;
  }

  .filters .el-radio-group {
    flex: none;
  }

  .dirs {
    flex: 0 1 155px;
  }

  .types {
    flex: 0 1 135px;
  }

  .search {
    flex: 1;
    min-width: 130px;
  }

  .scroll-area {
    height: clamp(130px, calc(100dvh - 300px), 396px);
    overflow: auto;
    overscroll-behavior: contain;
    scrollbar-width: thin;
  }

  .state {
    display: flex;
    gap: 8px;
    align-items: center;
    justify-content: center;
    height: 100%;
  }

  .scroll-area.photos {
    max-height: 368px;
  }

  .gallery {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
  }

  .option {
    position: relative;
    display: block;
    width: 100%;
    font-size: 14px;
    color: var(--admin-gray-700);
    text-align: left;
    cursor: pointer;
    transition:
      background 0.15s,
      box-shadow 0.15s;
  }

  .gallery .option {
    padding: 8px;
    border-radius: 9px;
    box-shadow: inset 0 0 0 1px var(--default-border);
  }

  .option:hover:enabled {
    background: var(--admin-gray-100);
  }

  .gallery .option:hover:enabled {
    box-shadow: inset 0 0 0 1px var(--admin-accent);
  }

  .option:focus-visible {
    outline: 2px solid var(--admin-accent);
    outline-offset: -2px;
  }

  .option:disabled {
    cursor: default;
    opacity: 0.63;
  }

  .option.active,
  .option.active:hover {
    background: var(--admin-accent-soft);
  }

  .gallery .active,
  .gallery .active:hover:enabled {
    box-shadow: inset 0 0 0 2px var(--admin-accent);
  }

  .gallery .art {
    width: 100%;
    height: 110px;
    background: var(--admin-gray-100);
  }

  .details {
    display: block;
    min-width: 0;
  }

  .gallery .details {
    padding: 7px 4px 2px;
  }

  .filename,
  .sub {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .filename {
    font-weight: 500;
    line-height: 21px;
    color: var(--admin-gray-900);
  }

  .sub {
    margin-top: 2px;
    font-size: 12px;
    line-height: 17px;
    color: var(--admin-gray-600);
  }

  .tick {
    display: grid;
    place-items: center;
    width: 17px;
    height: 17px;
    font-size: 13px;
    color: white;
    background: var(--default-box-color);
    border: 1px solid var(--admin-gray-400);
    border-radius: 4px;
  }

  .tick.radio {
    border-radius: 50%;
  }

  .active .tick {
    background: var(--admin-accent);
    border-color: var(--admin-accent);
  }

  .gallery .tick,
  .gallery .added {
    position: absolute;
    top: 13px;
    right: 13px;
    box-shadow: 0 1px 3px #15203920;
  }

  .added {
    justify-self: start;
    padding: 2px 4px;
    font-size: 11px;
    color: var(--admin-gray-700);
    background: var(--admin-gray-200);
    border-radius: 4px;
  }

  .file-line {
    display: grid;
    grid-template-columns: 57px 1fr 115px 85px 105px;
    align-items: center;
    padding: 9px 12px;
    border-bottom: 1px solid var(--default-border);
  }

  .columns {
    position: sticky;
    top: 0;
    z-index: 1;
    font-size: 13px;
    background: var(--admin-gray-100);
  }

  .rows .main {
    gap: 12px;
    min-width: 0;
    margin-right: 8px;
  }

  .rows .art {
    width: 38px;
    height: 38px;
  }

  .pager,
  .bottom {
    gap: 14px;
    justify-content: space-between;
  }

  .pager {
    height: 30px;
    font-size: 13px;
    color: var(--admin-gray-600);
    text-align: left;
  }

  .bottom {
    padding-top: 16px;
    border-top: 1px solid var(--default-border);
  }

  .review {
    flex: 1;
    gap: 7px;
    overflow-x: auto;
    font-size: 13px;
    color: var(--admin-gray-600);
    text-align: left;
    white-space: nowrap;
    scrollbar-width: thin;
  }

  .review .el-tag {
    flex: none;
    max-width: 190px;
  }

  .review :deep(.el-tag__content) {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .buttons {
    flex: none;
  }

  @media (width <= 760px) {
    .filters {
      flex-wrap: wrap;
      gap: 8px;
    }

    .dirs,
    .types {
      flex: auto;
      width: 32%;
      min-width: 100px;
    }

    .search {
      flex: auto;
      width: 48%;
    }

    .gallery {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }

    .file-line {
      grid-template-columns: 56px 1fr 85px;
      padding: 8px 0 8px 4px;
    }

    .time,
    .creator,
    .columns span:nth-child(n + 4) {
      display: none;
    }
  }

  @media (width <= 540px) {
    .workspace {
      gap: 12px;
    }

    .gallery {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
    }

    .gallery .art {
      height: 85px;
    }

    .filters .el-radio-group {
      width: auto;
    }

    .filters :deep(.el-radio-button__inner) {
      padding-inline: 10px;
    }

    .dirs {
      width: calc(100% - 170px);
      min-width: 94px;
    }

    .types {
      width: 34%;
    }

    .file-line {
      grid-template-columns: 47px 1fr 70px;
    }

    .size {
      font-size: 12px;
    }

    .rows .main {
      gap: 6px;
    }

    .rows .art {
      width: 28px;
      height: 32px;
    }

    .filename {
      font-size: 13px;
    }

    .bottom {
      flex-direction: column;
      gap: 10px;
      align-items: stretch;
      padding-top: 10px;
    }

    .buttons {
      justify-content: flex-end;
    }

    .review {
      min-height: 24px;
    }

    .scroll-area {
      height: clamp(105px, calc(100dvh - 345px), 390px);
    }
  }
</style>

<style>
  .el-dialog.attachment-dialog {
    padding: 22px 24px;
  }

  .el-dialog.attachment-dialog .el-dialog__header {
    padding-bottom: 0;
  }

  .el-dialog.attachment-dialog .el-dialog__headerbtn {
    top: 9px;
    right: 12px;
  }

  .el-dialog.attachment-dialog .el-dialog__footer {
    padding: 0;
  }

  @media (width <= 540px) {
    .el-dialog.attachment-dialog {
      padding: 15px;
    }

    .el-dialog.attachment-dialog .el-dialog__body {
      padding: 14px 0 !important;
    }

    .el-dialog.attachment-dialog .el-dialog__headerbtn {
      top: 3px;
      right: 6px;
    }
  }
</style>
