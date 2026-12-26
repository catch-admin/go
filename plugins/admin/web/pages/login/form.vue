<script setup lang="ts">
  import { capitalize, computed, onMounted, reactive, shallowRef, useTemplateRef } from 'vue'
  import { useI18n } from 'vue-i18n'
  import {
    ElButton,
    ElCheckbox,
    ElForm,
    ElFormItem,
    ElIcon,
    ElInput,
    ElPopover,
    type FormInstance,
    type FormRules
  } from 'element-plus'
  import { Hide, Key, Lock, User, View } from '@element-plus/icons-vue'
  import { formatDuration } from '@/utils/format'
  import { fetchLogin, fetchLoginCaptcha } from '@/api/auth'
  import AppConfig from '@/config'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import { useUserStore } from '@/store/modules/user'
  import { isHttpError, type ErrorResponse } from '@/utils/http/error'

  defineProps<{ centered: boolean }>()
  const emit = defineEmits<{ success: [] }>()
  const { t, locale } = useI18n({ useScope: 'global' })
  const user = useUserStore()
  const branding = AppConfig.systemInfo
  const formRef = useTemplateRef<FormInstance>('formRef')
  const codeInput = useTemplateRef<InstanceType<typeof ElInput>>('codeInput')
  const form = reactive({
    account: '',
    password: '',
    captcha: '',
    remember: false
  })
  const showPassword = shallowRef(false)
  const captchaEnabled = shallowRef<boolean>()
  const challenge = shallowRef<Api.Auth.LoginCaptcha>()
  const rememberLabel = computed(() => {
    const seconds = challenge.value?.remember_expire
    if (!seconds) return ''
    return t('admin.login.remember', {
      duration: formatDuration(seconds, locale.value)
    })
  })
  const accountHint = computed(() => {
    const methods = challenge.value?.methods
    if (!methods?.length) return capitalize(t('admin.auth.account'))
    return new Intl.ListFormat(locale.value, { type: 'disjunction' }).format(
      methods.map((method) => t(`admin.login.${method}`))
    )
  })
  const loadingCode = shallowRef(false)
  const failure = shallowRef('')
  const captchaError = computed(() => {
    if (!captchaEnabled.value) return ''
    return failure.value === 'incorrect' || failure.value === 'unavailable'
      ? t(`admin.login.${failure.value}`)
      : ''
  })
  const rules = computed<FormRules<typeof form>>(() => ({
    account: [
      {
        required: true,
        message: t('login.placeholder.username'),
        trigger: 'blur'
      }
    ],
    password: [
      {
        required: true,
        message: t('login.placeholder.password'),
        trigger: 'blur'
      }
    ],
    captcha: [{ required: true, message: t('admin.login.captcha_hint'), trigger: 'blur' }]
  }))

  onMounted(() => refreshCaptcha())

  function imageFailed() {
    challenge.value = undefined
    failure.value = 'unavailable'
  }

  async function refreshCaptcha(message = '') {
    if (loadingCode.value) return
    failure.value = message
    if (captchaEnabled.value === false) return
    loadingCode.value = true
    challenge.value = undefined
    form.captcha = ''
    formRef.value?.clearValidate('captcha')
    try {
      const data = await fetchLoginCaptcha()
      captchaEnabled.value = data.captcha
      if (!data.remember_expire) form.remember = false
      if (!data.captcha || data.image?.startsWith('data:image/png;base64,')) {
        Object.assign(AppConfig.systemInfo, data.branding)
        challenge.value = data
      } else imageFailed()
    } catch (error) {
      failure.value = isHttpError(error) && error.code === 429 ? 'limited' : 'unavailable'
    } finally {
      loadingCode.value = false
    }
  }

  function loginError(error: unknown) {
    if (!isHttpError(error)) return 'failed'
    if (error.code === 401) return 'invalid'
    if (error.code === 429) return 'limited'
    if (error.code === 422) {
      const fields = (error.data as ErrorResponse | undefined)?.data
      return fields && typeof fields === 'object' && 'captcha' in fields
        ? 'incorrect'
        : 'validation'
    }
    return 'failed'
  }

  const { saving, submit } = useFormSubmit(formRef, async () => {
    if (!challenge.value) return
    try {
      const response = await fetchLogin({ ...form })
      if (!response.token) return refreshCaptcha('failed')
      user.setToken(response.token)
      user.setLoginStatus(true)
    } catch (error) {
      const message = loginError(error)
      await refreshCaptcha(message)
      if (message === 'incorrect') codeInput.value?.focus()
      return
    }
    emit('success')
  })
