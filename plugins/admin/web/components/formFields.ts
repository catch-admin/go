import i18n, { $t } from '@/locales'
import type { FormItemRule, FormRules } from 'element-plus'
import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
import { textField } from '@/utils/form/fields'

export const statusOptions = [
  {
    value: 1,
    get label() {
      return $t('admin.common.status_on')
    }
  },
  {
    value: 2,
    get label() {
      return $t('admin.common.status_off')
    }
  }
]

export const statusSearchField = {
  key: 'status',
  type: 'select' as const,
  get label() {
    return $t('admin.common.status')
  },
  props: {
    get placeholder() {
      return $t('admin.common.all_status')
    },
    clearable: true,
    options: statusOptions
  }
}

export const statusField: FormItem = {
  key: 'status',
  get label() {
    return $t('admin.common.status')
  },
  type: 'radiogroup',
  props: { options: statusOptions }
}

export function descriptionField(label: string, rows = 3) {
  return textField('description', label, $t('admin.common.optional'), 1000, {
    type: 'textarea',
    rows,
    showWordLimit: true
  })
}

export const accountRules = {
  username: [
    {
      required: true,
      whitespace: true,
      get message() {
        return $t('admin.account.enter_username')
      },
      trigger: 'blur'
    }
  ],
  email: [
    {
      type: 'email',
      get message() {
        return $t('admin.account.valid_email')
      },
      trigger: 'blur'
    }
  ],
  mobile: [
    {
      pattern: /^1\d{10}$/,
      get message() {
        return $t('admin.account.valid_mobile')
      },
      trigger: 'blur'
    }
  ]
} satisfies FormRules

export const loginLabels: Record<string, string> = {
  get username() {
    return $t('admin.login.username')
  },
  get email() {
    return $t('admin.login.email')
  },
  get mobile() {
    return $t('admin.login.mobile')
  }
}

export function loginPolicy(methods: string[] = [], fields: { status?: number; mobile: string }) {
  const names = new Intl.ListFormat(i18n.global.locale.value, { type: 'disjunction' }).format(
    methods.map((method) => loginLabels[method] ?? method)
  )
  const required = fields.status !== 2 && !methods.includes('username')
  const email = required && methods.includes('email')
  const mobile = required && methods.includes('mobile')
  const either = email && mobile
  const rules = {
    username: accountRules.username,
    email: [...accountRules.email] as FormItemRule[],
    mobile: [...accountRules.mobile] as FormItemRule[]
  }
  if (either) {
    rules.email.push({
      trigger: 'submit',
      validator: (_rule, value, done) => {
        if (!value && !fields.mobile) return done(new Error($t('admin.account.contact_required')))
        done()
      }
    })
  } else if (email) {
    rules.email.unshift({
      required: true,
      message: $t('admin.account.login_email'),
      trigger: 'blur'
    })
  } else if (mobile) {
    rules.mobile.unshift({
      required: true,
      message: $t('admin.account.login_mobile'),
      trigger: 'blur'
    })
  }
  return {
    rules,
    hint: names ? $t('admin.account.sign_in_with', { methods: names }) : '',
    emailHint: either
      ? $t('admin.account.contact_hint')
      : email
        ? $t('admin.account.login_email')
        : $t('admin.common.optional'),
    mobileHint: either
      ? $t('admin.account.contact_hint')
      : mobile
        ? $t('admin.account.login_mobile')
        : $t('admin.account.mobile_hint')
  }
}

export function newPasswordField(
  key: 'password' | 'password_confirmation',
  label: string,
  placeholder: string
): FormItem {
  return {
    key,
    label,
    type: 'input',
    props: {
      name: key,
      type: 'password',
      autocomplete: 'new-password',
      showPassword: true,
      placeholder
    }
  }
}

export const maxPasswordBytes: FormItemRule = {
  trigger: 'blur',
  validator: (_rule, value: string, done) => {
    if (new TextEncoder().encode(value).length > 72)
      return done(new Error($t('admin.password.limit')))
    done()
  }
}

export function passwordPolicy(policy?: Api.Auth.PasswordPolicy) {
  const min = policy?.min_length ?? 8
  const required = [
    {
      enabled: policy?.require_uppercase,
      pattern: /\p{Lu}/u,
      label: $t('admin.password.uppercase')
    },
    {
      enabled: policy?.require_lowercase,
      pattern: /\p{Ll}/u,
      label: $t('admin.password.lowercase')
    },
    { enabled: policy?.require_digit, pattern: /\p{Nd}/u, label: $t('admin.password.number') },
    {
      enabled: policy?.require_symbol,
      pattern: /[\p{P}\p{S}]/u,
      label: $t('admin.password.special')
    }
  ].filter((item) => item.enabled)
  const labels = required.map((item) => item.label).join($t('admin.common.separator'))
  const rule: FormItemRule = {
    trigger: 'blur',
    validator: (_rule, value: string, done) => {
      if (!value) return done()
      if (Array.from(value).length < min)
        return done(new Error($t('admin.password.minimum', { min })))
      const missing = required.find((item) => !item.pattern.test(value))
      if (missing)
        return done(new Error($t('admin.password.missing', { requirement: missing.label })))
      done()
    }
  }
  return {
    rule,
    hint: labels
      ? $t('admin.password.hint_required', { min, requirements: labels })
      : $t('admin.password.hint', { min })
  }
}
