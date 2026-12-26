import assert from 'node:assert/strict'
import { test } from 'node:test'
import { readParams, writeParams } from '../../plugins/system/web/pages/schedule/params.ts'

test('业务参数留空时仍提交空字符串，空字符串值和数字零会保留', () => {
  const empty = { key: '', type: '字符串', value: '' }
  assert.deepEqual(readParams('  ').rows, [])
  assert.equal(writeParams([empty]).json, '')
  assert.equal(writeParams([]).json, '')
  const { json } = writeParams([
    empty,
    { ...empty, key: 'name' },
    { key: 'days', type: '数字', value: '0' }
  ])
  assert.deepEqual(JSON.parse(json), { name: '', days: 0 })
})

test('从 JSON 回填键值对并重新提交时保留类型、嵌套结构和特殊键名', () => {
  const raw =
    '{"name":"007","days":30,"force":false,"tags":["a",1],"filter":{"id":2},"note":null,"__proto__":"ok"}'
  const { rows, formatted } = readParams(raw)
  assert.deepEqual(
    rows.map((row) => row.type),
    ['字符串', '数字', '布尔值', 'JSON', 'JSON', 'JSON', '字符串']
  )
  assert.deepEqual(JSON.parse(formatted), JSON.parse(raw))
  rows[2].value = 'true'
  const { json } = writeParams(rows)
  assert.equal(typeof json, 'string')
  assert.deepEqual(JSON.parse(json), { ...JSON.parse(raw), force: true })
})

test('错误指出参数所在行，重复键不会覆盖已有值', () => {
  const first = { key: 'days', type: '数字', value: '30' }
  assert.match(writeParams([first, first]).error, /第 2 行.*重复/)
  assert.match(writeParams([{ ...first, key: '' }]).error, /参数名/)
  for (const value of ['', 'abc', '01', 'null', 'true', '"30"']) {
    assert.match(writeParams([{ ...first, value }]).error, /第 1 行.*数字/)
  }
  assert.match(writeParams([{ key: 'filter', type: 'JSON', value: '[}' }]).error, /JSON/)
  assert.match(readParams('{"days":30,}').error, /JSON/)
})

test('顶层数组和标量保留在 JSON 模式，避免转换时改写大整数', () => {
  for (const json of ['[1,2]', '"text"', 'true', 'null', '123']) {
    const result = readParams(json)
    assert.ok(!result.error)
    assert.equal(result.rows, undefined)
    assert.deepEqual(JSON.parse(result.formatted), JSON.parse(json))
  }
  const big = readParams('{"id":9223372036854775807}')
  assert.ok(!big.error)
  assert.equal(big.rows, undefined)
  assert.equal(big.formatted, undefined)
  assert.match(
    writeParams([{ key: 'id', type: '数字', value: '9223372036854775807' }]).error,
    /安全范围/
  )
})

test('两种编辑方式都检查 16000 字符上限', () => {
  const row = { key: 'x', type: '字符串', value: '中'.repeat(15992) }
  const encoded = writeParams([row])
  assert.ok(!encoded.error)
  const decoded = readParams(encoded.json)
  assert.deepEqual(decoded.rows, [row])
  assert.equal(decoded.formatted, undefined)
  row.value += '文'
  assert.match(writeParams([row]).error, /16000/)
  assert.match(readParams(JSON.stringify({ x: row.value })).error, /16000/)
})
