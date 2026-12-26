import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { setImmediate } from 'node:timers/promises'
import { createRenderer } from 'vue'

const list = mock.fn()
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest: { page: list } } })
mock.module('../src/locales/index.ts', { namedExports: { $t: (key) => key } })
const { useDictTypes } = await import('../../plugins/system/web/pages/dict/useDictTypes.ts')

const { createApp } = createRenderer({
  createComment: () => ({}),
  insert() {},
  remove() {}
})

function mount(t) {
  const requests = []
  list.mock.mockImplementation((request) => {
    const pending = Promise.withResolvers()
    requests.push({ ...request, ...pending })
    return pending.promise
  })
  let types
  const app = createApp({
    setup() {
      types = useDictTypes()
      return () => null
    }
  })
  app.mount({})
  t.after(() => app.unmount())
  return { types, requests }
}

function page(ids, current = 1, total = ids.length) {
  return { data: ids.map((id) => ({ id })), current, size: 10, total }
}

test('the dictionary page loads types once and cancels on unmount', async (t) => {
  const { requests } = mount(t)
  assert.equal(requests.length, 1)
  assert.equal(requests[0].url, '/dicts')
  t.after(() => assert.equal(requests[0].signal.aborted, true))
})

test('search preserves visible selections and stale results cannot change the active type', async (t) => {
  const { types, requests } = mount(t)
  requests[0].resolve(page([7, 6]))
  await setImmediate()
  assert.equal(types.selected.value.id, 7)
  types.selectedId.value = 6
  const old = types.refreshData()
  types.filters.value = { keyword: '  level ', status: 1 }
  const latest = types.applyFilters()
  assert.deepEqual(requests[2].params, { keyword: 'level', status: 1, current: 1, size: 10 })
  requests[2].resolve(page([9, 6]))
  await latest
  requests[1].resolve(page([7]))
  await old
  assert.equal(types.selected.value.id, 6)
  const empty = types.applyFilters()
  requests[3].resolve(page([]))
  await empty
  assert.equal(types.selected.value, undefined)
})

test('deleting the last visible row goes back one page and creation selects the new type', async (t) => {
  const { types, requests } = mount(t)
  requests[0].resolve(page([12], 1, 11))
  await setImmediate()
  const next = types.handleCurrentChange(2)
  requests[1].resolve(page([2], 2, 11))
  await next
  assert.equal(types.selected.value.id, 2)
  const refresh = types.refreshAfterChange()
  requests[2].resolve(page([], 2, 10))
  await setImmediate()
  assert.equal(requests[3].params.current, 1)
  requests[3].resolve(page([12], 1, 10))
  await refresh
  assert.equal(types.selected.value.id, 12)
  types.filters.value = { keyword: 'old', status: 2 }
  const create = types.selectCreated(15)
  assert.deepEqual(types.filters.value, {})
  requests[4].resolve(page([16, 15, 12]))
  await create
  assert.equal(types.selected.value.id, 15)
})
