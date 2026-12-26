import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { fileURLToPath } from 'node:url'
import { createServer } from 'vite'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { assertPage } from '../src/utils/http/response.ts'
import { updatePaginationFromResponse } from '../src/utils/table/tableUtils.ts'

const vite = await createServer({
  configFile: false,
  cacheDir: 'node_modules/.vite-test-http',
  optimizeDeps: { noDiscovery: true },
  plugins: [
    {
      name: 'http-fixtures',
      load(id) {
        if (id.endsWith('/store/modules/user.ts'))
          return 'const user = { language: "zh" }; export const useUserStore = () => user'
        if (id.endsWith('/locales/catalogs.ts')) return 'export const catalogs = {}'
      }
    }
  ],
  resolve: { alias: { '@': fileURLToPath(new URL('../src', import.meta.url)) } },
  server: { middlewareMode: true, ws: false, watch: null }
})
after(() => vite.close())
const { default: request, adminRequest } = await vite.ssrLoadModule('/src/utils/http/index.ts')

function respond(body, onRequest) {
  return async (config) => {
    onRequest?.(config)
    return {
      config,
      data: JSON.stringify(body),
      status: 200,
      statusText: 'OK',
      headers: { 'content-type': 'application/json' }
    }
  }
}

const list = { code: 200, msg: 'ok', data: [{ id: 7 }] }
const page = { ...list, current: 2, size: 10, total: 27 }

test('only explicit page requests read the pagination envelope', async () => {
  const url = '/items'
  assert.deepEqual(await request.get({ url, adapter: respond(page) }), list.data)
  assert.equal(await request.get({ url, adapter: respond({ ...list, data: null }) }), null)
  assert.deepEqual(await request.page({ url, adapter: respond(page) }), page)
  await assert.rejects(request.page({ url, adapter: respond(list) }), /分页响应格式错误/)
})

test('the table reports a rejected HTTP page and recovers on retry', async (t) => {
  const { useTable } = await vite.ssrLoadModule('/src/hooks/core/useTable.ts')
  const onSuccess = t.mock.fn()
  const onError = t.mock.fn()
  let body = { code: 200, msg: 'ok', records: list.data, current: 1, size: 10, total: 1 }
  const apiFn = (params, signal) =>
    request.page({ url: '/items', params, signal, adapter: respond(body) })
  let table
  const app = createSSRApp({
    setup() {
      table = useTable({ core: { apiFn, immediate: false }, hooks: { onSuccess, onError } })
      return () => null
    }
  })
  await renderToString(app)

  await table.fetchData()
  assert.equal(table.tableProps.value.failed, true)
  assert.equal(onSuccess.mock.callCount(), 0)
  assert.match(onError.mock.calls[0].arguments[0].message, /分页响应格式错误/)

  body = { ...page, data: [], current: 1, total: 0 }
  await table.refreshData()
  assert.equal(table.tableProps.value.failed, false)
  assert.equal(onSuccess.mock.callCount(), 1)
  assert.deepEqual(table.tableProps.value.data, [])
})

test('pages require data and valid integer current, size and total values', () => {
  for (const bad of [
    list.data,
    { records: list.data, current: 2, size: 10, total: 27 },
    { data: { list: list.data, page: 2, limit: 10, count: 27 } },
    { ...list, pageNum: 2, pageSize: 10, count: 27 },
    { ...page, data: null },
    { ...page, current: 0 },
    { ...page, size: '10' },
    { ...page, size: 0 },
    { ...page, total: -1 },
    { ...page, total: 1.5 }
  ]) {
    assert.throws(() => assertPage(bad), /分页响应格式错误/)
  }
})

test('empty pages retain the server total and effective page size', () => {
  const empty = { data: [], current: 4, size: 10, total: 27 }
  const pagination = { current: 1, size: 20, total: 0 }
  assertPage(empty)
  updatePaginationFromResponse(pagination, empty)
  assert.deepEqual(pagination, { current: 3, size: 10, total: 27 })
})

test('POST and PUT keep query parameters separate from JSON and multipart bodies', async () => {
  const params = { hours: 12 }
  const form = new FormData()
  form.set('name', 'sample')
  for (const send of [request.post, request.put]) {
    for (const data of [undefined, false, 0, '', { enabled: false }, form]) {
      let sent
      await send({
        url: '/items',
        params,
        data,
        adapter: respond(list, (config) => {
          sent = config
        })
      })
      assert.deepEqual(sent.params, params)
      assert.equal(sent.data, data === form ? form : JSON.stringify(data))
    }
  }
})

test('admin requests follow the selected language even before login and respect overrides', async (t) => {
  const { useUserStore } = await vite.ssrLoadModule('/src/store/modules/user.ts')
  const user = useUserStore()
  globalThis.window = { location: { origin: 'http://localhost' } }
  t.after(() => {
    delete globalThis.window
    user.language = 'zh'
  })
  const sent = []
  const adapter = respond(list, ({ headers }) => sent.push(headers.get('Accept-Language')))
  await adminRequest.get({ url: '/auth/captcha', skipAuth: true, adapter })
  user.language = 'en'
  await adminRequest.post({ url: '/auth/login', skipAuth: true, adapter })
  await adminRequest.get({ url: '/config', headers: { 'accept-language': 'ja' }, adapter })
  await request.get({ url: '/public', adapter })
  assert.deepEqual(sent, ['zh-CN', 'en', 'ja', undefined])
})
