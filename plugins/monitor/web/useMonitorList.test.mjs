import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createRenderer, nextTick, reactive } from 'vue'

const get = mock.fn()
const api = { get, page: get }
const permission = 'monitor.sessions.index'
const user = reactive({ accessToken: 'first', info: { actions: [permission] } })
mock.module('../../../frontend/src/utils/http/index.ts', { namedExports: { adminRequest: api } })
mock.module('../../../frontend/src/locales/index.ts', { namedExports: { $t: (key) => key } })
mock.module('../../../frontend/src/store/modules/user.ts', {
  namedExports: { useUserStore: () => user }
})
const { HttpError } = await import('../../../frontend/src/utils/http/error.ts')
const { useFormDialog } = await import('../../../frontend/src/hooks/core/useFormDialog.ts')
const { useMonitorList } = await import('./useMonitorList.ts')
const { useMonitorIdentity } = await import('./useMonitorIdentity.ts')
const { useMonitorSnapshot } = await import('./useMonitorSnapshot.ts')
const { useMonitorRequest } = await import('./useMonitorRequest.ts')

const { createApp } = createRenderer({
  createComment: () => ({}),
  insert() {},
  remove() {}
})

function mount(t, get, create) {
  user.accessToken = 'first'
  user.info.actions = [permission]
  api.get.mock.resetCalls()
  api.get.mock.mockImplementation(get)
  let state
  const app = createApp({
    setup() {
      state = create()
      return () => null
    }
  })
  app.mount({})
  t.after(() => app.unmount())
  return state
}

function setup(t, get) {
  return mount(t, get, () => {
    user.info.actions.push('monitor.sessions.show')
    return useMonitorList({
      url: '/monitor/sessions',
      permission: 'monitor.sessions',
      filters: {},
      columnsFactory: () => [{ prop: 'username', label: '账号' }],
      detailWidth: 80
    })
  })
}

test('pagination reuses submitted filters and size changes restart on page one', async (t) => {
  const list = setup(t, async ({ params }) => ({ ...params, data: [{ id: 1 }], total: 100 }))
  const filters = { state: 'idle' }
  await list.search(filters)
  filters.state = 'active'
  await list.tableProps.value['onPagination:currentChange'](2)
  await list.tableProps.value['onPagination:sizeChange'](50)
  assert.deepEqual(
    api.get.mock.calls.map(({ arguments: [request] }) => request.params),
    [
      { current: 1, size: 20 },
      { state: 'idle', current: 1, size: 20 },
      { state: 'idle', current: 2, size: 20 },
      { state: 'idle', current: 1, size: 50 }
    ]
  )
})

test('expired sessions on the last page cause one retry at the new last page', async (t) => {
  const list = setup(t, async ({ params }) => ({
    ...params,
    data: params.current === 2 ? [{ id: 21 }] : [],
    total: 21
  }))
  await list.tableProps.value['onPagination:currentChange'](3)
  const calls = api.get.mock.calls.map((call) => call.arguments[0])
  assert.deepEqual(
    calls.map(({ params }) => params.current),
    [1, 3, 2]
  )
  assert.equal(calls[1].signal, calls[2].signal)
  assert.equal(list.tableProps.value.pagination.current, 2)
  assert.deepEqual(list.tableProps.value.data, [{ id: 21 }])
})

test('revoking list access closes details and prevents old results or retries', async (t) => {
  const pending = Promise.withResolvers()
  const list = setup(t, () => pending.promise)
  list.showDetail({ id: 1 })
  assert.equal(list.selected.value.id, 1)
  const request = list.tableProps.value['onPagination:currentChange'](3)
  user.info.actions.splice(0)
  await nextTick()
  assert.equal(api.get.mock.calls.at(-1).arguments[0].signal.aborted, true)
  pending.resolve({ data: [], total: 21, current: 3, size: 20 })
  await request
  assert.equal(list.selected.value, null)
  assert.equal(api.get.mock.callCount(), 2)
  assert.deepEqual(list.tableProps.value.data, [])
  assert.equal(list.tableProps.value.pagination.total, 0)
  assert.equal(list.tableProps.value.loading, false)
})

test('denied access clears list data and closes the detail dialog', async (t) => {
  const list = setup(t, async ({ params }) => ({ ...params, data: [{ id: 1 }], total: 1 }))
  await list.refreshData()
  list.showDetail(list.tableProps.value.data[0])
  assert.equal(list.selected.value.id, 1)
  api.get.mock.mockImplementation(async () => {
    throw new HttpError('denied', 403)
  })
  await list.refreshData()
  assert.equal(list.selected.value, null)
  assert.equal(list.tableProps.value.failed, true)
  assert.deepEqual(list.tableProps.value.data, [])
  assert.equal(list.hasData.value, false)
})

