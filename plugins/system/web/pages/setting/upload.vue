<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, shallowRef } from 'vue'
  import {
    ElButton,
    ElFormItem,
    ElInputNumber,
    ElInputTag,
    ElMessage,
    ElRadioButton,
    ElRadioGroup,
    ElUpload,
    type UploadFile
  } from 'element-plus'
  import type { SystemSettings } from '../../api'
  import SizeLimit from './size-limit.vue'

  defineOptions({ inheritAttrs: false })
  const draft = defineModel<SystemSettings>({ required: true })
  const model = computed(() => draft.value.upload)
  const reading = shallowRef(false)
  const imageSizes = computed(
    () =>
      [
        { key: 'image_kb', label: $t('system.upload.image_limit') },
        { key: 'avatar_kb', label: $t('system.upload.avatar_limit') }
      ] as const
  )

  function chooseWatermark({ raw }: UploadFile) {
    if (!raw) return
    if (raw.type !== 'image/png' || raw.size > 32768) {
      return ElMessage.warning($t('system.upload.choose_png'))
    }
    const file = new FileReader()
    reading.value = true
    file.onload = () => {
      const url = String(file.result)
      const img = new Image()
      img.onload = () => {
        reading.value = false
        if (img.naturalWidth > 256 || img.naturalHeight > 256) {
          return ElMessage.warning($t('system.upload.watermark_size'))
        }
        model.value.watermark = url
      }
      img.onerror = () => {
        reading.value = false
        ElMessage.error($t('system.upload.invalid_png'))
      }
      img.src = url
    }
    file.onerror = () => {
      reading.value = false
      ElMessage.error($t('system.upload.read_failed'))
    }
    file.readAsDataURL(raw)
  }
</script>

<template>
  <ElFormItem
    :label="$t('system.upload.file_limit')"
    prop="file_kb"
    :rules="{ required: true, message: $t('system.upload.file_required') }"
  >
    <div class="limit-grid controls">
      <SizeLimit v-model="model.file_kb" :aria-label="$t('system.upload.file_limit')" />
      <ElRadioGroup v-model="model.file_kb" :aria-label="$t('system.upload.presets')">
        <ElRadioButton v-for="mb in [5, 10, 15]" :key="mb" :value="mb * 1024">
          {{ mb }} MB
        </ElRadioButton>
      </ElRadioGroup>
    </div>
  </ElFormItem>
  <ElFormItem
    :label="$t('system.upload.extensions')"
    prop="extensions"
    :rules="{ required: true, message: $t('system.upload.extension_required') }"
  >
    <ElInputTag
      v-model="model.extensions"
      :max="64"
      :maxlength="12"
      :placeholder="$t('system.upload.extension_example')"
    />
    <p class="hint">{{ $t('system.upload.extension_hint') }}</p>
  </ElFormItem>
  <ElFormItem
    :label="$t('system.upload.excel_days')"
    prop="excel_retention_days"
    :rules="{ required: true, message: $t('system.logging.retention_required') }"
  >
    <div class="limit-grid controls">
      <ElInputNumber
        v-model="model.excel_retention_days"
        :min="0"
        :max="3650"
        :precision="0"
        align="left"
        controls-position="right"
        class="number-input"
      />
      <span class="text-sm leading-5 text-g-600">{{ $t('system.upload.forever') }}</span>
    </div>
    <p class="hint">{{ $t('system.upload.cleanup') }}</p>
  </ElFormItem>
  <section aria-labelledby="upload-image-heading">
    <h2 id="upload-image-heading" class="mb-4 border-t border-g-300 pt-5 text-base font-semibold">{{
      $t('system.upload.images')
    }}</h2>
    <div class="limit-grid">
      <ElFormItem
        v-for="item in imageSizes"
        :key="item.key"
        :label="item.label"
        :prop="item.key"
        :rules="{
          type: 'number',
          required: true,
          min: 1,
          max: item.key === 'image_kb' ? model.file_kb : model.image_kb,
          message:
            item.key === 'image_kb'
              ? $t('system.upload.image_range')
              : $t('system.upload.avatar_range')
        }"
      >
        <SizeLimit v-model="model[item.key]" />
      </ElFormItem>
    </div>
    <ElFormItem
      :label="$t('system.upload.quality')"
      prop="jpeg_quality"
      :rules="{ required: true, message: $t('system.upload.quality_required') }"
    >
      <div class="limit-grid controls">
        <ElInputNumber
          v-model="model.jpeg_quality"
          :min="0"
          :max="100"
          :precision="0"
          align="left"
          controls-position="right"
          class="number-input"
        />
        <span class="text-sm leading-5 text-g-600">{{ $t('system.upload.quality_hint') }}</span>
      </div>
    </ElFormItem>
    <ElFormItem
      :label="$t('system.upload.formats')"
      prop="image_extensions"
      :rules="{ required: true, message: $t('system.upload.format_required') }"
    >
      <ElInputTag
        v-model="model.image_extensions"
        :max="64"
        :maxlength="12"
        :placeholder="$t('system.upload.format_hint')"
      />
      <p class="hint w-full">{{ $t('system.upload.avatar_hint') }}</p>
      <p
        v-if="model.image_extensions.some((ext) => !model.extensions.includes(ext))"
        class="w-full text-sm text-danger"
        >{{ $t('system.upload.extension_rule') }}</p
      >
    </ElFormItem>
    <ElFormItem :label="$t('system.upload.watermark')" prop="watermark">
      <div class="flex items-center gap-3">
        <img
          v-if="model.watermark"
          :src="model.watermark"
          class="size-12 rounded border border-g-300 object-contain"
          :alt="$t('system.upload.watermark')"
        />
        <ElUpload
          accept="image/png"
          :show-file-list="false"
          :auto-upload="false"
          :file-list="[]"
          :disabled="reading || undefined"
          @change="chooseWatermark"
        >
          <ElButton :loading="reading">{{
            model.watermark ? $t('system.upload.replace') : $t('system.upload.choose')
          }}</ElButton>
        </ElUpload>
        <ElButton v-if="model.watermark" link type="primary" @click="model.watermark = ''">{{
          $t('system.upload.remove')
        }}</ElButton>
      </div>
      <p class="hint w-full">{{ $t('system.upload.watermark_hint') }}</p>
    </ElFormItem>
  </section>
</template>

<style scoped>
  .limit-grid {
    display: grid;
    width: 100%;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 216px), 1fr));
    column-gap: 16px;
    align-items: start;
  }
  .controls {
    align-items: center;
    row-gap: 10px;
  }
  .limit-grid .number-input {
    width: 100%;
  }
</style>