</script>

<template>
  <ElForm
    class="sign-in"
    :class="{ 'with-labels': centered }"
    :label-position="centered ? 'top' : 'right'"
    :hide-required-asterisk="centered"
    ref="formRef"
    :model="form"
    :rules="rules"
    :validate-on-rule-change="false"
    @submit.prevent="submit()"
  >
    <ElFormItem
      prop="account"
      for="login-account"
      :label="centered ? capitalize(t('admin.auth.account')) : undefined"
    >
      <ElInput
        id="login-account"
        :prefix-icon="centered ? User : undefined"
        :aria-label="capitalize(t('admin.auth.account'))"
        v-model.trim="form.account"
        :placeholder="accountHint"
        name="username"
        :readonly="saving"
        autocomplete="username"
        autocapitalize="none"
        :spellcheck="false"
      />
    </ElFormItem>
    <ElFormItem
      prop="password"
      for="login-password"
      :label="centered ? capitalize(t('admin.auth.password')) : undefined"
    >
      <ElInput
        id="login-password"
        :prefix-icon="centered ? Lock : undefined"
        :aria-label="capitalize(t('admin.auth.password'))"
        v-model="form.password"
        :type="showPassword ? 'text' : 'password'"
        :placeholder="t('login.placeholder.password')"
        name="password"
        :readonly="saving"
        autocomplete="current-password"
      >
        <template #suffix>
          <button
            type="button"
            class="visibility"
            :aria-label="t(showPassword ? 'admin.login.hide' : 'admin.login.show')"
            @mousedown.prevent
            @click="showPassword = !showPassword"
          >
            <ElIcon><View v-if="showPassword" /><Hide v-else /></ElIcon>
          </button>
        </template>
      </ElInput>
    </ElFormItem>
    <ElFormItem
      v-if="captchaEnabled"
      prop="captcha"
      for="login-captcha"
      :label="centered ? capitalize(t('admin.auth.captcha')) : undefined"
      :error="captchaError"
    >
      <div class="captcha-row">
        <ElInput
          id="login-captcha"
          :prefix-icon="centered ? Key : undefined"
          :aria-label="capitalize(t('admin.auth.captcha'))"
          ref="codeInput"
          v-model.trim="form.captcha"
          :placeholder="t('admin.login.captcha_hint')"
          name="captcha"
          :inputmode="challenge?.captcha_type === 'digits' ? 'numeric' : 'text'"
          autocapitalize="characters"
          :spellcheck="false"
          autocomplete="off"
          :disabled="!challenge"
          :readonly="saving"
          @input="failure = ''"
        />
        <button
          type="button"
          class="captcha-image"
          :disabled="loadingCode || saving"
          :title="t('admin.login.refresh')"
          :aria-label="challenge || loadingCode ? t('admin.login.refresh') : t('admin.login.retry')"
          @click="refreshCaptcha()"
        >
          <img
            v-if="challenge"
            :src="challenge.image"
            :alt="capitalize(t('admin.auth.captcha'))"
            @error="imageFailed"
          />
          <span v-else-if="!loadingCode">{{ t('admin.login.retry') }}</span>
        </button>
      </div>
    </ElFormItem>

    <div class="options">
      <ElCheckbox v-if="rememberLabel" v-model="form.remember" :disabled="saving">
        {{ rememberLabel }}
      </ElCheckbox>
      <ElPopover
        trigger="click"
        placement="top-end"
        :width="220"
        :content="branding.recovery || t('admin.login.recovery')"
      >
        <template #reference>
          <button type="button" class="recovery">
            {{ t('login.forgetPwd') }}
          </button>
        </template>
      </ElPopover>
    </div>

    <p v-if="failure && !captchaError" class="failure" role="alert">
      {{ t(`admin.login.${failure}`) }}
      <ElButton v-if="captchaEnabled === undefined" link @click="refreshCaptcha()">
        {{ t('admin.login.retry') }}
      </ElButton>
    </p>
    <ElButton
      class="sign-in-button"
      type="primary"
      size="large"
      native-type="submit"
      :loading="saving"
      :disabled="!challenge"
    >
      {{ t('login.btnText') }}
    </ElButton>
  </ElForm>
