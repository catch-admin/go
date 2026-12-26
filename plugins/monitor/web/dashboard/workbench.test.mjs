import assert from 'node:assert/strict'
import { test } from 'node:test'
import { minuteSeries, riskLabel } from './workbench.ts'

test('风险提醒优先显示严重事件，分页截断时只使用已授权的汇总计数', () => {
  const data = [{ level: 'high' }, { level: 'critical' }]
  assert.equal(riskLabel({ data, total: 2 }), '严重 1')
  assert.equal(riskLabel({ data: data.slice(0, 1), total: 1 }), '高风险 1')
  assert.equal(riskLabel({ data, total: 6 }), '')
  assert.equal(riskLabel({ data, total: 6 }, { high: 3, critical: 2 }), '严重 2')
  assert.equal(riskLabel({ data: [], total: 0 }), '')
})

test('按采样分钟对齐指标，缺失保留断点，零值仍然有效', () => {
  const samples = [
    { sampled_at: '2026-12-17T02:00:15Z', cpu_percent: 0, memory_percent: 32 },
    { sampled_at: '2026-12-17T02:02:03Z', cpu_percent: 15, memory_percent: null }
  ]
  const values = (metric) =>
    minuteSeries('2026-12-17T10:03:30+08:00', 4, samples, metric).map((p) => p.value)
  assert.deepEqual(values('cpu_percent'), [0, null, 15, null])
  assert.deepEqual(values('memory_percent'), [32, null, null, null])
  assert.deepEqual(values('disk_percent'), [null, null, null, null])
})
