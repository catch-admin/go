import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createSSRApp } from 'vue'
import { renderToString } from 'vue/server-renderer'
import { useAsyncList } from '../src/hooks/core/useAsyncList.ts'

mock.module('../src/locales/index.ts', { namedExports: { $t: (key) => key } })
const { useTable } = await import('../src/hooks/core/useTable.ts')

// Resolve each response independently, even when the transport ignores cancellation.
async function fixture(createList) {
  const requests = []
  function fetch(params, signal) {
    const pending = Promise.withResolvers()
    requests.push({ params, signal, ...pending })
    return pending.promise
  }
  let list
  const app = createSSRApp({
    setup() {
      list = createList(fetch)
      return () => null
    }
  })
  await renderToString(app)
  return { list, requests }
}

function tableFixture(onError) {
  return fixture((apiFn) =>
    useTable({
      core: { apiFn, immediate: false, apiParams: { current: 3, size: 20 } },
      hooks: { onError }
    })
  )
}

function page(id) {
  return { data: [{ id }], current: 1, size: 20, total: 1 }
}

test('table loads and refreshes the current page until getData starts from the first page', async () => {
  const { list, requests } = await tableFixture()
  const pages = { fetchData: 3, refreshUpdate: 3, refreshSoft: 3, getData: 1 }
  for (const [method, current] of Object.entries(pages)) {
    const pending = list[method]()
    const request = requests.at(-1)
    assert.deepEqual(request.params, { current, size: 20 })
    request.resolve({ ...page(1), current, total: 65 })
    await pending
  }
})

test('table bindings follow visible columns, pagination, loading and retry state', async () => {
  const { list, requests } = await fixture((apiFn) =>
    useTable({
      core: {
        apiFn,
        immediate: false,
        columnsFactory: () => [{ prop: 'id' }, { prop: 'name' }]
      }
    })
  )
  const { tableProps } = list
  list.toggleColumn('name', false)
  assert.deepEqual(
    tableProps.value.columns.map((column) => column.prop),
    ['id']
  )
  const next = tableProps.value['onPagination:currentChange'](2)
  assert.equal(requests[0].params.current, 2)
  assert.equal(tableProps.value.loading, true)
  requests[0].resolve({ ...page(1), current: 2, total: 25 })
  await next
  assert.deepEqual(tableProps.value.data, [{ id: 1 }])
  assert.deepEqual(tableProps.value.pagination, { current: 2, total: 25, size: 20 })

  const resize = tableProps.value['onPagination:sizeChange'](50)
  assert.deepEqual(requests[1].params, { current: 1, size: 50 })
  requests[1].reject(new Error('offline'))
  await resize
  assert.equal(tableProps.value.failed, true)
  assert.equal(tableProps.value.loading, false)
  const retry = list.refreshData()
  assert.equal(tableProps.value.failed, false)
  requests[2].resolve(page(2))
  await retry
  assert.deepEqual(tableProps.value.data, [{ id: 2 }])
})

test('a search replaces previous filters, starts at page one and keeps the page size', async () => {
  const { list, requests } = await tableFixture()
  const first = list.search({ keyword: 'old', status: 2 })
  const next = list.search({ status: 1 })
  assert.deepEqual(requests[0].params, { current: 1, size: 20, keyword: 'old', status: 2 })
  assert.deepEqual(requests[1].params, { current: 1, size: 20, status: 1 })
  assert.equal(requests[0].signal.aborted, true)
  requests[0].resolve(page(1))
  await first
  assert.equal(list.loading.value, true)
  assert.deepEqual(list.data.value, [])
  requests[1].resolve(page(2))
  await next
  assert.equal(list.loading.value, false)
  assert.deepEqual(list.data.value, [{ id: 2 }])
})

test('an old failure after a reset cannot erase rows, signal an error or invoke onError', async () => {
  const onError = mock.fn()
  const { list, requests } = await tableFixture(onError)
  const old = list.search({ keyword: 'old' })
  const latest = list.resetSearchParams()
  requests[1].resolve(page(2))
  await latest
  requests[0].reject(new Error('stale'))
  await old
  assert.deepEqual(list.data.value, [{ id: 2 }])
  assert.equal(list.error.value, null)
  assert.equal(onError.mock.callCount(), 0)
})

test('the current request exposes its error and a retry clears it', async () => {
  const onError = mock.fn()
  const { list, requests } = await tableFixture(onError)
  const failed = list.getData()
  requests[0].reject(new Error('offline'))
  await failed
  assert.equal(list.error.value.message, 'offline')
  assert.equal(onError.mock.callCount(), 1)
  assert.equal(list.loading.value, false)
  const retry = list.refreshData()
  assert.equal(list.error.value, null)
  requests[1].resolve(page(3))
  await retry
  assert.deepEqual(list.data.value, [{ id: 3 }])
})

