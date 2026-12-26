import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import i18n, { formatMenuTitle } from '../../../frontend/src/locales/index.ts'
import { sessionDuration, sessionStates } from './pages/online-user/types.ts'
mock.module('../../../frontend/src/store/modules/systemConfig.ts', {
  namedExports: { useSystemConfigStore: () => ({}) }
})
const { formatAlert } = await import('./pages/server/format.ts')

test('monitor labels and known alerts change language without modifying the server snapshot', (t) => {
  const locale = i18n.global.locale
  t.after(() => {
    locale.value = 'zh'
  })
  const alert = Object.freeze({
    code: 'cpu_usage',
    severity: 'critical',
    message: 'CPU',
    suggestion: 'check CPU'
  })
  const custom = { ...alert, code: 'custom_metric' }
  assert.equal(
    i18n.global.t('monitor.event.remark_too_long', { max: 3 }),
    '处置备注不能超过 3 个字符'
  )
  assert.equal(sessionStates.active, '近期观测')
  assert.equal(sessionDuration(3660), '1 小时 1 分钟')
  locale.value = 'en'
  assert.equal(formatMenuTitle('在线用户'), 'Online users')
  assert.equal(sessionStates.active, 'Recently seen')
  assert.equal(sessionDuration(3660), '1 h 1 min')
  assert.equal(formatAlert(alert).message, 'CPU usage reached the critical threshold')
  assert.equal(formatAlert(custom), custom)
  locale.value = 'zh'
  assert.equal(sessionStates.active, '近期观测')
})
