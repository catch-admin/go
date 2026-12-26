import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createPinia } from 'pinia'

const get = mock.fn()
const put = mock.fn()
mock.module('../src/utils/http/index.ts', {
  namedExports: { adminRequest: { get, page: get, put } }
})
const { useNotificationStore } = await import('../src/store/modules/notification.ts')
const { notificationAction } = await import('../src/utils/notification.ts')
const inbox = '/user/notifications'

function fixture() {
  const rows = Array.from({ length: 7 }, (_, i) => ({ id: 7 - i, read_at: null }))
  get.mock.resetCalls()
  put.mock.resetCalls()
  get.mock.mockImplementation(async ({ url, params }) => {
    const unread = rows.filter((row) => !row.read_at)
    if (url === inbox + '/summary') return { latest_id: rows[0].id, unread_count: unread.length }
    const matches = (params.unread ? unread : rows).filter(
      (row) => params.through_id === undefined || row.id <= params.through_id
    )
    return {
      data: structuredClone(matches.slice(0, params.size)),
      current: 1,
      size: params.size,
      total: matches.length
    }
  })
  put.mock.mockImplementation(async ({ url, data }) => {
    if (url === inbox + '/read') {
      const matches = rows.filter((row) => !row.read_at && row.id <= data.through_id)
      matches.forEach((row) => (row.read_at = 'now'))
      return { updated: matches.length }
    }
    const row = rows.find((item) => url === `${inbox}/${item.id}/read`)
    row.read_at = 'now'
    return { ...row }
  })
  return { store: useNotificationStore(createPinia()), rows }
}

test('opening the panel does not read messages and loading more skips no unread rows', async () => {
  const { store } = fixture()
  await store.refreshSummary()
  await store.show(true)
  assert.equal(store.unreadCount, 7)
  assert.equal(store.items.length, 5)
  assert.equal(put.mock.callCount(), 0)
  assert.equal(get.mock.calls[1].arguments[0].url, inbox)
  assert.equal(get.mock.calls[1].arguments[0].params.unread, true)
  await store.read(store.items[1])
  assert.equal(store.unreadCount, 6)
  await store.load(true)
  assert.deepEqual(
    store.items.map((row) => row.id),
    [7, 5, 4, 3, 2, 1]
  )
  assert.equal(store.hasMore, false)
})

test('mark all uses the displayed upper bound even when newer notifications arrive', async () => {
  const { store, rows } = fixture()
  await store.show()
  rows.unshift({ id: 8, read_at: null })
  await store.refreshSummary()
  await store.read()
  assert.deepEqual(put.mock.calls[0].arguments[0].data, { through_id: 7 })
  assert.equal(store.unreadCount, 1)
  assert.equal(store.items[0].read_at, null)
  assert.equal(store.items[1].read_at, 'now')
  await store.show(true)
  await store.read()
  assert.equal(store.items.length, 0)
  assert.equal(store.unreadCount, 0)
})

test('failed writes preserve unread state and failed pagination can be retried', async () => {
  const { store } = fixture()
  await store.show()
  put.mock.mockImplementationOnce(async () => {
    throw new Error('offline')
  })
  await store.read(store.items[0])
  assert.equal(store.items[0].read_at, null)
  assert.equal(store.saving, false)
  get.mock.mockImplementationOnce(async () => {
    throw new Error('offline')
  })
  await store.load(true)
  assert.equal(store.failed, true)
  assert.equal(store.items.length, 5)
  await store.load(true)
  assert.equal(store.failed, false)
  assert.equal(store.items.length, 7)
})

test('switching accounts discards old summary and list responses even after cancellation', async () => {
  const { store } = fixture()
  const summary = Promise.withResolvers()
  const list = Promise.withResolvers()
  get.mock.mockImplementationOnce(() => summary.promise)
  const first = store.refreshSummary()
  get.mock.mockImplementationOnce(() => list.promise)
  const second = store.show()
  store.reset()
  assert.ok(get.mock.calls.every((call) => call.arguments[0].signal.aborted))
  summary.resolve({ unread_count: 5, latest_id: 11 })
  list.resolve({ data: [{ id: 11 }], total: 1 })
  await Promise.all([first, second])
  assert.equal(store.unreadCount, 0)
  assert.equal(store.latestId, 0)
  assert.deepEqual(store.items, [])
})

test('only Excel results with valid task IDs offer a download', () => {
  const action = (type, id) => notificationAction({ type, data: { task_id: id } })
  assert.equal(action('excel.export.completed', 7).label, 'notice.download')
  assert.equal(action('excel.import.rejected', 8).label, 'notice.corrections')
  assert.equal(action('other', 7), undefined)
  for (const id of [0, -1, 1.5, '8', undefined]) {
    assert.equal(action('excel.export.completed', id), undefined)
  }
})
