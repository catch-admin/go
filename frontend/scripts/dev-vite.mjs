import { resolve } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { loadEnv } from 'vite'

const env = loadEnv('development', resolve(import.meta.dirname, '..'))
const url = new URL('/up', env.VITE_ADMIN_PROXY_TARGET || 'http://127.0.0.1:8000')
if (!['http:', 'https:'].includes(url.protocol)) {
  throw new Error('VITE_ADMIN_PROXY_TARGET 必须是 HTTP 或 HTTPS 地址')
}

console.log(`等待 Go 后端就绪 ${url}`)
let interval = 300
const warning = setTimeout(() => {
  console.warn('等待 Go 后端已超过 60 秒，将继续重试。请检查后端日志和代理地址。')
  interval = 2000
}, 60_000)

for (;;) {
  try {
    const response = await fetch(url, { signal: AbortSignal.timeout(1000) })
    await response.body?.cancel()
    if (response.ok) break
  } catch {
    // Go 启动期间可能拒绝连接或超时，等下一轮健康检查再试。
  }
  await delay(interval)
}
clearTimeout(warning)
