import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createRenderer } from 'vue'

mock.module('../src/locales/index.ts', { namedExports: { $t: (key) => key } })
const { HttpError } = await import('../src/utils/http/error.ts')
const { useFormDialog } = await import('../src/hooks/core/useFormDialog.ts')

// Mount a renderless component so Vue runs the same disposal hooks as a page.
const { createApp } = createRenderer({
  createComment: () => ({}),
  insert() {},
  remove() {}
})

function mountDialog(t) {
  let dialog
  const app = createApp({
    setup() {
      dialog = useFormDialog()
      return () => null
    }
  })
  app.mount({})
  const unmount = () => app.unmount()
  t?.after(unmount)
  return { dialog, unmount }
}

test('create with a parent stays in create mode, edit and close replace all state', (t) => {
  const { dialog } = mountDialog(t)
  assert.equal(dialog.visible.value, false)
  dialog.openCreate()
  assert.equal(dialog.visible.value, true)
  assert.equal(dialog.data.value, null)
  dialog.close()
  const parent = { id: 7 }
  dialog.openCreate({ parent })
  assert.equal(dialog.isEdit.value, false)
  assert.equal(dialog.data.value.parent, parent)
  dialog.close()
  const row = { id: 12 }
  dialog.openEdit(row)
  assert.equal(dialog.isEdit.value, true)
  assert.equal(dialog.data.value, row)
  dialog.close()
  assert.equal(dialog.visible.value, false)
  assert.equal(dialog.isEdit.value, false)
  assert.equal(dialog.data.value, null)
})

test('a slow department edit cannot reopen after a newer create dialog closed', async (t) => {
  const { dialog } = mountDialog(t)
  const old = Promise.withResolvers()
  const loader = mock.fn(() => old.promise)
  const edit = dialog.openEdit(loader)
  assert.equal(dialog.loading.value, true)
  assert.equal(dialog.visible.value, false)
  await dialog.openCreate(async () => ({ nodes: [], parentId: 4 }))
  assert.equal(loader.mock.calls[0].arguments[0].aborted, true)
  assert.equal(dialog.data.value.parentId, 4)
  assert.equal(dialog.isEdit.value, false)
  dialog.close()
  old.resolve({ department: { id: 3 } })
  await edit
  assert.equal(dialog.visible.value, false)
  assert.equal(dialog.data.value, null)
})

test('a late detail response cannot replace the last selected row', async (t) => {
  const { dialog } = mountDialog(t)
  const first = Promise.withResolvers()
  const load = mock.fn(() => first.promise)
  const pending = dialog.openEdit(load)
  await dialog.openEdit(async () => ({ id: 2 }))
  assert.equal(load.mock.calls[0].arguments[0].aborted, true)
  first.resolve({ id: 1 })
  await pending
  assert.equal(dialog.data.value.id, 2)
})

test('an outdated failure leaves the newer loader running and the latest result wins', async (t) => {
  const { dialog } = mountDialog(t)
  const first = Promise.withResolvers()
  const second = Promise.withResolvers()
  const create = dialog.openCreate(() => first.promise)
  const edit = dialog.openEdit(() => second.promise)
  first.reject(new Error('stale'))
  await create
  assert.equal(dialog.loading.value, true)
  second.resolve({ id: 2 })
  await edit
  assert.equal(dialog.loading.value, false)
  assert.equal(dialog.isEdit.value, true)
  assert.equal(dialog.data.value.id, 2)
})

test('closing or unmounting invalidates a pending request even if it ignores abort', async () => {
  const { dialog, unmount } = mountDialog()
  const request = Promise.withResolvers()
  const load = mock.fn(() => request.promise)
  const first = dialog.openEdit(load)
  dialog.close()
  assert.equal(load.mock.calls[0].arguments[0].aborted, true)
  assert.equal(dialog.loading.value, false)
  const second = dialog.openCreate(load)
  unmount()
  assert.equal(load.mock.calls[1].arguments[0].aborted, true)
  request.resolve({ id: 1 })
  await Promise.all([first, second])
  assert.equal(dialog.visible.value, false)
})

test('a failed detail request leaves the form closed and unexpected errors propagate', async (t) => {
  const { dialog } = mountDialog(t)
  await dialog.openEdit(async () => {
    throw new HttpError('missing', 404)
  })
  assert.equal(dialog.visible.value, false)
  assert.equal(dialog.loading.value, false)
  await assert.rejects(
    dialog.openEdit(async () => {
      throw new Error('invalid detail')
    }),
    /invalid detail/
  )
  assert.equal(dialog.loading.value, false)
})
