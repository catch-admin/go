const DEFAULT_LOGIN_PATH = '/auth/login'

// 只接受静态页面路径。API 前缀和登录接口不参与这里的配置。
export function resolveLoginPath(value?: string): string {
  const raw = value?.trim()
  if (!raw) return DEFAULT_LOGIN_PATH

  if (!/^\/?[\w-]+(?:\/[\w-]+)*\/?$/.test(raw)) {
    throw new Error('VITE_ADMIN_LOGIN_PATH 必须是站内静态路径，例如 /console/sign-in')
  }
  const path = '/' + raw.replace(/^\/|\/$/g, '')
  // Vue Router 默认忽略大小写和末尾斜杠。
  if (path.toLowerCase() === DEFAULT_LOGIN_PATH) return DEFAULT_LOGIN_PATH
  if (/^\/(?:403|404|500|index|outside|dashboard|system|auth\/register)(?:\/|$)/i.test(path)) {
    throw new Error(`VITE_ADMIN_LOGIN_PATH 与后台保留路径冲突：${path}`)
  }
  return path
}
