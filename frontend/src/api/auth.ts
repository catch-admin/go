import { adminRequest as request } from '@/utils/http'
import { HttpError } from '@/utils/http/error'
import { useUserStore } from '@/store/modules/user'
import type { LoginCaptcha, LoginParams, LoginResponse, UserInfo } from '@/types/api/auth'

export function fetchLoginCaptcha() {
  return request.get<LoginCaptcha>({
    url: '/auth/captcha',
    skipAuth: true,
    showErrorMessage: false
  })
}

export function fetchLogin(data: LoginParams) {
  return request.post<LoginResponse>({
    url: '/auth/login',
    skipAuth: true,
    data,
    showErrorMessage: false
  })
}

export function fetchGetUserInfo() {
  return request.get<UserInfo>({ url: '/user/info' })
}

export async function logoutAdmin() {
  const user = useUserStore()
  const token = user.accessToken
  try {
    if (token)
      await request.post<null>({
        url: '/auth/logout',
        showErrorMessage: false
      })
  } catch (error) {
    if (!(error instanceof HttpError)) throw error
  } finally {
    if (user.accessToken === token) user.logOut()
  }
}
