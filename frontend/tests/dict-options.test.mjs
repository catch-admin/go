import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  dictOption,
  dictTagType,
  fieldOptions
} from '../../plugins/system/web/components/dictOptions.ts'

const member = { value: '1', label: '会员', tag_type: 'primary', disabled: false }
const platinum = { value: '01', label: '白金', tag_type: 'success', disabled: true }
const options = [platinum, member]

test('fields keep server order and only show their own retired selections', () => {
  assert.deepEqual(fieldOptions(options), [member])
  assert.deepEqual(fieldOptions(options, '01'), [{ ...platinum, label: '白金（已停用）' }, member])
  assert.deepEqual(fieldOptions(options, '1'), [member])
  assert.equal(platinum.label, '白金')
})

test('multi-select can remove retired and missing values without changing shared options', () => {
  const selected = ['01', '0', '1']
  const items = fieldOptions(options, selected)
  assert.deepEqual(
    items.map((item) => item.value),
    ['01', '1', '0']
  )
  assert.deepEqual(items[2], { value: '0', label: '0（已失效）', tag_type: null, disabled: true })
  assert.deepEqual(fieldOptions(options, ['1']), [member])
  assert.deepEqual(selected, ['01', '0', '1'])
})

test('only supported dictionary styles reach the tag component', () => {
  assert.equal(dictTagType('success'), 'success')
  assert.equal(dictTagType('other'), undefined)
})

test('tags reflect the supplied options, including updated, missing and empty values', () => {
  assert.equal(dictOption(options, '01').label, '白金（已停用）')
  assert.equal(dictOption(options, '1').tag_type, 'primary')
  assert.equal(dictOption([], '01').label, '01（已失效）')
  assert.equal(dictOption([{ ...platinum, disabled: false }], '01').label, '白金')
  assert.equal(dictOption(options, null), undefined)
})
