<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, ref, watchEffect } from 'vue'
  import { ElButton, ElIcon, ElProgress } from 'element-plus'
  import { CircleCheckFilled, Close } from '@element-plus/icons-vue'
  import { useUpload } from '@/components/core/forms/file-upload/useUpload'

  export interface UploadBatch {
    id: number
    image: boolean
    files: File[]
    folderId: number
    folderName: string
    busy: boolean
    done: number
    total: number
  }

  const { batch, canRetry } = defineProps<{ batch: UploadBatch; canRetry: boolean }>()
  const folderName = computed(() => batch.folderName || $t('system.folder.root'))
  const emit = defineEmits<{ change: [status: Pick<UploadBatch, 'busy' | 'done' | 'total'>] }>()
  const { entries, add, remove, retry } = useUpload(
    { multiple: true, folderId: batch.folderId, image: batch.image },
    ref(),
    () => {}
  )
  batch.files.forEach(add)
  watchEffect(() => {
    emit('change', {
      busy: entries.value.some((entry) => entry.file && !entry.error),
      done: entries.value.filter((entry) => entry.path).length,
      total: entries.value.length
    })
  })
</script>

<template>
  <div v-for="(entry, i) in entries" :key="i" class="flex-c gap-3 px-4 py-3">
    <div class="min-w-0 flex-1">
      <p class="truncate" :title="entry.name">{{ entry.name }}</p>
      <p class="truncate text-xs text-g-500" :title="folderName">{{ folderName }}</p>
      <p v-if="entry.error" class="text-xs break-words text-danger">{{ entry.error }}</p>
      <ElProgress v-else-if="entry.request" :percentage="entry.progress" :stroke-width="4" />
    </div>
    <ElIcon v-if="entry.path" class="text-success"><CircleCheckFilled /></ElIcon>
    <template v-else>
      <ElButton v-if="entry.error" link type="primary" :disabled="!canRetry" @click="retry(entry)">
        {{ $t('system.ui.retry') }}
      </ElButton>
      <span v-else-if="!entry.request" class="text-xs text-g-500">{{
        $t('system.file.queued')
      }}</span>
      <ElButton
        link
        :icon="Close"
        :aria-label="$t('system.file.cancel_upload')"
        @click="remove(entry)"
      />
    </template>
  </div>
</template>