test('cancelling a paginated request ends loading and ignores late results', async () => {
  const { list, requests } = await tableFixture()
  const pending = list.getData()
  list.cancelRequest()
  assert.equal(list.loading.value, false)
  assert.equal(requests[0].signal.aborted, true)
  requests[0].resolve(page(1))
  await pending
  assert.deepEqual(list.data.value, [])
})

test('resetting a department search wins over a slow filtered result', async () => {
  const { list, requests } = await fixture((fetch) =>
    useAsyncList((signal) => fetch({}, signal), [])
  )
  const search = list.load()
  const reset = list.load()
  assert.equal(requests[0].signal.aborted, true)
  requests[1].resolve([{ id: 3 }])
  await reset
  requests[0].resolve([])
  await search
  assert.deepEqual(list.data.value, [{ id: 3 }])
  assert.equal(list.failed.value, false)
  assert.equal(list.loading.value, false)
})

test('a plain list reports only current failures and can recover on refresh', async () => {
  const { list, requests } = await fixture((fetch) =>
    useAsyncList((signal) => fetch({}, signal), { menus: [], keys: [] })
  )
  const old = list.load()
  const latest = list.load()
  requests[0].reject(new Error('stale'))
  await old
  assert.equal(list.loading.value, true)
  assert.equal(list.failed.value, false)
  requests[1].reject(new Error('offline'))
  await latest
  assert.equal(list.failed.value, true)
  assert.deepEqual(list.data.value, { menus: [], keys: [] })
  const retry = list.load()
  requests[2].resolve({ menus: [{ id: 4 }], keys: ['read'] })
  await retry
  assert.equal(list.failed.value, false)
  assert.deepEqual(list.data.value, { menus: [{ id: 4 }], keys: ['read'] })
})

test('a failed refresh keeps the plugin count but clears role choices when requested', async () => {
  for (const clearOnError of [false, true]) {
    const { list, requests } = await fixture((fetch) =>
      useAsyncList((signal) => fetch({}, signal), [], { clearOnError })
    )
    const initial = list.load()
    requests[0].resolve([{ id: 1 }])
    await initial
    const refresh = list.load()
    requests[1].reject(new Error('offline'))
    await refresh
    assert.equal(list.failed.value, true)
    assert.deepEqual(list.data.value, clearOnError ? [] : [{ id: 1 }])
  }
})

test('a superseded deletion refresh cannot move a new search back to the previous page', async () => {
  const { list, requests } = await tableFixture()
  const removing = list.refreshRemove()
  const latest = list.search({ keyword: 'new' })
  requests[0].resolve({ data: [], current: 3, total: 40, size: 20 })
  await removing
  assert.equal(requests.length, 2)
  assert.equal(list.pagination.current, 1)
  requests[1].resolve(page(3))
  await latest
  assert.deepEqual(list.data.value, [{ id: 3 }])
})

test('a cached page restores data and pagination without calling the API again', async (t) => {
  t.mock.timers.enable({ apis: ['setInterval'] })
  const { list, requests } = await fixture((apiFn) =>
    useTable({
      core: { apiFn, immediate: false, apiParams: { size: 20 } },
      performance: { enableCache: true }
    })
  )
  const first = list.fetchData()
  requests[0].resolve({ ...page(1), total: 21 })
  await first
  const next = list.handleCurrentChange(2)
  requests[1].resolve({ ...page(2), current: 2, total: 21 })
  await next
  assert.equal(list.pagination.current, 2)
  await list.handleCurrentChange(1)
  assert.equal(requests.length, 2)
  assert.equal(list.searchParams.current, 1)
  assert.equal(list.pagination.total, 21)
  assert.deepEqual(list.data.value, [{ id: 1 }])
})

test('Excel exports the displayed request without pagination or excluded fields', async () => {
  const excel = { resource: 'positions', name: '岗位', export: true }
  const { list, requests } = await fixture((apiFn) =>
    useTable({
      core: {
        apiFn,
        excel,
        immediate: false,
        excludeParams: ['local'],
        apiParams: { status: 1, local: 'hidden' }
      }
    })
  )
  const first = list.fetchData({ name: '编辑' })
  assert.deepEqual(requests[0].params, { current: 1, size: 10, status: 1, name: '编辑' })
  requests[0].resolve(page(1))
  await first
  assert.deepEqual(list.tableProps.value.excel, { ...excel, filters: { status: 1, name: '编辑' } })
  const latest = list.search({ status: 2 })
  requests[1].resolve(page(2))
  await latest
  assert.deepEqual(list.tableProps.value.excel.filters, { status: 2 })
})
