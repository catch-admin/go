<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, onDeactivated, reactive, useId, useTemplateRef } from 'vue'
  import { ElButton, ElCard, ElInput, ElMessage, type FormRules } from 'element-plus'
  import { editorFormProps } from '@/components/core/forms/admin-form/editor'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import AdminForm, { type FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { useUserStore } from '@/store/modules/user'
  import { useSystemConfigStore } from '@/store/modules/systemConfig'
  import { maxPasswordBytes, newPasswordField, passwordPolicy } from '../../components/formFields'
  import { changePassword } from '../../api'

  const user = useUserStore()
  const config = useSystemConfigStore()
  const policy = computed(() => passwordPolicy(config.security))
  const formId = useId()
  const formRef = useTemplateRef<InstanceType<typeof AdminForm>>('formRef')
  const form = reactive({ current_password: '', password: '', password_confirmation: '' })
  const items = computed<FormItem[]>(() => [
    { key: 'current_password', label: $t('admin.password.current') },
    {
      ...newPasswordField('password', $t('admin.password.new'), $t('admin.password.enter_new')),
      span: 12
    },
    {
      ...newPasswordField(
        'password_confirmation',
        $t('admin.password.confirm'),
        $t('admin.password.repeat')
      ),
      span: 12
    }
  ])
  const rules = computed<FormRules<typeof form>>(() => ({
    current_password: [
      { required: true, message: $t('admin.password.enter_current'), trigger: 'blur' },
      maxPasswordBytes
    ],
    password: [
      { required: true, message: $t('admin.password.enter_new'), trigger: 'blur' },
      policy.value.rule,
      maxPasswordBytes
    ],
    password_confirmation: [
      { required: true, message: $t('admin.password.repeat'), trigger: 'blur' },
      {
        trigger: 'blur',
        validator: (_rule, value: string, done) => {
          if (value !== form.password) return done(new Error($t('admin.password.mismatch')))
          done()
        }
      }
    ]
  }))

  onDeactivated(() => formRef.value?.resetFields())

  const { saving, submit: save } = useFormSubmit(formRef, async () => {
    await changePassword({ ...form })
    formRef.value?.resetFields()
    ElMessage.success($t('admin.password.updated'))
    user.logOut()
  })
</script>

<template>
  <ElCard shadow="never">
    <template #header>
      <h3 class="font-semibold">{{ $t('admin.password.change') }}</h3>
      <p class="mt-1 text-sm text-g-600">{{ $t('admin.password.after_change') }}</p>
    </template>
    <div class="password-form">
      <div class="password-layout grid items-start gap-x-6">
        <AdminForm
          ref="formRef"
          v-bind="editorFormProps"
          :form-id="formId"
          :model-value="form"
          :items="items"
          :rules="rules"
          :disabled="saving"
          @submit="save"
        >
          <template #current_password>
            <input
              type="text"
              name="username"
              autocomplete="username"
              :value="user.info.username"
              hidden
            />
            <ElInput
              v-model="form.current_password"
              name="current_password"
              type="password"
              autocomplete="current-password"
              :placeholder="$t('admin.password.enter_current')"
              show-password
            />
          </template>
        </AdminForm>
        <aside class="rounded-lg bg-g-100 p-4 text-sm text-g-700 dark:bg-active-color">
          <h4 class="font-medium text-g-900">{{ $t('admin.password.advice') }}</h4>
          <ul class="mt-2 list-disc space-y-1 pl-4 leading-6">
            <li>{{ policy.hint }}</li>
            <li>{{ $t('admin.password.mix') }}</li>
            <li>{{ $t('admin.password.unique') }}</li>
          </ul>
        </aside>
      </div>
      <div class="mt-5 flex justify-end">
        <ElButton type="primary" native-type="submit" :form="formId" v-ripple :loading="saving">{{
          $t('admin.password.submit')
        }}</ElButton>
      </div>
    </div>
  </ElCard>
</template>

<style scoped>
  .password-form {
    container-type: inline-size;
  }

  @container (min-width: 740px) {
    .password-layout {
      grid-template-columns: minmax(0, 2fr) minmax(250px, 1fr);
    }
  }
</style>
