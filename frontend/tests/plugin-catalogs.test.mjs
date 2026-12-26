import assert from 'node:assert/strict'
import { once } from 'node:events'
import { copyFileSync, mkdirSync, mkdtempSync, realpathSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import path from 'node:path'
import test from 'node:test'
import { setTimeout as delay } from 'node:timers/promises'
import { createServer, normalizePath } from 'vite'
import { watchPluginCatalogs } from '../scripts/plugin-catalogs.ts'

test(
  'Vite refreshes the cached catalog when a plugin gains its first translations',
  { timeout: 10000 },
  async (t) => {
    const dir = mkdtempSync(path.join(realpathSync(tmpdir()), 'catch-catalogs-'))
    const root = path.join(dir, 'frontend')
    const plugins = path.join(dir, 'plugins')
    const demo = path.join(plugins, 'demo')
    const lang = path.join(demo, 'lang')
    mkdirSync(root)
    mkdirSync(path.join(demo, 'web'), { recursive: true })
    copyFileSync(
      new URL('../src/locales/catalogs.ts', import.meta.url),
      path.join(root, 'catalogs.ts')
    )
    let ready
    const vite = await createServer({
      root,
      configFile: false,
      logLevel: 'silent',
      plugins: [
        watchPluginCatalogs([demo]),
        {
          name: 'watcher-ready',
          configureServer({ watcher }) {
            ready = once(watcher, 'ready')
          }
        }
      ],
      resolve: { alias: { '@plugins': plugins } },
      optimizeDeps: { noDiscovery: true },
      server: { middlewareMode: true, ws: false, fs: { allow: [root, path.join(demo, 'web')] } }
    })
    t.after(async () => {
      await vite.close()
      rmSync(dir, { recursive: true, force: true })
    })
    const manifest = async () => (await vite.transformRequest('/catalogs.ts')).code
    await ready
    assert.doesNotMatch(await manifest(), /demo\/lang/)
    mkdirSync(lang)
    for (const locale of ['en', 'zh-CN']) {
      writeFileSync(
        path.join(lang, locale + '.json'),
        JSON.stringify({ 'navigation.title': locale })
      )
      const file = 'demo/lang/' + locale + '.json'
      for (let i = 0; i < 100 && !(await manifest()).includes(file); i++) await delay(25)
      assert.ok((await manifest()).includes(file), file)
      const url = '/@fs/' + normalizePath(path.join(plugins, file)) + '?import'
      assert.match((await vite.transformRequest(url)).code, /navigation.title/)
    }
  }
)
