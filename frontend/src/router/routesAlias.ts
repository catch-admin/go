import { resolveLoginPath } from './loginPath'

export const RoutesAlias = {
  Layout: '/index',
  Login: resolveLoginPath(import.meta.env?.VITE_ADMIN_LOGIN_PATH)
} as const
