import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createRenderer, nextTick, ref } from 'vue'
import { uploadError } from '../src/utils/upload.ts'

const get = mock.fn()
const post = mock.fn()
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest: { get, post } } })
const { getFile, getFileContent } = await import('../src/api/upload.ts')
const { useUpload, uploadFields } = await import(
  '../src/components/core/forms/file-upload/useUpload.ts'
)

const file = (name, size = 1, type = '') => new File([new Uint8Array(size)], name, { type })

test('the configured image limits also apply to the general file picker', () => {
  const policy = {
    file_kb: 2,
    image_kb: 1,
    extensions: ['png', 'txt'],
    image_extensions: ['png']
  }
  assert.match(uploadError(file('a.png'), undefined, true), /未加载/)
  assert.match(uploadError(file('empty.txt', 0), policy, false), /不能为空/)
  assert.match(uploadError(file('a'.repeat(252) + '.txt'), policy, false), /255/)
  assert.match(uploadError(file('a.jpg'), policy, true), /格式/)
  assert.match(uploadError(file('a.txt'), policy, true), /图片格式/)
  assert.match(uploadError(file('a.txt', 1, 'image/png'), policy, false), /图片格式/)
  assert.equal(uploadError(file('a.txt', 2048), policy, false), undefined)
  for (const image of [true, false]) {
    assert.equal(uploadError(file('a.PNG', 1024), policy, image), undefined)
    assert.match(uploadError(file('a.png', 1025), policy, image), /1 KB/)
  }
})

test('existing files use authenticated metadata and inline binary requests', async () => {
  const { signal } = new AbortController()
  await getFile(42, signal)
  await getFileContent(42, signal)
  const [info, preview] = get.mock.calls.map(({ arguments: [input] }) => input)
  assert.equal(info.url, '/files/42')
  assert.equal(preview.url, '/files/42/content')
  assert.equal(preview.responseType, 'blob')
  assert.deepEqual(preview.params, { disposition: 'inline' })
  assert.equal(preview.signal, signal)
})

const { createApp } = createRenderer({ createComment: () => ({}), insert() {}, remove() {} })
function mount(t, props, initial) {
  const model = ref(initial)
  const emit = mock.fn()
  const fields = new Set()
  const requests = []
  post.mock.mockImplementation((input) => {
    const task = Promise.withResolvers()
    requests.push({ ...task, ...input })
    return task.promise
  })
  let control
  const app = createApp({
    setup() {
      control = useUpload(props, model, emit)
      return () => null
    }
  })
  app.provide(uploadFields, fields)
  app.mount({})
  t.after(() => app.unmount())
  return { ...control, field: [...fields][0], model, emit, requests }
}

test('files keep selection order across concurrent uploads and removals', async (t) => {
  const { add, remove, entries, requests, model, field, emit } = mount(
    t,
    { multiple: true, folderId: 5 },
    ['files/old.txt']
  )
  for (const name of ['a', 'b', 'c', 'd']) add(file(name + '.txt'))
  assert.equal(requests.length, 3)
  assert.equal(requests[0].url, '/upload/file')
  assert.equal(requests[0].data.get('folder_id'), '5')
  assert.equal(requests[0].data.get('file').name, 'a.txt')
  requests[0].onUploadProgress({ progress: 0.76 })
  assert.equal(entries.value[1].progress, 76)
  requests[1].resolve({ id: 30, path: 'files/b.txt' })
  await nextTick()
  assert.equal(requests.length, 4)
  assert.ok(field.uploading)
  remove(entries.value[3])
  assert.ok(requests[2].signal.aborted)
  requests[2].resolve({ id: 55, path: 'files/c.txt' })
  requests[3].resolve({ id: 8, path: 'files/d.txt' })
  requests[0].resolve({ id: 42, path: 'files/a.txt' })
  await nextTick()
  assert.deepEqual(model.value, ['files/old.txt', 'files/a.txt', 'files/b.txt', 'files/d.txt'])
  assert.equal(field.uploading, false)
  remove(entries.value[0])
  assert.deepEqual(model.value, ['files/a.txt', 'files/b.txt', 'files/d.txt'])
  assert.deepEqual(emit.mock.calls.at(-1).arguments, ['remove', 'files/old.txt'])
})

test('a failed replacement keeps the selected image until retry succeeds', async (t) => {
  const { add, entries, requests, retry, remove, model, emit } = mount(
    t,
    { image: true },
    'images/old.png'
  )
  add(file('cover.png'))
  assert.equal(requests[0].url, '/upload/image')
  assert.equal(requests[0].data.get('folder_id'), '0')
  const failure = new Error('上传失败')
  requests[0].reject(failure)
  await nextTick()
  assert.equal(model.value, 'images/old.png')
  assert.deepEqual(emit.mock.calls[0].arguments, ['error', failure])
  retry(entries.value[1])
  const saved = {
    id: 8,
    original_name: 'cover.png',
    path: 'images/cover.png',
    is_public: true,
    url: 'https://cdn.example.test/images/cover.png'
  }
  requests[1].resolve(saved)
  await nextTick()
  assert.deepEqual(emit.mock.calls.at(-1).arguments, ['success', saved])
  assert.equal(model.value, 'images/cover.png')
  assert.equal(entries.value[0].saved.url, saved.url)
  assert.equal(entries.value.length, 1)
  remove(entries.value[0])
  assert.equal(model.value, undefined)
})

test('reset and switching records revoke pending uploads, including late results', async (t) => {
  const { add, requests, entries, model, field, emit } = mount(t, {}, 'files/old.txt')
  add(file('old.txt'))
  field.reset()
  assert.ok(requests[0].signal.aborted)
  add(file('new.txt'))
  model.value = 'files/new.txt'
  await nextTick()
  assert.ok(requests[1].signal.aborted)
  for (const request of requests) request.resolve({ id: 100, path: 'files/late.txt' })
  await nextTick()
  assert.equal(field.uploading, false)
  assert.equal(entries.value[0].path, 'files/new.txt')
  assert.equal(model.value, 'files/new.txt')
  assert.equal(emit.mock.callCount(), 0)
})

test('editor uploads use the admin image endpoint and insert only public URLs', async () => {
  const { uploadEditorImage } = await import('../src/components/core/forms/wang-editor/upload.ts')
  const insert = mock.fn()
  const image = file('sample.png', 12, 'image/png')
  const publicImage = { original_name: 'sample.png', url: '/storage/images/1.png' }
  post.mock.mockImplementationOnce(async () => publicImage)
  await uploadEditorImage(image, insert)
  const request = post.mock.calls.at(-1).arguments[0]
  assert.equal(request.url, '/upload/image')
  assert.equal(request.data.get('file'), image)
  assert.deepEqual(insert.mock.calls[0].arguments, [publicImage.url, publicImage.original_name, ''])

  post.mock.mockImplementationOnce(async () => ({ ...publicImage, url: null }))
  await assert.rejects(uploadEditorImage(image, insert), /未提供公开地址/)
  assert.equal(insert.mock.callCount(), 1)
})
