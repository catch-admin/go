import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  describe,
  forecast,
  readRule,
  shiftTime,
  weekLabel,
  writeRule
} from '../../plugins/system/web/pages/schedule/cron.ts'

const start = Date.parse('2026-12-18T00:00:42Z')
function times(cron, between = [], now = start) {
  const plan = forecast(cron, between, now)
  assert.equal(plan.error, '')
  return plan.times.map((t) => new Date(t).toISOString().slice(0, 16))
}

test('可视化周期能回填且不会改变计划时间', () => {
  for (const offset of [0, 8]) {
    for (const cron of [
      '* * * * *',
      '*/5 * * * *',
      '15 * * * *',
      '10 */3 * * *',
      '30 23 * * *',
      '0 1 * * 1-5',
      '0 0 * * 6,7',
      '0 22 * * 1,3,7',
      '0 23 L * *',
      '15 6 31 * *'
    ]) {
      const rule = readRule(cron, offset)
      assert.notEqual(rule.period, '自定义')
      assert.deepEqual(times(writeRule(rule, offset)), times(cron))
    }
  }
  assert.equal(describe('0 1 * * MON-FRI', 8), '每周一至周五 09:00')
  assert.equal(describe('0 0 * * 1', 8), '每周一 08:00')
  assert.equal(describe('0 0 * * 1', 0), '每周一 00:00')
  assert.equal(describe('*/5 * * * *', 8), '每 5 分钟')
  assert.equal(readRule('*/7 * * * *', 8).period, '自定义')
  assert.equal(readRule('0 0 1,L * MON', 8).period, '自定义')
})

test('星期选择按周一至周日显示，快捷选择和手选使用同一格式', () => {
  assert.equal(weekLabel([1]), '周一')
  assert.equal(weekLabel([5, 3, 1]), '周一、三、五')
  assert.equal(weekLabel([5, 3, 1, 2, 4]), '周一至周五')
  assert.equal(weekLabel([7, 6]), '周六、日')
  assert.equal(weekLabel([1, 2, 3, 4, 5, 6, 7]), '每天')
  assert.equal(describe('0 1 * * 1-7', 8), '每天 09:00')
})

test('北京时间选周一凌晨和每月 1 日凌晨，UTC 正确回退到上周日和上月末', () => {
  const rule = readRule('0 1 * * 1', 8)
  rule.time = '07:30'
  assert.equal(writeRule(rule, 8), '30 23 * * 7')
  assert.equal(describe('30 23 * * 0', 8), '每周一 07:30')
  rule.days = []
  assert.equal(writeRule(rule, 8), '')
  rule.period = '每月'
  assert.equal(writeRule(rule, 8), '30 23 L * *')
  assert.equal(describe('30 23 L * *', 8), '每月 1 日 07:30')
  for (const date of ['29', '30', '31', 'L']) {
    rule.date = date
    assert.equal(writeRule(rule, 8), '')
  }
  assert.equal(readRule('0 23 28 * *', 8).period, '自定义')
})

test('预览按 UTC 分钟向后查找，支持名称、步长、列表和跨年', () => {
  assert.deepEqual(times('*/5 * * * *'), [
    '2026-12-18T00:05',
    '2026-12-18T00:10',
    '2026-12-18T00:15'
  ])
  assert.deepEqual(times('5/20 8-10 * JAN MON-FRI'), [
    '2027-01-01T08:05',
    '2027-01-01T08:25',
    '2027-01-01T08:45'
  ])
  assert.deepEqual(times('0 8 1,l * *'), [
    '2026-12-31T08:00',
    '2027-01-01T08:00',
    '2027-01-31T08:00'
  ])
  assert.deepEqual(times('0 9 20 * MON'), [
    '2026-12-20T09:00',
    '2026-12-21T09:00',
    '2026-12-28T09:00'
  ])
  assert.equal(times('0 0 L FEB *')[1], '2028-02-29T00:00')
  assert.deepEqual(times('0 0 29 FEB *'), [
    '2028-02-29T00:00',
    '2032-02-29T00:00',
    '2036-02-29T00:00'
  ])
})

test('限制时段支持跨午夜且含首尾，冲突时不生成误导性预览', () => {
  assert.equal(shiftTime('07:30', -8), '23:30')
  assert.equal(shiftTime('23:30', 8), '07:30')
  assert.deepEqual(times('0 * * * *', ['23:00', '01:00']), [
    '2026-12-18T01:00',
    '2026-12-18T23:00',
    '2026-12-19T00:00'
  ])
  assert.match(forecast('0 7 * * *', ['08:00', '12:00'], start).error, /时段/)
})

test('自定义表达式指出出错字段并识别不存在的日期', () => {
  for (const [cron, message] of [
    ['0 0 0 * * *', /5 段/],
    ['60 * * * *', /分钟/],
    ['* 25 * * *', /小时/],
    ['* * 0 * *', /日期/],
    ['* * * 13 *', /月份/],
    ['* * * * 8', /星期/],
    ['*/0 * * * *', /步长/],
    ['* * * * FRI-MON', /起点/],
    ['0 0 30 FEB *', /匹配日期/]
  ]) {
    const plan = forecast(cron, [], start)
    assert.match(plan.error, message)
    assert.deepEqual(plan.times, [])
  }
})

test('changing the schedule language preserves the expression and preview', async (t) => {
  const { default: i18n, formatMenuTitle } = await import('../src/locales/index.ts')
  const locale = i18n.global.locale
  t.after(() => {
    locale.value = 'zh'
  })
  const cron = '0 1 * * 1-5'
  const rule = readRule(cron, 8)
  const before = forecast(cron, [], start)
  locale.value = 'en'
  assert.equal(formatMenuTitle('登录日志'), 'Sign-in logs')
  assert.equal(describe(cron, 8), 'Mon to Fri at 09:00')
  assert.equal(describe('*/5 * * * *', 8), 'Every 5 minutes')
  assert.deepEqual(readRule(cron, 8), rule)
  assert.deepEqual(forecast(writeRule(rule, 8), [], start), before)
  locale.value = 'zh'
  assert.equal(describe(cron, 8), '每周一至周五 09:00')
})
