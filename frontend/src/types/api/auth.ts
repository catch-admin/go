import type { NavigationMenu } from '@/types/menu'
import type { SystemConfig } from './system'

export interface LoginCaptcha {
  branding: SystemConfig['basic'] & {
    announcement: string
    copyright: string
    login_background: string
    login_subtitle: string
    recovery: string
  }
  captcha: boolean
  captcha_type: Api.Auth.CaptchaType
  image: string
  methods: string[]
  remember_expire: number
}

export interface LoginParams {
  account: string
  password: string
  captcha?: string
  remember?: boolean
}

export type LoginResponse = { token: string }

export interface UserInfo {
  id: number
  username: string
  avatar: string | null
  email: string | null
  is_super_admin: boolean
  role_codes: string[]
  actions: string[]
  menus: NavigationMenu[]
}
