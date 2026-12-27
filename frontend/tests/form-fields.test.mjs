import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import vue from '@vitejs/plugin-vue'
import ElementPlus, { ID_INJECTION_KEY, ZINDEX_INJECTION_KEY } from 'element-plus'
import { createServer } from 'vite'
import { createSSRApp, h, reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { renderToString } from 'vue/server-renderer'
import zh from '../src/locales/langs/zh.json' with { type: 'json' }
import { createFormReset, sanitizeFormOutput } from '../src/utils/form/output.ts'

test('form output drops empty fields recursively and honors custom rules', () => {
  const model = reactive({
    'meta.title': ' ',
    meta: { count: 0, visible: false },
    items: [null, {}, ['<p>&nbsp;<br></p>'], '<img src="image">']
  })
  assert.deepEqual(sanitizeFormOutput(model), {
    meta: { count: 0, visible: false },
    items: ['<img src="image">']
  })
  assert.deepEqual(
    sanitizeFormOutput(model, { keepZero: false, keepFalse: false, removeEmptyArray: false }),
    {
      items: [[], '<img src="image">']
    }
  )
  assert.equal(model.items.length, 4)
})

test('form reset restores independent defaults into the current model', () => {
  const initial = reactive({ rows: [{ id: 1 }], title: '' })
  const reset = createFormReset(initial)
  initial.rows[0].id = 2
  const current = reactive({ extra: true })
  reset(current)
  current.rows[0].id = 3
  reset(current)
  assert.deepEqual(current, { rows: [{ id: 1 }], title: '' })
})

const vite = await createServer({
  configFile: false,
  cacheDir: 'node_modules/.vite-test-form-fields',
  optimizeDeps: { noDiscovery: true },
  plugins: [
    {
      name: 'form-fixtures',
      enforce: 'pre',
      load(id) {
        if (/\/forms\/(attachment-picker|image-upload|file-upload)\/index.vue$/.test(id)) {
          return '<template><div /></template>'
        }
        if (id.endsWith('/file-upload/useUpload.ts')) return 'export const uploadFields = Symbol()'
      }
    },
    vue()
  ],
  resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } },
  server: { middlewareMode: true, ws: false, watch: null }
})
after(() => vite.close())

for (const name of ['admin-form', 'admin-search-bar']) {
  async function render(items, modelValue = {}) {
    const { default: Form } = await vite.ssrLoadModule(
      '/src/components/core/forms/' + name + '/index.vue'
    )
    const app = createSSRApp({ render: () => h(Form, { items, modelValue }) })
    app.use(ElementPlus)
    app.provide(ID_INJECTION_KEY, { prefix: 1, current: 0 })
    app.provide(ZINDEX_INJECTION_KEY, { current: 0 })
    app.use(createI18n({ legacy: false, locale: 'zh', messages: { zh } }))
    app.directive('ripple', {})
    return renderToString(app)
  }

  test(name + ' reads control attributes only from props', async () => {
    const html = await render([
      { key: 'name', label: '名称', placeholder: 'legacy-hint' },
      { key: 'title', label: '标题', props: { placeholder: 'nested-hint' } },
      { key: 'tags', label: '标签', type: 'inputtag' }
    ])
    assert.doesNotMatch(html, /legacy-hint/)
    assert.match(html, /placeholder="nested-hint"/)
    assert.match(html, /el-input-tag/)
  })

  test(name + ' reads the correct value for a dotted key', async () => {
    const field = {
      props: ['modelValue'],
      render() {
        return h('output', this.modelValue)
      }
    }
    const html = await render([{ key: 'meta.title', label: '标题', render: field }], {
      'meta.title': 'query-key',
      meta: { title: 'nested-value' }
    })
    assert.match(html, name === 'admin-form' ? />nested-value</ : />query-key</)
  })
}
