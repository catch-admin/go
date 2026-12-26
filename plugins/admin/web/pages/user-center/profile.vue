<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive, shallowRef, useId, useTemplateRef, watch } from 'vue'
  import { useObjectUrl } from '@vueuse/core'
  import { ElButton, ElCard, ElMessage, ElUpload, type UploadFile } from 'element-plus'
  import { editorFormProps } from '@/components/core/forms/admin-form/editor'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import AdminForm, { type FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AppConfig from '@/config'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import { textField } from '@/utils/form/fields'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { loginPolicy } from '../../components/formFields'
  import { updateProfile, type UserProfile } from '../../api'

  const props = defineProps<{ profile: UserProfile }>()
  const emit = defineEmits<{ saved: [profile: UserProfile] }>()
  const formId = useId()
  const form = useTemplateRef<InstanceType<typeof AdminForm>>('form')
  const fields = reactive({ username: '', email: '', mobile: '' })
  const config = useSystemConfigStore()
  const login = computed(() => loginPolicy(config.login?.methods, fields))
  const avatar = shallowRef<File>()
  const preview = useObjectUrl(avatar)
  const removeAvatar = shallowRef(false)
  const items = computed<FormItem[]>(() => [
    textField('username', $t('admin.login.username'), $t('admin.account.enter_username'), 255, {
      autocomplete: 'username'
    }),
    {
      ...textField('email', $t('admin.login.email'), $t('admin.account.enter_email'), 255, {
        autocomplete: 'email',
        clearable: true
      }),
      span: 12
    },
    {
      ...textField('mobile', $t('admin.login.mobile'), $t('admin.account.enter_mobile'), 11, {
        type: 'tel',
        autocomplete: 'tel',
        clearable: true
      }),
      span: 12
    }
  ])

  watch(
    () => props.profile,
    (profile) => {
      fields.username = profile.username
      fields.email = profile.email || ''
      fields.mobile = profile.mobile || ''
      avatar.value = undefined
      removeAvatar.value = false
      form.value?.clearValidate()
    },
    { immediate: true }
  )

  const avatarTypes = computed(
    () =>
      config.upload?.image_extensions.map((ext) =>
        ext === 'jpg' ? 'image/jpeg' : 'image/' + ext
      ) ?? []
  )
  const avatarLimit = computed(() => {
    if (!config.upload) return ''
    const kb = config.upload.avatar_kb
    return kb % 1024 === 0 ? kb / 1024 + ' MB' : kb + ' KB'
  })

  function chooseAvatar({ raw }: UploadFile) {
    if (!raw || !config.upload) return
    if (!raw.size) return ElMessage.warning($t('admin.profile.empty_avatar'))
    if (raw.size > config.upload.avatar_kb * 1024)
      return ElMessage.warning($t('admin.profile.avatar_size', { limit: avatarLimit.value }))
    if (!avatarTypes.value.includes(raw.type)) {
      return ElMessage.warning(
        $t('admin.profile.formats', {
          formats: config.upload.image_extensions.join($t('admin.common.separator')).toUpperCase()
        })
      )
    }
    avatar.value = raw
    removeAvatar.value = false
  }

  function resetAvatar() {
    avatar.value = undefined
    removeAvatar.value = true
  }

  const { saving, submit: save } = useFormSubmit(form, async () => {
    if (avatar.value && !config.upload) {
      ElMessage.warning($t('admin.profile.upload_error'))
      return
    }
    const saved = await updateProfile({
      username: fields.username,
      email: fields.email || null,
      mobile: fields.mobile || null,
      avatar: avatar.value,
      remove_avatar: removeAvatar.value
    })
    emit('saved', saved)
    ElMessage.success($t('admin.profile.saved'))
  })
</script>

<template>
  <ElCard shadow="never">
    <template #header>
      <h3 class="font-semibold">{{ $t('admin.profile.settings') }}</h3>
      <p class="mt-1 text-sm text-g-600">{{ login.hint }}</p>
    </template>
    <div class="mb-6 flex flex-col items-center gap-3">
      <ElUpload
        class="avatar-picker"
        :accept="avatarTypes.join(',')"
        :auto-upload="false"
        :show-file-list="false"
        :file-list="[]"
        :disabled="saving || !config.upload"
        @change="chooseAvatar"
      >
        <span class="group relative block size-22" :title="$t('admin.profile.change')">
          <img
            class="size-full rounded-full object-cover transition-opacity group-hover:opacity-80"
            :src="
              preview ||
              (!removeAvatar && profile.avatar) ||
              AppConfig.systemInfo.default_avatar ||
              defaultAvatar
            "
            :alt="$t('admin.profile.upload')"
          />
          <span
            class="camera flex-cc absolute right-0 bottom-0 size-7 rounded-full bg-theme text-white"
          >
            <SvgIcon icon="ri:camera-line" class="text-base" />
          </span>
        </span>
      </ElUpload>
      <div class="flex items-center gap-2 text-xs text-g-600">
        <span v-if="config.upload">{{
          $t('admin.profile.change_hint', { limit: avatarLimit })
        }}</span>
        <span v-else>{{ $t('admin.profile.upload_error') }}</span>
        <ElButton
          v-if="!removeAvatar && (avatar || profile.avatar)"
          link
          type="primary"
          size="small"
          :disabled="saving"
          @click="resetAvatar"
        >
          {{ $t('admin.profile.reset') }}
        </ElButton>
      </div>
    </div>
    <AdminForm
      ref="form"
      v-bind="editorFormProps"
      :form-id="formId"
      :model-value="fields"
      :items="items"
      :rules="login.rules"
      :disabled="saving"
      @submit="save"
    />
    <div class="mt-2 flex justify-end">
      <ElButton type="primary" :loading="saving" native-type="submit" :form="formId" v-ripple>{{
        $t('admin.profile.save')
      }}</ElButton>
    </div>
  </ElCard>
</template>

<style scoped>
  .avatar-picker :deep(.el-upload) {
    padding: 4px;
    border: 2px solid color-mix(in srgb, var(--theme-color) 45%, var(--el-card-bg-color));
    border-radius: 50%;
    transition: border-color 0.2s;
  }

  .avatar-picker :deep(.el-upload:is(:hover, :focus-visible)) {
    border-color: var(--theme-color);
  }

  .camera {
    border: 2px solid var(--el-card-bg-color);
  }
</style>
