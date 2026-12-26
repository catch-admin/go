import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import axios from 'axios'

const api = { get: mock.fn(), post: mock.fn(), put: mock.fn() }
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest: api } })

const {
  bucketError,
  checkStorage,
  getStorageSettings,
  providerLabel,
  regionLabel,
  saveStorage,
  setDefault
} = await import('../../plugins/system/web/pages/setting/components/storage/storage.ts')
const { uploadFile, uploadImage } = await import('../src/api/upload.ts')
const files = await import('../../plugins/system/web/pages/file-center/files.ts')

const localProvider = { code: 'local', name: '本地存储', regions: [] }
const local = { id: 1, version: 4, provider: 'local', region: null, bucket: null }
const cloud = {
  id: 2,
  version: 7,
  name: '素材库',
  provider: 'cos',
  region: 'new-region',
  bucket: 'media-assets-1300000002',
  is_public: true,
  direct: false
}

test('storage settings use provider names, regions and endpoints from the server', async () => {
  const signal = new AbortController().signal
  const provider = {
    code: 'cos',
    name: '测试厂商',
    regions: [{ code: 'new-region', name: '新地域', endpoint: 'https://new-region.example.test' }]
  }
  api.get.mock.mockImplementation(async ({ url }) =>
    url === '/file-storages'
      ? [local, cloud]
      : [localProvider, provider, { code: 'empty', regions: [] }]
  )
  const { rows, providers } = await getStorageSettings(signal)
  assert.deepEqual(
    api.get.mock.calls.map((call) => call.arguments[0]),
    [
      { url: '/file-storages', signal },
      { url: '/file-storage-providers', signal }
    ]
  )
  assert.deepEqual(providers, [localProvider, provider])
  assert.deepEqual(rows[0], { ...local, bucket: '', region: '' })
  assert.equal(rows[1].is_public, true)
  assert.equal(regionLabel(rows[0], providers), '当前服务器')
  assert.equal(providerLabel(rows[1].provider, providers), provider.name)
  assert.equal(regionLabel(rows[1], providers), '新地域')
  assert.equal(regionLabel({ ...cloud, region: 'retired' }, providers), 'retired')
})

test('local visibility is sent on creation and omitted on edit', async () => {
  for (const action of ['create', 'edit']) {
    api.post.mock.mockImplementationOnce(async () => ({ check_id: 'checked', result: 'passed' }))
    const draft = { ...local, name: '合同', is_public: false, direct: true, bucket: 'previous' }
    if (action === 'create') Object.assign(draft, { id: 0, version: 0 })
    assert.equal(bucketError(draft, [local]), '')
    await checkStorage(action, draft, { access_key: 'unused', secret: 'unused' })
    assert.deepEqual(api.post.mock.calls.at(-1).arguments[0].data, {
      action,
      id: draft.id,
      version: draft.version,
      name: '合同',
      ...(action === 'create' && { provider: 'local', is_public: false })
    })
  }
})

test('private share requests send only the file ID and lifetime in minutes', async () => {
  api.get.mock.mockImplementationOnce(async () => 'https://example.test/document')
  const result = await files.shareFile(42, 60)
  assert.equal(result, 'https://example.test/document')
  const request = api.get.mock.calls.at(-1).arguments[0]
  assert.equal(axios.getUri(request), '/files/42/content?share_minutes=60')
  assert.equal(request.responseType, undefined)
})

test('file previews and attachments request binary content without sharing', async () => {
  for (const inline of [true, false]) {
    await files.content(42, inline)
    const request = api.get.mock.calls.at(-1).arguments[0]
    assert.equal(request.responseType, 'blob')
    assert.equal(
      axios.getUri(request),
      '/files/42/content?disposition=' + (inline ? 'inline' : 'attachment')
    )
  }
})

test('file center uses summary labels and supports accounts without summary access', () => {
  const summary = {
    write_name: '素材库',
    write_provider: 'cos',
    providers: [{ value: 'cos', label: '测试厂商' }]
  }
  assert.equal(files.uploadLocation(summary), '素材库 · 测试厂商')
  assert.equal(files.uploadLocation({ ...summary, write_provider: null }), '暂无可用存储')
  assert.equal(files.providerLabel('cos'), '腾讯云 COS')
  assert.equal(files.providerLabel('other'), 'other')
})

test('bucket checks allow editing an existing bucket and reject duplicates and bad names', () => {
  assert.equal(bucketError(cloud, [cloud]), '')
  assert.match(bucketError({ ...cloud, id: 0 }, [cloud]), /已配置/)
  assert.match(bucketError({ ...cloud, bucket: 'bad name' }, []), /小写字母/)
  assert.match(bucketError({ ...cloud, bucket: 'assets' }, []), /APPID/)
})

