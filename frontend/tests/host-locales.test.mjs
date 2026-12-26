import assert from 'node:assert/strict'
import { test } from 'node:test'
import { nextTick } from 'vue'
import { catalogs } from '../src/locales/catalogs.ts'
import i18n, { $t, formatMenuTitle } from '../src/locales/index.ts'
import { kinds } from '../src/api/file.ts'
import { fileError } from '../src/utils/upload.ts'
import { useTableColumns } from '../src/hooks/core/useTableColumns.ts'

test('shared controls and active table columns switch language without resetting the user selection', async (t) => {
  const locale = i18n.global.locale
  t.after(() => {
    locale.value = 'zh'
  })
  const table = useTableColumns(() => [
    { prop: 'name', label: $t('attachment.name') },
    { prop: 'size', label: $t('attachment.size') }
  ])
  table.columnChecks.value[1].visible = false
  assert.equal(kinds.image, '图片')
  assert.equal(table.columns.value[0].label, '文件名称')
  assert.equal(fileError({ name: 'x', size: 2048 }, 1), '文件大小不能超过 1 KB')
  locale.value = 'en'
  await nextTick()
  assert.equal(kinds.image, 'Image')
  assert.deepEqual(
    table.columns.value.map((c) => c.label),
    ['File name']
  )
  assert.equal(table.columnChecks.value[1].label, 'Size')
  assert.equal(fileError({ name: 'x', size: 2048 }, 1), 'The file cannot exceed 1 KB')
  assert.equal($t('attachment.files', 1), '1 file')
  assert.equal($t('attachment.files', 2), '2 files')
  assert.equal(formatMenuTitle('自定义栏目'), '自定义栏目')
  assert.equal(formatMenuTitle('menus.login.title'), $t('menus.login.title'))
  locale.value = 'zh'
  await nextTick()
  assert.equal(table.columns.value[0].label, '文件名称')
})

test('built-in menu titles follow the selected language while custom labels stay unchanged', (t) => {
  const locale = i18n.global.locale
  t.after(() => {
    locale.value = 'zh'
  })
  for (const [path, zh] of Object.entries(catalogs)) {
    if (!path.endsWith('/zh-CN.json')) continue
    const en = catalogs[path.replace('zh-CN.json', 'en.json')]
    for (const [key, original] of Object.entries(zh)) {
      if (!key.startsWith('navigation.')) continue
      locale.value = 'en'
      assert.equal(formatMenuTitle(original), en[key], path + '#' + key)
      locale.value = 'zh'
      assert.equal(formatMenuTitle(original), original)
    }
  }
})
