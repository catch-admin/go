import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { reactive } from 'vue'
import { bytes, formatDuration, formatPercent } from '../src/utils/format.ts'

const config = reactive({ timezone: 'Asia/Shanghai' })
mock.module('../src/store/modules/systemConfig.ts', {
  namedExports: { useSystemConfigStore: () => ({ config }) }
})
const { formatTime } = await import('../src/utils/time.ts')

test('file sizes retain the units used by the picker and file center', () => {
  assert.equal(bytes(0), '0 B')
  assert.equal(bytes(1536), '1.5 KB')
})

test('percentages are already scaled and distinguish zero from missing samples', () => {
  assert.equal(formatPercent(0), '0.0%')
  assert.equal(formatPercent(62.5), '62.5%')
  assert.equal(formatPercent(undefined), '—')
  assert.equal(formatPercent(null, '未采集'), '未采集')
})

test('login durations use exact localized units', () => {
  assert.equal(formatDuration(7 * 86400), '7天')
  assert.equal(formatDuration(7 * 86400, 'en'), '7 days')
  assert.equal(formatDuration(3661, 'en'), '1 hour 1 minute 1 second')
})

test('times follow the configured time zone and daylight saving time', () => {
  assert.equal(formatTime('2026-01-01T16:00:00Z', 'minute'), '00:00')
  config.timezone = 'UTC'
  assert.equal(formatTime('2026-01-01T16:00:00Z', 'minute'), '16:00')
  config.timezone = 'America/New_York'
  assert.equal(formatTime('2026-03-08T06:59:00Z', 'minute'), '01:59')
  assert.equal(formatTime('2026-03-08T07:00:00Z', 'minute'), '03:00')
})
