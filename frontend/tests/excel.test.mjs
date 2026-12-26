import assert from 'node:assert/strict'
import { mock, test } from 'node:test'

const get = mock.fn()
const post = mock.fn()
const page = mock.fn()
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest: { get, post, page } } })
const {
  downloadTemplate,
  excelFileError,
  importExcel,
  exportExcel,
  getExcelTasks,
  downloadExcelTask
} = await import('../src/api/excel.ts')

test('Excel selection follows configured extensions and accepts the exact upload limit', () => {
  const policy = { extensions: ['xlsx'], file_kb: 1 }
  const file = new File([new Uint8Array(1024)], 'input.XLSX')
  assert.equal(excelFileError(file, policy), undefined)
  assert.match(excelFileError(file, { ...policy, extensions: ['xls'] }), /未允许/)
  assert.match(excelFileError(new File(['x'], 'input.xls'), policy), /XLSX/)
  assert.match(excelFileError(new File([], 'empty.xlsx'), policy), /不能为空/)
  assert.match(excelFileError(new File(['x'], 'a'.repeat(251) + '.xlsx'), policy), /255/)
  assert.match(excelFileError(new File([file, 'x'], 'large.xlsx'), policy), /1 KB/)
})

test('Excel uses the admin resource path for template, upload and filtered export', async () => {
  await downloadTemplate('positions')
  assert.deepEqual(get.mock.calls[0].arguments[0], {
    url: '/positions/template',
    responseType: 'blob'
  })

  const file = new File(['sample'], 'positions.xlsx')
  await importExcel('positions', file)
  const upload = post.mock.calls[0].arguments[0]
  assert.equal(upload.url, '/positions/import')
  assert.equal(upload.data.get('file'), file)

  await exportExcel('monitor/audit-events', { status: 1 })
  assert.deepEqual(post.mock.calls[1].arguments[0], {
    url: '/monitor/audit-events/export',
    data: { status: 1 }
  })
  await exportExcel('positions')
  assert.deepEqual(post.mock.calls[2].arguments[0], { url: '/positions/export', data: {} })
})

test('Excel task history uses pagination and downloads the result as a file', async () => {
  const params = { current: 2, size: 10 }
  const { signal } = new AbortController()
  await getExcelTasks(params, signal)
  assert.deepEqual(page.mock.calls[0].arguments[0], { url: '/excel-tasks', params, signal })
  await downloadExcelTask(7)
  assert.deepEqual(get.mock.calls.at(-1).arguments[0], {
    url: '/excel-tasks/7/download',
    responseType: 'blob'
  })
})
