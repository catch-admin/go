import assert from 'node:assert/strict'
import { mock, test } from 'node:test'

const adminRequest = { get: mock.fn(), page: mock.fn(), post: mock.fn(), put: mock.fn() }
mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest } })
mock.module('../src/store/modules/user.ts', { namedExports: { useUserStore: () => ({}) } })
mock.module('../src/locales/index.ts', { namedExports: { $t: (key) => key } })
const { getSystemConfig } = await import('../src/api/system.ts')
const { fetchLogin } = await import('../src/api/auth.ts')
const { getNotificationSummary } = await import('../src/api/notification.ts')
const { changePassword, updateProfile, getMyLoginLogs } = await import(
  '../../plugins/admin/web/api.ts'
)
const {
  getDictOptions,
  updateSettings,
  getLoginLogs,
  getSchedules,
  createSchedule,
  updateSchedule,
  setScheduleStatus,
  runSchedule,
  getScheduleRuns
} = await import('../../plugins/system/web/api.ts')

test('summary and dictionary lookups forward typed filters without converting keys', async () => {
  const { signal } = new AbortController()
  await getNotificationSummary(signal, { by_category: true })
  assert.deepEqual(adminRequest.get.mock.calls.at(-1).arguments[0], {
    url: '/user/notifications/summary',
    params: { by_category: true },
    signal,
    showErrorMessage: false
  })
  const params = { current_value: '01', current_values: ['0', '02'] }
  await getDictOptions('member_level', params, signal)
  assert.deepEqual(adminRequest.get.mock.calls.at(-1).arguments[0], {
    url: '/dict-options/member_level',
    params,
    signal
  })
})

test('login and password changes send credentials in the request body only', async () => {
  const login = { account: 'test', password: 'sample', captcha: 'fixture' }
  const change = {
    current_password: 'sample',
    password: 'updated',
    password_confirmation: 'updated'
  }
  await fetchLogin(login)
  await changePassword(change)
  assert.deepEqual(adminRequest.post.mock.calls[0].arguments[0], {
    url: '/auth/login',
    skipAuth: true,
    data: login,
    showErrorMessage: false
  })
  assert.deepEqual(adminRequest.put.mock.calls[0].arguments[0], {
    url: '/user/password',
    data: change
  })
})

test('schedules use page queries and keep the task params field inside the JSON body', async () => {
  const params = { current: 2, size: 10, keyword: 'demo' }
  const { signal } = new AbortController()
  await getSchedules(params, signal)
  assert.deepEqual(adminRequest.page.mock.calls[0].arguments[0], {
    url: '/schedules',
    params,
    signal
  })

  const data = {
    name: 'demo',
    handler: 'system.storage.check',
    cron: '0 9 * * *',
    params: '{"value":0}',
    status: 2
  }
  await createSchedule(data)
  await updateSchedule(4, data)
  assert.deepEqual(adminRequest.post.mock.calls.at(-1).arguments[0], { url: '/schedules', data })
  assert.deepEqual(adminRequest.put.mock.calls.at(-1).arguments[0], { url: '/schedules/4', data })
})

test('schedule filters use query strings and status changes use numeric JSON', async () => {
  await getSchedules({ current: 1, size: 10, status: 2 })
  assert.deepEqual(adminRequest.page.mock.calls.at(-1).arguments[0].params, {
    current: 1,
    size: 10,
    status: '2'
  })
  await setScheduleStatus(4, 1)
  assert.deepEqual(adminRequest.put.mock.calls.at(-1).arguments[0], {
    url: '/schedules/4/status',
    data: { status: 1 }
  })
})

test('manual execution uses the saved task and history accepts its own filters', async () => {
  await runSchedule(4)
  assert.deepEqual(adminRequest.post.mock.calls.at(-1).arguments[0], {
    url: '/schedules/4/runs',
    showErrorMessage: false
  })
  const params = { current: 1, size: 10, schedule_id: 4, trigger: 'manual', status: 'failed' }
  const { signal } = new AbortController()
  await getScheduleRuns(params, signal)
  assert.deepEqual(adminRequest.page.mock.calls.at(-1).arguments[0], {
    url: '/schedule-runs',
    params,
    signal
  })
})

test('profile updates send the selected avatar or an explicit reset in multipart data', async () => {
  const avatar = new File(['test'], 'avatar.png', { type: 'image/png' })
  const input = { username: 'reader', email: null, mobile: '13812345678' }
  await updateProfile({ ...input, avatar, remove_avatar: false })
  const { url, data } = adminRequest.put.mock.calls.at(-1).arguments[0]
  assert.equal(url, '/user/profile')
  assert.deepEqual([...data.keys()].sort(), ['avatar', 'mobile', 'username'])
  assert.equal(data.get('avatar').name, avatar.name)
  assert.equal(data.get('mobile'), input.mobile)

  await updateProfile({ ...input, mobile: null, remove_avatar: true })
  assert.deepEqual(Object.fromEntries(adminRequest.put.mock.calls.at(-1).arguments[0].data), {
    username: input.username,
    remove_avatar: 'true'
  })
})

test('personal and permission-scoped login logs use separate endpoints', async () => {
  const params = { current: 1, size: 10, status: 2, account: 'reader' }
  const { signal } = new AbortController()
  await getMyLoginLogs(params, signal)
  await getLoginLogs(params, signal)
  assert.deepEqual(
    adminRequest.page.mock.calls.slice(-2).map((call) => call.arguments[0]),
    [
      { url: '/user/login-logs', params, signal },
      { url: '/login-logs', params, signal }
    ]
  )
})

test('settings updates select the group in the path and send its fields directly', async () => {
  const data = {
    name: 'Team',
    logo: null,
    favicon: '',
    default_avatar: '',
    login_background: '',
    login_subtitle: '',
    copyright: '',
    recovery: '',
    announcement: ''
  }
  await updateSettings('basic', data)
  assert.deepEqual(adminRequest.put.mock.calls.at(-1).arguments[0], {
    url: '/settings/basic',
    data
  })
})

test('system config uses the signed-in endpoint without duplicate error messages', async () => {
  await getSystemConfig()
  assert.deepEqual(adminRequest.get.mock.calls.at(-1).arguments[0], {
    url: '/config',
    showErrorMessage: false
  })
})
