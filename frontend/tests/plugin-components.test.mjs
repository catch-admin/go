import assert from 'node:assert/strict'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import path from 'node:path'
import { test } from 'node:test'
import vue from '@vitejs/plugin-vue'
import Components from 'unplugin-vue-components/vite'
import { createServer } from 'vite'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { componentGlobs } from '../scripts/plugin-components.ts'

function fixture(t) {
  const dir = mkdtempSync(path.join(import.meta.dirname, 'components-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const root = path.join(dir, 'frontend')
  function write(file, content) {
    const target = path.resolve(root, file)
    mkdirSync(path.dirname(target), { recursive: true })
    writeFileSync(target, content)
  }
  write('src/components/admin-form/index.vue', '<template>host</template>')
  return { root, write }
}

test('a public component cannot shadow a host index.vue tag', (t) => {
  const { root, write } = fixture(t)
  write('../plugins/admin/web/components/public/AdminForm.vue', '<template />')
  assert.throws(() => componentGlobs(root), /AdminForm.*重名/)
})

test('a public component must be named after its own plugin', (t) => {
  const { root, write } = fixture(t)
  write('../plugins/ai/web/components/public/OtherPicker.vue', '<template />')
  assert.throws(() => componentGlobs(root), /Ai.*PascalCase/)
})

test('dashboard discovers only declared widgets and selects them by permission', async (t) => {
  const { root, write } = fixture(t)
  const source = new URL(
    '../../plugins/admin/web/pages/dashboard/modules/widgets.ts',
    import.meta.url
  )
  write('src/widgets.ts', readFileSync(source, 'utf8'))
  write('../plugins/other/web/dashboard/system-status.vue', 'undeclared')
  for (const id of ['alpha', 'beta']) {
    write(
      `../plugins/${id}/web/dashboard.ts`,
      `export default ['card', 'alerts'].map(slot => ({
        key: '${id}.' + slot, slot, permission: '${id}.' + slot,
        component: () => import('./lazy.ts')
      }))`
    )
    write(`../plugins/${id}/web/lazy.ts`, "throw new Error('loaded before mount')")
  }
  const vite = await createServer({
    root,
    configFile: false,
    resolve: { alias: { '@plugins': path.resolve(root, '../plugins') } },
    server: { middlewareMode: true, ws: false, watch: null },
    optimizeDeps: { noDiscovery: true }
  })
  t.after(() => vite.close())
  const { visibleWidgets } = await vite.ssrLoadModule('/src/widgets.ts')
  assert.deepEqual(
    visibleWidgets(() => false),
    { cards: [], alerts: undefined }
  )
  const all = visibleWidgets(() => true)
  assert.deepEqual(
    all.cards.map((item) => item.key),
    ['alpha.card', 'beta.card']
  )
  assert.equal(all.alerts.key, 'alpha.alerts')
  const limited = visibleWidgets((permission) => permission === 'beta.alerts')
  assert.deepEqual(limited.cards, [])
  assert.equal(limited.alerts.key, 'beta.alerts')
})

test('host and plugin templates auto-import only public components', async (t) => {
  const { root, write } = fixture(t)
  write('../plugins/ai/web/components/public/AiPicker.vue', '<template>picker</template>')
  write('../plugins/ai/web/components/AiPrivate.vue', '<template>private</template>')
  write('../plugins/monitor/web/pages/overview.vue', '<template><AiPicker /></template>')
  write('src/Host.vue', '<template><AdminForm /><AiPicker /></template>')
  write('src/Private.vue', '<template><AiPrivate /></template>')

  const vite = await createServer({
    root,
    configFile: false,
    plugins: [vue(), Components({ globs: componentGlobs(root), dts: false })],
    server: { middlewareMode: true, ws: false, watch: null },
    optimizeDeps: { noDiscovery: true }
  })
  t.after(() => vite.close())
  const { default: Host } = await vite.ssrLoadModule('/src/Host.vue')
  assert.match(await renderToString(createSSRApp(Host)), /host.*picker/)
  const { code } = await vite.transformRequest('/src/Private.vue')
  assert.doesNotMatch(code, /AiPrivate\.vue/)

  const { default: Overview } = await vite.ssrLoadModule(
    '../plugins/monitor/web/pages/overview.vue'
  )
  assert.match(await renderToString(createSSRApp(Overview)), /picker/)
})
