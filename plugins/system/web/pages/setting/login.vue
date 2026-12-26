<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, useTemplateRef, watch } from 'vue'
  import {
    type FormItemInstance,
    ElCheckboxGroup,
    ElCheckbox,
    ElFormItem,
    ElInputNumber,
    ElSwitch,
    ElRadioButton,
    ElRadioGroup
  } from 'element-plus'
  import { formatDuration } from '@/utils/format'
  import type { SystemSettings } from '../../api'
  import { loginLabels } from '@plugins/admin/web/components/formFields'
  import CaptchaSettings from './captcha.vue'

  const draft = defineModel<SystemSettings>({ required: true })
  const model = computed(() => draft.value.login)
  const rememberItem = useTemplateRef<FormItemInstance>('rememberItem')

  const rememberConflict = computed(() => {
    const { expire, remember_expire } = model.value
    return remember_expire > 0 && remember_expire <= expire
  })

  const rememberRules = computed(() => [
    { required: true, message: $t('system.login.remember_required') },
    {
      type: 'number' as const,
      min: model.value.remember_expire === 0 ? 0 : model.value.expire + 1,
      message: $t('system.login.remember_range')
    }
  ])

  watch(
    () => model.value.expire,
    () => {
      void rememberItem.value?.validate('change').catch(() => false)
    },
    { flush: 'post' }
  )
</script>

<template>
  <ElFormItem :label="$t('system.login.methods')" prop="methods">
    <ElCheckboxGroup v-model="model.methods" :min="1">
      <ElCheckbox v-for="(label, key) in loginLabels" :key="key" :value="key">
        {{ label }}
      </ElCheckbox>
    </ElCheckboxGroup>
    <p v-if="!model.methods.includes('username')" class="hint w-full">
      {{ $t('system.login.methods_hint') }}
    </p>
  </ElFormItem>
  <CaptchaSettings v-model="model.captcha_settings" />
  <ElFormItem
    :label="$t('system.login.limit')"
    prop="login_limit"
    :rules="{ required: true, message: $t('system.login.limit_required') }"
  >
    <ElInputNumber
      v-model="model.login_limit"
      :min="1"
      :max="1000"
      :precision="0"
      controls-position="right"
    />
    <p class="hint w-full">{{ $t('system.login.limit_hint') }}</p>
  </ElFormItem>
  <ElFormItem
    prop="expire"
    :label="$t('system.login.expiry')"
    :rules="{ required: true, message: $t('system.login.expiry_required') }"
  >
    <div class="flex w-full flex-wrap items-center gap-3">
      <ElInputNumber
        v-model="model.expire"
        :min="60"
        :max="2592000"
        :precision="0"
        controls-position="right"
      />
      <ElRadioGroup
        :model-value="model.expire"
        :aria-label="$t('system.login.presets')"
        @change="(value) => (model.expire = Number(value))"
      >
        <ElRadioButton v-for="hours in [1, 8, 24, 168]" :key="hours" :value="hours * 3600">{{
          hours < 24 ? $t('system.login.hours', hours) : $t('system.login.days', hours / 24)
        }}</ElRadioButton>
      </ElRadioGroup>
    </div>
    <p class="hint">
      {{
        model.expire
          ? $t('system.login.expiry_hint', { duration: formatDuration(model.expire, $i18n.locale) })
          : $t('system.login.new_only')
      }}
    </p>
  </ElFormItem>
  <ElFormItem
    ref="rememberItem"
    :label="$t('system.login.remember')"
    prop="remember_expire"
    :rules="rememberRules"
  >
    <div class="flex w-full flex-wrap items-center gap-3">
      <ElInputNumber
        v-model="model.remember_expire"
        :min="0"
        :max="2592000"
        :precision="0"
        controls-position="right"
      />
      <ElRadioGroup
        :model-value="rememberConflict ? undefined : model.remember_expire"
        :aria-label="$t('system.login.remember_presets')"
        @change="(value) => (model.remember_expire = Number(value))"
      >
        <ElRadioButton :value="0">{{ $t('system.login.off') }}</ElRadioButton>
        <ElRadioButton
          v-for="days in [7, 14, 30]"
          :key="days"
          :value="days * 86400"
          :disabled="days * 86400 <= model.expire || undefined"
          >{{ $t('system.login.days', days) }}</ElRadioButton
        >
      </ElRadioGroup>
    </div>
    <p v-if="!rememberConflict" class="hint">
      {{
        model.remember_expire
          ? $t('system.login.remember_hint', {
              duration: formatDuration(model.remember_expire, $i18n.locale)
            })
          : $t('system.login.remember_off')
      }}
    </p>
  </ElFormItem>
  <ElFormItem :label="$t('system.login.single')" prop="single_session">
    <ElSwitch v-model="model.single_session" :aria-label="$t('system.login.single')" />
    <span class="ml-3 text-sm text-g-600">{{ $t('system.login.single_hint') }}</span>
  </ElFormItem>
</template>
