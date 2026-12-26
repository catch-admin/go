<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { ElFormItem, ElInput } from 'element-plus'
  import ImageUpload from '@/components/core/forms/image-upload/index.vue'
  import { useDefaultLogo } from '@/hooks/core/useDefaultLogo'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import defaultBackground from '@plugins/admin/web/pages/login/illustration.webp'
  import type { SystemSettings } from '../../api'

  const draft = defineModel<SystemSettings>({ required: true })
  const model = computed(() => draft.value.basic)
  const defaultLogo = useDefaultLogo()
  const images = computed(
    () =>
      [
        {
          key: 'logo',
          label: $t('system.basic.logo'),
          fallback: defaultLogo.value,
          fit: 'contain'
        },
        {
          key: 'favicon',
          label: $t('system.basic.icon'),
          fallback: import.meta.env.BASE_URL + 'favicon.ico',
          fit: 'contain'
        },
        {
          key: 'default_avatar',
          label: $t('system.basic.avatar'),
          fallback: defaultAvatar,
          shape: 'circle'
        },
        {
          key: 'login_background',
          label: $t('system.basic.background'),
          fallback: defaultBackground,
          fit: 'contain',
          width: 144
        }
      ] as const
  )
  const pattern = /^(\/[^/\\\s]|https:\/\/[^/\\\s])[^\\\s]*$/

  function uploaded(key: (typeof images.value)[number]['key'], url: string | null) {
    if (!url) return
    const image = new URL(url, location.origin)
    model.value[key] = image.origin === location.origin ? image.pathname : url
  }
</script>

<template>
  <div class="grid grid-cols-1 gap-x-6 sm:grid-cols-2">
    <ElFormItem
      :label="$t('system.basic.name')"
      prop="name"
      :rules="{ required: true, whitespace: true, message: $t('system.basic.enter_name') }"
    >
      <ElInput
        v-model.trim="model.name"
        :placeholder="$t('system.basic.enter_name')"
        :maxlength="64"
        show-word-limit
      />
    </ElFormItem>
    <ElFormItem :label="$t('system.basic.subtitle')" prop="login_subtitle">
      <ElInput
        v-model.trim="model.login_subtitle"
        :placeholder="$t('system.basic.subtitle_hint')"
        :maxlength="120"
        clearable
      />
    </ElFormItem>
    <ElFormItem
      v-for="{ key, label, ...options } in images"
      :key="key"
      :label="label"
      :prop="key"
      :rules="{ pattern, message: $t('system.basic.public_url') }"
    >
      <ImageUpload
        v-model="model[key]"
        mode="picture"
        :alt="label"
        v-bind="options"
        :previews="pattern.test(model[key]) ? { [model[key]]: { url: model[key] } } : undefined"
        @success="uploaded(key, $event.url)"
        @remove="model[key] = ''"
      />
    </ElFormItem>
  </div>
  <ElFormItem :label="$t('system.basic.reset_hint')" prop="recovery">
    <ElInput
      v-model.trim="model.recovery"
      :placeholder="$t('system.basic.reset_default')"
      :maxlength="255"
      clearable
    />
  </ElFormItem>
  <ElFormItem :label="$t('system.basic.copyright')" prop="copyright">
    <ElInput
      v-model.trim="model.copyright"
      :placeholder="'© ' + new Date().getFullYear() + ' ' + model.name"
      :maxlength="160"
      clearable
    />
  </ElFormItem>
  <ElFormItem :label="$t('system.basic.notice')" prop="announcement">
    <ElInput
      v-model="model.announcement"
      type="textarea"
      :rows="3"
      :placeholder="$t('system.basic.notice_hint')"
      :maxlength="500"
      show-word-limit
    />
  </ElFormItem>
</template>
