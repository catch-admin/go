export interface SystemConfig {
  basic: {
    name: string
    logo: string
    favicon: string
    default_avatar: string
  }
  login: { methods: string[] }
  security: Api.Auth.PasswordPolicy
  timezone: string
  upload: {
    avatar_kb: number
    extensions: string[]
    file_kb: number
    image_extensions: string[]
    image_kb: number
  }
}
