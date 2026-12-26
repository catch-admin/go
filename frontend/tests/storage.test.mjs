import assert from 'node:assert/strict'
import { test } from 'node:test'
import { defineStore } from 'pinia'
import { createServer } from 'vite'
import { createSSRApp, nextTick } from 'vue'

test('Pinia and i18n read only current version keys and leave older entries untouched', async (t) => {
  const entries = {
    'sys-v1.0.0-user': '{"language":"zh"}',
    'sys-v1.0.0-setting': '{"theme":"dark"}',
    'sys-v2.0.0-user': '{"language":"en"}'
  }
  const storage = {
    ...entries,
    getItem(key) {
      return this[key] ?? null
    },
    setItem(key, value) {
      this[key] = value
    }
  }
  Object.defineProperty(globalThis, 'localStorage', { value: storage, configurable: true })
  globalThis.__APP_VERSION__ = '2.0.0'
  t.after(() => {
    delete globalThis.localStorage
    delete globalThis.__APP_VERSION__
  })

  const { store } = await import('../src/store/index.ts')
  const vite = await createServer({
    cacheDir: 'node_modules/.vite-test-storage',
    define: { __APP_VERSION__: JSON.stringify(globalThis.__APP_VERSION__) },
    server: { middlewareMode: true, ws: false, watch: null }
  })
  t.after(() => vite.close())
  const { default: i18n } = await vite.ssrLoadModule('/src/locales/index.ts')
  createSSRApp({}).use(store)
  const user = defineStore('user', { state: () => ({ language: 'zh' }), persist: true })(store)
  const settings = defineStore('setting', { state: () => ({ theme: 'light' }), persist: true })(
    store
  )
  assert.equal(i18n.global.locale.value, 'en')
  assert.equal(user.language, 'en')
  assert.equal(i18n.global.t('admin.auth.account'), 'account')
  assert.equal(
    i18n.global.t('admin.login.subtitle', { name: 'Demo' }),
    'Sign in to the Demo console'
  )
  assert.match(i18n.global.t('system.settings.login_blocked', 1), /one active account/)
  assert.match(i18n.global.t('system.settings.login_blocked', 2), /2 active accounts/)
  i18n.global.locale.value = 'zh'
  assert.equal(i18n.global.t('admin.auth.account'), '账号')
  assert.equal(i18n.global.t('admin.login.remember', { duration: '1天' }), '1天内保持登录')
  assert.equal(settings.theme, 'light')
  assert.equal(storage.getItem('sys-v2.0.0-setting'), null)
  settings.theme = 'auto'
  await nextTick()
  assert.equal(JSON.parse(storage.getItem('sys-v2.0.0-setting')).theme, 'auto')
  for (const [key, value] of Object.entries(entries)) assert.equal(storage.getItem(key), value)
})