test('detail columns follow permissions independently of summary and column preferences', async (t) => {
  const list = setup(t, async ({ url, params }) =>
    url.endsWith('/summary') ? { total: 10 } : { ...params, data: [{ id: 1 }], total: 1 }
  )
  const columns = () => list.tableProps.value.columns.map((column) => column.prop)
  assert.equal(list.canShow.value, true)
  assert.deepEqual(columns(), ['username', 'operation'])
  assert.deepEqual(
    list.columnChecks.value.map((column) => column.prop),
    ['username']
  )
  assert.equal(api.get.mock.callCount(), 1)
  list.showDetail({ id: 1 })
  user.info.actions = [permission, 'monitor.sessions.summary']
  await nextTick()
  await list.refresh()
  assert.deepEqual(columns(), ['username'])
  assert.equal(list.canShow.value, false)
  assert.equal(list.selected.value, null)
  assert.equal(list.summary.value.total, 10)
  api.get.mock.resetCalls()
  user.info.actions = ['monitor.sessions.summary']
  await nextTick()
  await list.refresh()
  await list.refreshFirstPage()
  assert.equal(list.canList.value, false)
  assert.equal(list.summary.value.total, 10)
  assert.ok(api.get.mock.calls.every((call) => call.arguments[0].url.endsWith('/summary')))
  user.info.actions = [permission]
  await nextTick()
  assert.equal(list.summary.value, null)
})

test('audit analysis refreshes page one and the unfiltered summary', async (t) => {
  const list = mount(
    t,
    async ({ params }) =>
      params ? { ...params, data: [{ event_no: 'A' }], total: 40 } : { open: 3 },
    () => {
      user.info.actions = ['monitor.audit.index', 'monitor.audit.summary']
      return useMonitorList({
        url: '/monitor/audit-events',
        permission: 'monitor.audit',
        filters: { scope: 'all' },
        columnsFactory: () => [],
        detailWidth: 90
      })
    }
  )
  await list.search({ scope: 'open' })
  await list.tableProps.value['onPagination:currentChange'](2)
  await list.refresh()
  assert.equal(list.tableProps.value.pagination.current, 2)
  api.get.mock.resetCalls()
  await list.refreshFirstPage()
  assert.deepEqual(
    api.get.mock.calls.map(({ arguments: [{ url, params }] }) => [url, params]),
    [
      ['/monitor/audit-events', { current: 1, size: 20, scope: 'open' }],
      ['/monitor/audit-events/summary', undefined]
    ]
  )
  assert.equal(list.summary.value.open, 3)
})

test('snapshot retries preserve data on network errors and clear it on denied access', async (t) => {
  const state = mount(
    t,
    async () => ({ total: 2 }),
    () => useMonitorSnapshot('/summary')
  )
  await state.load()
  api.get.mock.mockImplementation(async () => {
    throw new Error('offline')
  })
  await state.load()
  assert.equal(state.failed.value, true)
  assert.equal(state.data.value.total, 2)
  api.get.mock.mockImplementation(async () => {
    throw new HttpError('denied', 403)
  })
  await state.load()
  assert.equal(state.error.value.code, 403)
  assert.equal(state.data.value, null)
})

test('logout clears pending detail and summary without another network request', async (t) => {
  const pending = Promise.withResolvers()
  const { detail, summary, identity } = mount(
    t,
    () => pending.promise,
    () => {
      const summary = useMonitorSnapshot('/summary')
      const detail = useMonitorRequest((signal) => api.get({ url: '/detail', signal }))
      const identity = useMonitorIdentity(detail.clear, summary.reset)
      return { detail, summary, identity }
    }
  )
  const startedFor = identity()
  const request = detail.load()
  user.accessToken = ''
  await nextTick()
  assert.notEqual(identity(), startedFor)
  pending.resolve({ id: 2 })
  await request
  assert.equal(api.get.mock.callCount(), 2)
  assert.ok(api.get.mock.calls.every((call) => call.arguments[0].signal.aborted))
  assert.equal(detail.data.value, null)
  assert.equal(summary.data.value, null)
  assert.equal(summary.failed.value, false)
})

test('an identity change invalidates pending rule details before they can reopen the editor', async (t) => {
  const delayed = Promise.withResolvers()
  const editor = mount(
    t,
    () => delayed.promise,
    () => {
      const dialog = useFormDialog()
      useMonitorIdentity(dialog.close)
      return dialog
    }
  )
  const loading = editor.openEdit((signal) => api.get({ url: '/monitor/audit-rules/A', signal }))
  user.accessToken = 'second'
  await nextTick()
  delayed.resolve({ id: 'A' })
  await loading
  assert.equal(api.get.mock.calls[0].arguments[0].signal.aborted, true)
  assert.equal(editor.visible.value, false)
  assert.equal(editor.data.value, null)
})
