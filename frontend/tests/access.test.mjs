import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createApp, nextTick, reactive } from 'vue'
import pluginRoutes from '../../plugins/admin/web/route.ts'

mock.module('../src/router/routes/pluginRoutes.ts', { namedExports: { pluginRoutes } })

const user = reactive({ info: {} })
mock.module('../src/store/modules/user.ts', { namedExports: { useUserStore: () => user } })

const { useAction } = await import('../src/hooks/core/useAction.ts')
const { setupActionDirective } = await import('../src/directives/core/action.ts')
const { MenuProcessor } = await import('../src/router/core/MenuProcessor.ts')
const { RoutePermissionValidator } = await import('../src/router/core/RoutePermissionValidator.ts')

test('v-action and hasAction reflect exact grants, profile replacements, and binding changes', async () => {
  const app = createApp({})
  setupActionDirective(app)
  const directive = app.directive('action')
  const { hasAction } = useAction()
  const permission = 'permission.menus.update'
  const element = {
    toggleAttribute: (name, hidden) => {
      element[name] = hidden
    }
  }

  directive.beforeMount(element, { value: permission })
  assert.equal(element['data-action-denied'], true)

  user.info = { actions: [permission] }
  await nextTick()
  assert.equal(element['data-action-denied'], false)
  assert.equal(hasAction(permission), true)
  assert.equal(hasAction('update'), false)

  directive.updated(element, { oldValue: permission, value: 'permission.menus.store' })
  assert.equal(element['data-action-denied'], true)
  user.info.actions.push('permission.menus.store')
  await nextTick()
  assert.equal(element['data-action-denied'], false)

  user.info = {}
  await nextTick()
  assert.equal(element['data-action-denied'], true)
  directive.beforeUnmount(element)
  user.info = { actions: ['permission.menus.store'] }
  await nextTick()
  assert.equal(element['data-action-denied'], true)
})

test('missing navigation never enables local demo or management routes based on roles', () => {
  const processor = new MenuProcessor()
  for (const roles of [undefined, [], ['R_ADMIN'], ['R_SUPER']]) {
    user.info = { role_codes: roles }
    const menu = processor.getMenuList(user.info.menus)
    assert.deepEqual(
      menu.map((item) => item.name),
      ['Dashboard', 'UserCenter']
    )
    const allows = (path) => RoutePermissionValidator.hasPermission(path, menu)
    assert.equal(allows('/dashboard/console'), true)
    assert.equal(allows('/system/user-center'), true)
    assert.equal(allows('/system/excel-tasks'), false)
    assert.equal(allows('/system/user'), false)
    assert.equal(allows('/system/role'), false)
    assert.equal(allows('/system/menu'), false)
  }
})

test('the processor only uses the supplied navigation, regardless of cached grants', () => {
  user.info = {
    role_codes: ['R_SUPER'],
    menus: [
      { id: 1, type: 2, name: 'Old', path: '/old', component: '/old', meta: { title: 'Old' } }
    ]
  }
  const menu = new MenuProcessor().getMenuList([])
  assert.equal(RoutePermissionValidator.hasPermission('/old', menu), false)
})
