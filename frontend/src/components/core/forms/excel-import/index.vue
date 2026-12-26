<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef } from 'vue'
  import { ElButton, ElDialog, ElMessage, ElUpload, type UploadUserFile } from 'element-plus'
  import { Upload } from '@element-plus/icons-vue'
  import FileSaver from 'file-saver'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { downloadTemplate, excelFileError, importExcel } from '@/api/excel'
  import { missingUploadConfig } from '@/utils/upload'
  import { useRowAction } from '@/hooks/core/useRowAction'

  defineOptions({ name: 'ExcelImport' })
  const { resource, name } = defineProps<{ resource: string; name: string }>()
  const { run, pending, isPending } = useRowAction<string>()
  const config = useSystemConfigStore()
  const enabled = computed(() => config.upload?.extensions.includes('xlsx'))
  const visible = shallowRef(false)
  const files = shallowRef<UploadUserFile[]>([])

  function getTemplate() {
    return run('template', {
      request: () => downloadTemplate(resource),
      onSuccess: (blob) => FileSaver.saveAs(blob, $t('excel.template', { name }))
    })
  }

  function submitImport() {
    const file = files.value[0]?.raw
    if (!file) return
    const error = excelFileError(file, config.upload)
    if (error) return ElMessage.warning(error)
    return run('import', {
      request: () => importExcel(resource, file),
      onSuccess: ({ task_id }) => {
        ElMessage.success($t('excel.importQueued', { name, id: task_id }))
        visible.value = false
      }
    })
  }
</script>

<template>
  <ElButton :icon="Upload" @click="visible = true"
    ><slot>{{ $t('excel.import') }}</slot></ElButton
  >
  <ElDialog
    v-model="visible"
    :title="$t('excel.importTitle', { name })"
    width="min(480px,94vw)"
    append-to-body
    :close-on-click-modal="false"
    :close-on-press-escape="!pending"
    :show-close="!pending"
    @closed="files = []"
  >
    <div class="mb-4 flex items-center justify-between">
      {{ $t('excel.help') }}
      <ElButton link type="primary" :loading="isPending('template')" @click="getTemplate">{{
        $t('excel.downloadTemplate')
      }}</ElButton>
    </div>
    <p v-if="!config.upload" class="text-sm text-g-600">{{ missingUploadConfig() }}</p>
    <p v-else-if="!enabled" class="text-sm text-g-600">{{ $t('excel.contactAdmin') }}</p>
    <ElUpload
      v-else
      v-model:file-list="files"
      drag
      accept=".xlsx"
      :auto-upload="false"
      :limit="1"
      :disabled="pending"
      @exceed="ElMessage.warning($t('excel.removeFirst'))"
    >
      {{ $t('excel.pick', { max: config.upload.file_kb }) }}
    </ElUpload>
    <template #footer>
      <ElButton :disabled="pending" @click="visible = false">{{ $t('common.cancel') }}</ElButton>
      <ElButton
        type="primary"
        :disabled="!files.length || pending || !enabled"
        :loading="isPending('import')"
        @click="submitImport"
        >{{ $t('excel.submit') }}</ElButton
      >
    </template>
  </ElDialog>
</template>
