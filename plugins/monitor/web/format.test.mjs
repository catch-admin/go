import assert from 'node:assert/strict'
import { test } from 'node:test'
import { reactive } from 'vue'
import { formatMiB } from './format.ts'
import { isSampleDelayed, useSampleHistory } from './history.ts'

test('memory keeps fixed MiB units', () => {
  assert.equal(formatMiB(1572864), '1.5 MiB')
  assert.equal(formatMiB(0), '0.0 MiB')
  assert.equal(formatMiB(null), '—')
})

test('trend delay uses the configured number of minutes', () => {
  const asOf = '2026-01-01T00:10:00Z'
  assert.equal(isSampleDelayed(asOf, '2026-01-01T00:05:00Z', 5), false)
  assert.equal(isSampleDelayed(asOf, '2026-01-01T00:04:59Z', 5), true)
  assert.equal(isSampleDelayed(asOf, null, 5), false)
  assert.equal(isSampleDelayed(asOf, undefined, 5), false)
})

test('history distinguishes missing, empty, delayed and paused samples', () => {
  const props = reactive({ asOf: '2026-01-01T00:10:00Z' })
  const { samples, latest, delayed } = useSampleHistory(props)
  assert.equal(samples.value, null)
  assert.equal(delayed.value, false)
  props.sampling = { history: [], sampling_enabled: true, delay_minutes: 5 }
  assert.deepEqual(samples.value, [])
  assert.equal(delayed.value, false)
  props.sampling.history.push({ sampled_at: '2026-01-01T00:04:00Z' })
  assert.equal(latest.value, '2026-01-01T00:04:00Z')
  assert.equal(delayed.value, true)
  props.asOf = '2026-01-01T00:09:00Z'
  assert.equal(delayed.value, false)
  props.asOf = '2026-01-01T00:10:00Z'
  props.sampling.sampling_enabled = false
  assert.equal(delayed.value, false)
  props.sampling.history = null
  assert.equal(samples.value, null)
  assert.equal(latest.value, undefined)
})
