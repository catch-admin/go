import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createPinia } from 'pinia'
import { MenuType } from '../src/types/menu/index.ts'
import {
  initialSection,
  maskAddress,
  operationTitle,
  pendingTasks,
  selectedMenus,
  shortcutMenus
} from '../../plugins/admin/web/pages/dashboard/modules/workbench.ts'

test('工作台仅列出需纠正、执行失败与尚未完成的任务，保留组内顺序', () => {
  const tasks = [
    { id: 7, status: 2, type: 'import', failed: 3 },
    { id: 6, status: 3, type: 'export', can_download: true },
    { id: 5, status: 3, type: 'import', failed: 4, file_expired: true },
    { id: 4, status: 3, type: 'import', failed: 0 },
    { id: 3, status: 4, type: 'export', error: '不可用' },
    { id: 2, status: 1, type: 'import' },
    { id: 1, status: 3, type: 'import', failed: 1, can_download: true }
  ]
  const result = pendingTasks(tasks)
  assert.deepEqual(
    result.tasks.map((t) => t.id),
    [5, 3, 1, 7, 2]
  )
  assert.equal(result.followUp, 3)
  assert.equal(result.running, true)
  assert.equal(pendingTasks([tasks[1], tasks[2]]).running, false)
  assert.deepEqual(pendingTasks([]).tasks, [])
})

test('没有待办时保留最近完成记录，不计入待办', () => {
  const completed = Array.from({ length: 4 }, (_, id) => ({
    id,
    status: 3,
    type: 'export',
    can_download: true
  }))
  const result = pendingTasks(completed)
  assert.equal(result.tasks.length, 0)
  assert.deepEqual(result.recent, completed.slice(0, 3))
})

test('首屏依次关注严重事件、需跟进任务、未读消息和执行中的任务', () => {
  const input = { urgent: true, followUp: 2, unread: 5, running: true, events: 3 }
  assert.equal(initialSection(input), 'events')
  input.urgent = false
  assert.equal(initialSection(input), 'tasks')
  input.followUp = 0
  assert.equal(initialSection(input), 'messages')
  input.unread = 0
  assert.equal(initialSection(input), 'tasks')
  input.running = false
  assert.equal(initialSection(input), 'events')
  input.events = 0
  assert.equal(initialSection(input), 'tasks')
})

test('快捷入口只从可见、已注册的内部页面中选择，过期授权和重复偏好不会恢复入口', () => {
  const page = (name, type = MenuType.Page) => ({
    name,
    path: '/' + name,
    type,
    meta: { title: name }
  })
  const grants = [
    { ...page('Dashboard'), type: undefined },
    { ...page('hidden', MenuType.Directory), meta: { isHide: true }, children: [page('secret')] },
    {
      ...page('System', MenuType.Directory),
      children: [
        page('admin'),
        page('external', MenuType.External),
        { ...page('link'), meta: { link: 'https://example.test' } },
        { ...page('embedded'), meta: { isIframe: true } },
        page('iframe', MenuType.Iframe),
        page('detail/:id'),
        page('missing'),
        page('role'),
        page('files')
      ]
    }
  ]
  const pages = shortcutMenus(grants, (name) => name !== 'missing')
  assert.deepEqual(
    pages.map((p) => p.name),
    ['admin', 'role', 'files']
  )
  assert.deepEqual(
    selectedMenus(pages, ['files', 'secret', 'files', 'admin']).map((p) => p.name),
    ['files', 'admin']
  )
  assert.deepEqual(selectedMenus(pages, ['removed']), pages)
  assert.equal(
    selectedMenus(
      Array.from({ length: 10 }, (_, i) => page('p' + i)),
      []
    ).length,
    6
  )
  assert.deepEqual(selectedMenus([], ['admin']), [])
})

test('默认入口优先常用业务，用户的自定义排序优先于推荐', () => {
  const pages = ['Menus', 'FileCenter', 'Role', 'Department', 'Custom'].map((name) => ({ name }))
  assert.deepEqual(
    selectedMenus(pages, []).map((p) => p.name),
    ['Role', 'FileCenter', 'Menus', 'Department', 'Custom']
  )
  assert.deepEqual(
    selectedMenus(pages, ['Custom', 'Menus']).map((p) => p.name),
    ['Custom', 'Menus']
  )
})

test('登录来源脱敏，操作日志区分任务提交和执行结果，未知动作保留名称', () => {
  assert.equal(maskAddress('192.0.2.8'), '192.0.2.*')
  assert.equal(maskAddress('2001:db8:8888:9::1'), '2001:db8:8888:…')
  assert.equal(maskAddress('::1'), '::…')
  assert.equal(operationTitle('permission.positions.export'), '提交岗位导出')
  assert.equal(operationTitle('monitor.audit.handle'), '处置审计事件')
  assert.equal(operationTitle('permission.menus.index'), '查看菜单列表')
  assert.equal(operationTitle('permission.roles.show'), '查看角色详情')
  assert.equal(operationTitle('permission.files.move'), '移动文件')
  assert.equal(operationTitle('custom.review.inspect'), 'custom.review.inspect')
})

test('未打开顶部消息面板时，工作台也能单独标记通知，退出后清除计数', async () => {
  const put = mock.fn(async () => ({ id: 42, read_at: 'now' }))
  const get = mock.fn(async () => ({ latest_id: 43, unread_count: 1 }))
  mock.module('../src/utils/http/index.ts', { namedExports: { adminRequest: { get, put } } })
  const { useNotificationStore } = await import('../src/store/modules/notification.ts')
  const inbox = useNotificationStore(createPinia())
  assert.equal(inbox.summaryReady, false)
  await inbox.read({ id: 42, read_at: null, data: { task_id: 123 } })
  assert.equal(put.mock.calls[0].arguments[0].url, '/user/notifications/42/read')
  assert.equal(inbox.unreadCount, 1)
  assert.equal(inbox.summaryReady, true)
  assert.deepEqual(inbox.items, [])
  inbox.reset()
  assert.equal(inbox.summaryReady, false)
  assert.equal(inbox.unreadCount, 0)
})
