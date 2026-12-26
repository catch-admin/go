import assert from 'node:assert/strict'
import { mock, test } from 'node:test'

const adminRequest = { get: mock.fn(), page: mock.fn() }
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest } })
const { listFiles, getSummary, selectedAttachments } = await import(
  '../src/components/core/forms/attachment-picker/attachments.ts'
)

test('attachment browsing uses the existing file center filters', async () => {
  const { signal } = new AbortController()
  const filter = { scope: 'self' }
  const page = { ...filter, current: 2, size: 8, kind: 'image', folder_id: '0' }
  await getSummary(filter, signal)
  await listFiles(page, signal)
  assert.deepEqual(adminRequest.get.mock.calls[0].arguments[0], {
    url: '/files/summary',
    params: filter,
    signal,
    showErrorMessage: false
  })
  assert.deepEqual(adminRequest.page.mock.calls[0].arguments[0], {
    url: '/files',
    params: page,
    signal
  })
})

test('only confirmed files need detail requests and their paths keep selection order', async () => {
  const { signal } = new AbortController()
  adminRequest.get.mock.resetCalls()
  adminRequest.get.mock.mockImplementation(async ({ url }) => ({
    object_key: 'images/' + url.split('/').pop() + '.png'
  }))
  const files = await selectedAttachments([{ id: 8 }, { id: 3 }], signal)
  assert.deepEqual(
    files.map((file) => file.object_key),
    ['images/8.png', 'images/3.png']
  )
  assert.deepEqual(
    adminRequest.get.mock.calls.map((call) => call.arguments[0]),
    [
      { url: '/files/8', signal },
      { url: '/files/3', signal }
    ]
  )
})
