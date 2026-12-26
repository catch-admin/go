import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import vue from '@vitejs/plugin-vue'
import ElementPlus, { ID_INJECTION_KEY, ZINDEX_INJECTION_KEY } from 'element-plus'
import { fileURLToPath } from 'node:url'
import { createPinia } from 'pinia'
import { createServer } from 'vite'
import { createSSRApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import { renderToString } from 'vue/server-renderer'
import zh from '../src/locales/langs/zh.json' with { type: 'json' }

const vite = await createServer({
  configFile: false,
  optimizeDeps: { noDiscovery: true },
  define: { localStorage: 'undefined' },
  plugins: [
    vue(),
    {
      name: 'table-panel-fixtures',
      load(id) {
        if (id.endsWith('/store/modules/user.ts')) {
          return "export const useUserStore = () => ({ info: { actions: ['permission.positions.import', 'monitor.audit.export'] } })"
        }
        if (id.endsWith('/locales/catalogs.ts')) return 'export const catalogs = {}'
        if (id.endsWith('/hooks/core/useCommon.ts')) return 'export const useCommon = () => ({})'
      }
    }
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('../src', import.meta.url)),
      '@plugins': fileURLToPath(new URL('../../plugins', import.meta.url)),
      '@imgs': fileURLToPath(new URL('../src/assets/images', import.meta.url)),
      '@styles': fileURLToPath(new URL('../src/assets/styles', import.meta.url))
    }
  },
  cacheDir: 'node_modules/.vite-test-panel',
  server: { middlewareMode: true, ws: false, watch: null }
})
after(() => vite.close())
const { default: Panel } = await vite.ssrLoadModule(
  '/src/components/core/tables/admin-table-panel/index.vue'
)

function render(props) {
  const app = createSSRApp({
    render() {
      return h(Panel, { data: [], ...props }, { toolbar: () => '面板工具栏' })
    }
  })
  app.use(createPinia())
  app.use(ElementPlus)
  app.provide(ID_INJECTION_KEY, { prefix: 1, current: 0 })
  app.provide(ZINDEX_INJECTION_KEY, { current: 0 })
  app.component('SvgIcon', () => null)
  app.use(createI18n({ legacy: false, locale: 'zh', messages: { zh } }))
  return renderToString(app)
}

test('column visibility survives batch label updates and follows toolbar changes', async () => {
  const { useTableColumns } = await vite.ssrLoadModule('/src/hooks/core/useTableColumns.ts')
  const table = useTableColumns(() => [
    { prop: 'name', label: '名称' },
    { prop: 'code', label: '编码', visible: false }
  ])
  const labels = () => table.columns.value.map((column) => column.label)
  assert.deepEqual(labels(), ['名称'])
  table.columnChecks.value[1].visible = true
  table.toggleColumn('name', false)
  table.updateColumn([
    { prop: 'name', updates: { label: '岗位名称' } },
    { prop: 'code', updates: { label: '岗位编码' } }
  ])
  await nextTick()
  assert.deepEqual(labels(), ['岗位编码'])
  table.toggleColumn(['code', 'name'])
  assert.deepEqual(labels(), ['岗位名称'])
})

test('table panel keeps the toolbar and exposes a retry when loading fails', async () => {
  const html = await render({ failed: true, errorText: '岗位加载失败' })
  assert.match(html, /面板工具栏/)
  assert.match(html, /岗位加载失败/)
  assert.match(html, /重试/)
  assert.doesNotMatch(html, /展开全部|收起全部/)
})

test('only tree tables offer expansion controls', async () => {
  const data = [{ id: 1, children: [{ id: 2 }] }]
  assert.match(await render({ data, tree: true }), /展开全部/)
  assert.match(await render({ data, tree: { defaultExpanded: true } }), /收起全部/)
  assert.doesNotMatch(await render({ data }), /展开全部|收起全部/)
})

test('pagination and tree controls can be enabled independently', async () => {
  const data = [{ id: 1, children: [{ id: 2 }] }]
  const pagination = { current: 1, size: 10, total: 23 }
  const paged = await render({ data, pagination })
  assert.match(paged, /el-pagination/)
  assert.doesNotMatch(paged, /展开全部/)
  const both = await render({ data, pagination, tree: true })
  assert.match(both, /el-pagination/)
  assert.match(both, /展开全部/)
  assert.doesNotMatch(await render({ data, tree: true }), /el-pagination/)
})

test('Excel tools require both table configuration and a matching action', async () => {
  const excel = { resource: 'positions', name: '岗位', import: true, export: true }
  const html = await render({ excel })
  assert.match(html, /面板工具栏/)
  assert.match(html, />导入</)
  assert.doesNotMatch(html, />导出</)
  assert.match(html, /导入导出记录/)

  const audit = await render({
    excel: { resource: 'monitor/audit-events', name: '审计日志', export: 'monitor.audit.export' }
  })
  assert.match(audit, />导出</)
  assert.doesNotMatch(audit, />导入</)
  assert.doesNotMatch(await render({ excel: { ...excel, import: false } }), /导入导出记录/)
  assert.doesNotMatch(await render({}), /导入导出记录/)
})
