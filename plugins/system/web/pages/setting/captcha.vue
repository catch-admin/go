<script setup lang="ts">
  import { ref, watchEffect } from 'vue'
  import {
    ElCheckbox,
    ElCheckboxGroup,
    ElColorPicker,
    ElFormItem,
    ElInputNumber,
    ElOption,
    ElRadioButton,
    ElRadioGroup,
    ElSelect,
    ElSwitch
  } from 'element-plus'
  import type { CaptchaSettings } from '../../api'
  import CaptchaPreview from './captcha-preview.vue'

  const model = defineModel<CaptchaSettings>({ required: true })
  const colors = ['#EDF2FF', '#FFFFFF', '#F2F4F7', '#EBF8F2', '#FFF4E0', '#F6EFFF']
  const lastColor = ref(colors[0])

  watchEffect(() => {
    if (model.value.background !== 'random') {
      lastColor.value = model.value.background
    }
  })
</script>

<template>
  <section class="captcha-settings mb-6 py-5" aria-labelledby="captcha-settings-heading">
    <header class="flex flex-wrap items-center gap-3">
      <div class="flex items-center gap-3">
        <h2 id="captcha-settings-heading" class="text-base font-semibold">{{
          $t('system.captcha.settings')
        }}</h2>
        <ElSwitch v-model="model.enabled" :aria-label="$t('system.captcha.login')" />
      </div>
      <div v-if="model.enabled" class="ml-auto flex items-center gap-3">
        <span class="preview-tip text-sm text-g-600">{{ $t('system.captcha.change') }}</span>
        <CaptchaPreview :options="model" :title="$t('system.captcha.change')" />
      </div>
      <span v-else class="text-sm text-g-600">{{ $t('system.captcha.limit') }}</span>
    </header>
    <div v-if="model.enabled" class="captcha-fields grid mt-4 gap-x-8 gap-y-4">
      <ElFormItem :label="$t('system.captcha.type')" prop="captcha_settings.type">
        <template #label="{ label }">
          {{ label }}
          <span v-if="model.type !== 'digits'" class="ml-2 text-xs font-normal text-g-600">
            {{ $t('system.captcha.case') }}
          </span>
        </template>
        <ElRadioGroup v-model="model.type" class="w-full">
          <ElRadioButton value="digits">{{ $t('system.captcha.numeric') }}</ElRadioButton>
          <ElRadioButton value="letters">{{ $t('system.captcha.letters') }}</ElRadioButton>
          <ElRadioButton value="mixed">{{ $t('system.captcha.mixed') }}</ElRadioButton>
        </ElRadioGroup>
      </ElFormItem>
      <ElFormItem :label="$t('system.captcha.length')" prop="captcha_settings.length">
        <ElRadioGroup v-model="model.length" class="w-full">
          <ElRadioButton v-for="n in [4, 5, 6]" :key="n" :value="n">{{
            $t('system.captcha.characters', n)
          }}</ElRadioButton>
        </ElRadioGroup>
      </ElFormItem>
      <ElFormItem :label="$t('system.captcha.lines')" prop="captcha_settings.lines">
        <ElCheckboxGroup v-model="model.lines" class="w-full">
          <ElCheckbox value="slim">{{ $t('system.captcha.thin') }}</ElCheckbox>
          <ElCheckbox value="sine">{{ $t('system.captcha.waves') }}</ElCheckbox>
          <ElCheckbox value="hollow">{{ $t('system.captcha.outline') }}</ElCheckbox>
        </ElCheckboxGroup>
      </ElFormItem>
      <ElFormItem :label="$t('system.captcha.background')" prop="captcha_settings.background">
        <div class="grid w-full grid-cols-2 items-center gap-4">
          <div class="flex items-center gap-3">
            <ElColorPicker
              :model-value="model.background === 'random' ? null : model.background"
              :predefine="colors"
              color-format="hex"
              :aria-label="$t('system.captcha.pick_color')"
              @change="(color) => (model.background = color || 'random')"
            />
            <span v-if="model.background !== 'random'" class="font-mono">{{
              model.background
            }}</span>
          </div>
          <ElCheckbox
            :model-value="model.background === 'random'"
            @change="(random) => (model.background = random ? 'random' : lastColor)"
            >{{ $t('system.captcha.random') }}</ElCheckbox
          >
        </div>
      </ElFormItem>
      <ElFormItem :label="$t('system.captcha.font')" prop="captcha_settings.font">
        <ElSelect v-model="model.font" :aria-label="$t('system.captcha.font_label')">
          <ElOption :label="$t('system.captcha.sans')" value="sans" />
          <ElOption :label="$t('system.captcha.handwriting')" value="hand" />
          <ElOption :label="$t('system.captcha.bold')" value="bold" />
        </ElSelect>
      </ElFormItem>
      <div class="grid grid-cols-2 gap-4">
        <ElFormItem
          :label="$t('system.captcha.noise')"
          prop="captcha_settings.noise"
          :rules="{ required: true, message: $t('system.captcha.enter_noise') }"
        >
          <ElInputNumber
            v-model="model.noise"
            :min="0"
            :max="20"
            :precision="0"
            :value-on-clear="0"
            controls-position="right"
          />
        </ElFormItem>
        <ElFormItem
          :label="$t('system.captcha.expiry')"
          prop="captcha_settings.expire"
          :rules="{ required: true, message: $t('system.captcha.enter_expiry') }"
        >
          <ElInputNumber
            v-model="model.expire"
            :min="30"
            :max="600"
            :precision="0"
            :value-on-clear="120"
            controls-position="right"
          />
        </ElFormItem>
      </div>
    </div>
  </section>
</template>

<style scoped>
  .captcha-settings {
    border-block: 1px solid var(--el-border-color-lighter);
  }

  .captcha-fields {
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
  }

  .captcha-settings .captcha-fields :deep(.el-form-item) {
    margin-bottom: 0;
  }

  .captcha-fields :deep(.el-radio-button) {
    flex: 1;
  }

  .captcha-fields :deep(.el-radio-button__inner) {
    width: 100%;
    padding-inline: 4px !important;
  }

  .captcha-fields :deep(.el-checkbox-group) {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
  }

  .captcha-fields :deep(.el-checkbox) {
    margin-right: 0;
  }

  @container (max-width: 420px) {
    .preview-tip {
      display: none;
    }

    .captcha-preview {
      max-width: 37cqi;
    }
  }
</style>