test('creating a storage sends credentials only to the initial check and saves its verified ID', async () => {
  const draft = { ...cloud, id: 0, version: 0 }
  const credentials = { access_key: 'fixture', secret: 'fixture-secret' }
  api.post.mock.mockImplementationOnce(async () => ({ check_id: 'verified', result: 'passed' }))
  const check = await checkStorage('create', draft, credentials)
  const start = api.post.mock.calls.at(-1).arguments[0]
  assert.equal(start.url, '/file-storage-checks')
  assert.deepEqual(start.data, { action: 'create', ...draft, ...credentials })
  await saveStorage('create', draft, check.check_id)
  assert.deepEqual(api.post.mock.calls.at(-1).arguments[0], {
    url: '/file-storages',
    data: { version: 0, check_id: 'verified' }
  })
})

test('editing a storage sends an explicit private flag with the connection check', async () => {
  api.post.mock.mockImplementationOnce(async () => ({ check_id: 'verified', result: 'passed' }))
  await checkStorage('edit', { ...cloud, is_public: false })
  assert.equal(api.post.mock.calls.at(-1).arguments[0].data.is_public, false)
})

for (const uploaded of [true, false]) {
  test('direct probe confirms ' + (uploaded ? 'success' : 'failure for cleanup'), async (t) => {
    const upload = {
      url: 'https://example.test/sample',
      headers: { 'x-sample': ['signed'] },
      sample: 'probe'
    }
    api.post.mock.mockImplementationOnce(async () => ({ check_id: 'pending', upload }))
    const result = { result: uploaded ? 'passed' : 'direct_failed' }
    api.put.mock.mockImplementationOnce(async () => result)
    const send = t.mock.method(globalThis, 'fetch', async () => {
      if (!uploaded) throw new TypeError('CORS')
      return { ok: true }
    })
    assert.deepEqual(await checkStorage('check', { ...cloud, direct: true }), result)
    const start = api.post.mock.calls.at(-1).arguments[0]
    assert.deepEqual(start.data, { action: 'check', id: cloud.id, version: cloud.version })
    const [url, options] = send.mock.calls[0].arguments
    assert.equal(url, upload.url)
    assert.equal(options.method, 'PUT')
    assert.equal(options.credentials, 'omit')
    assert.deepEqual([...options.headers], [['x-sample', 'signed']])
    assert.equal(new TextDecoder().decode(options.body), upload.sample)
    const finish = api.put.mock.calls.at(-1).arguments[0]
    assert.equal(finish.url, '/file-storage-checks/pending/completion')
    assert.deepEqual(finish.data, { uploaded })
  })
}

test('switching the default storage includes both versions', async () => {
  await setDefault(cloud, local)
  assert.deepEqual(api.put.mock.calls.at(-1).arguments[0], {
    url: '/file-storages/2/default',
    data: { version: 7, default_id: 1, default_version: 4 }
  })
})

test('host sends only the file and folder for both upload routes', async () => {
  const file = new File(['content'], 'photo.png')
  for (const image of [false, true]) {
    api.post.mock.mockImplementationOnce(async () => ({ id: 42 }))
    const progress = mock.fn()
    const upload = image ? uploadImage : uploadFile
    const saved = await upload(file, { folderId: 5, onProgress: progress })
    assert.equal(saved.id, 42)
    const input = api.post.mock.calls.at(-1).arguments[0]
    assert.equal(input.url, image ? '/upload/image' : '/upload/file')
    assert.equal(input.data.get('file'), file)
    assert.equal(input.data.get('folder_id'), '5')
    assert.deepEqual([...input.data.keys()].sort(), ['file', 'folder_id'])
    input.onUploadProgress({ progress: 0.7 })
    assert.equal(progress.mock.calls[0].arguments[0], 70)
  }
})

test('storage edits and status changes send only the checked reference, version and status', async () => {
  await saveStorage('edit', cloud, 'verified')
  await saveStorage('enable', cloud, 'confirmed')
  await saveStorage('disable', cloud, '')
  const url = '/file-storages/2'
  assert.deepEqual(
    api.put.mock.calls.slice(-3).map((call) => call.arguments[0]),
    [
      { url, data: { version: 7, check_id: 'verified' } },
      { url: url + '/status', data: { version: 7, check_id: 'confirmed', enabled: true } },
      { url: url + '/status', data: { version: 7, check_id: '', enabled: false } }
    ]
  )
})

test('moving to root sends zero and deletion sends only the selection', async () => {
  const ids = [8, 3]
  await files.moveFiles(ids, 0)
  await files.removeFiles(ids)
  assert.deepEqual(
    api.post.mock.calls.slice(-2).map((call) => call.arguments[0]),
    [
      { url: '/file-moves', data: { ids, folder_id: 0 } },
      { url: '/file-deletions', data: { ids } }
    ]
  )
})