</template>

<style scoped>
  .sign-in {
    --field-height: 46px;
  }

  .sign-in :deep(.el-form-item) {
    margin-bottom: 22px;
  }

  .sign-in :deep(.el-input) {
    --el-input-border-radius: 9px;
    --el-input-focus-border-color: var(--admin-accent);

    height: var(--field-height);
    font-size: 15px;
  }

  .sign-in :deep(.el-input__wrapper) {
    padding: 0 16px;
  }

  .sign-in :deep(.el-form-item__error) {
    padding-top: 5px;
  }

  .with-labels {
    --field-height: 44px;
  }

  .with-labels :deep(.el-form-item__label) {
    height: auto !important;
    margin-bottom: 7px;
    font-size: 14px;
    font-weight: 550;
    line-height: 20px !important;
    color: var(--admin-gray-900);
  }

  .with-labels :deep(.el-input__wrapper) {
    padding-inline: 13px;
  }

  .with-labels :deep(.el-input__prefix) {
    font-size: 17px;
    color: var(--admin-gray-500);
  }

  .options {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 22px;
  }

  .options .el-checkbox {
    --el-checkbox-font-weight: 400;

    height: auto;
    min-width: 0;
    white-space: normal;
  }

  .recovery {
    margin-left: auto;
    font-size: 14px;
    line-height: 21px;
    color: var(--admin-accent);
    cursor: pointer;
  }

  .recovery:hover {
    text-decoration: underline;
    text-underline-offset: 3px;
  }

  .visibility {
    display: grid;
    place-items: center;
    width: 36px;
    height: 100%;
    margin-right: -9px;
    font-size: 19px;
    cursor: pointer;
  }

  .visibility:hover {
    color: var(--admin-accent);
  }

  .captcha-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 116px;
    gap: 14px;
    width: 100%;
  }

  .captcha-image {
    height: var(--field-height);
    overflow: hidden;
    color: #485a94;
    cursor: pointer;
    background-color: #edf2ff;
    border-radius: 9px;
    transition: background-color 0.2s;
  }

  .captcha-image img {
    display: block;
    width: 100%;
    height: 100%;
  }

  .captcha-image:hover {
    background-color: #e1e9ff;
  }

  .failure {
    margin: -6px 0 12px;
    font-size: 14px;
    color: var(--el-color-danger);
  }

  .sign-in .sign-in-button {
    width: 100%;
    height: var(--field-height);
    margin-top: 8px;
    font-size: 16px;
    font-weight: 600;
    border-radius: 9px;
    transition:
      background-color 0.2s,
      box-shadow 0.2s;
  }

  .sign-in-button:enabled:hover {
    box-shadow: 0 5px 16px color-mix(in srgb, var(--admin-accent-fill) 20%, transparent);
  }

  .with-labels .sign-in-button {
    margin-top: 0;
  }

  @media (height < 640px) {
    .with-labels :deep(.el-form-item__label) {
      display: none;
    }
  }

  @media (width < 640px) {
    .sign-in :deep(.el-form-item__error) {
      position: static;
      width: 100%;
      line-height: 1.4;
    }

    .sign-in :deep(.el-form-item:has(.el-form-item__error)) {
      margin-bottom: 8px;
    }

    .options :deep(.el-checkbox__label),
    .recovery {
      font-size: 13px;
    }

    .sign-in :deep(.el-input) {
      font-size: 16px;
    }

    .captcha-row {
      grid-template-columns: minmax(0, 1fr) 108px;
      gap: 10px;
    }
  }

  @media (width < 380px) {
    .with-labels :deep(.el-input__wrapper) {
      padding-inline: 9px;
    }

    .with-labels .captcha-row {
      grid-template-columns: minmax(0, 1fr) 98px;
      gap: 8px;
    }
  }

  @media (height < 710px) {
    .sign-in {
      --field-height: 44px;
    }

    .sign-in :deep(.el-form-item) {
      margin-bottom: 21px;
    }
  }
</style>
