import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { getFirstMenuPath } from '../src/utils/navigation/route.ts'
import { IframeRouteManager } from '../src/router/core/IframeRouteManager.ts'
import pluginRoutes from '../../plugins/admin/web/route.ts'

mock.module('../src/router/routes/pluginRoutes.ts', { namedExports: { pluginRoutes } })

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/auth/login', name: 'Login', component: {}, meta: { isPublic: true } },
    { path: '/:pathMatch(.*)*', name: 'Exception404', component: {} }
  ]
})
const user = {
  isLogin: true,
  accessToken: 'first',
  setUserInfo(info) {
    this.info = info
  },
  checkAndClearWorktabs() {}
}
const profile = mock.fn()
const systemInfo = { name: 'Default' }
const config = mock.fn(async () => ({ basic: { name: 'Team' }, login: { methods: ['email'] } }))
mock.module('../src/config/index.ts', { defaultExport: { systemInfo } })
const stub = (file, namedExports) => mock.module(`../src/${file}.ts`, { namedExports })
stub('api/auth', { fetchGetUserInfo: profile })
stub('api/system', { getSystemConfig: config })
stub('router/index', { router, HOME_PAGE_PATH: '' })
stub('store/modules/user', { useUserStore: () => user })
stub('store/modules/setting', { useSettingStore: () => ({}) })
stub('utils/index', { getFirstMenuPath })
stub('utils/navigation/index', { setWorktab() {} })
stub('utils/router', { setPageTitle() {} })
stub('utils/ui/index', { loadingService: { showLoading() {}, hideLoading() {} } })
stub('utils/http/error', { isHttpError: () => true })
stub('router/core/ComponentLoader', {
  ComponentLoader: class {
    load() {
      return {}
    }
    loadLayout() {
      return {}
    }
    loadIframe() {
      return {}
    }
  }
})
Object.defineProperty(globalThis, 'localStorage', { value: {} })
setActivePinia(createPinia())
const { useWorktabStore } = await import('../src/store/modules/worktab.ts')
const { useMenuStore } = await import('../src/store/modules/menu.ts')
const { useSystemConfigStore } = await import('../src/store/modules/systemConfig.ts')
const settings = useSystemConfigStore()
const { setupBeforeEachGuard, refreshRoutes, resetRouterState } = await import(
  '../src/router/guards/beforeEach.ts'
)
setupBeforeEachGuard(router)
const menu = {
  id: 1,
  type: 2,
  name: 'Menus',
  path: '/system/menu',
  component: '/plugins/admin/menu',
  meta: { title: '菜单管理' }
}
const frame = {
  id: 2,
  type: 4,
  name: 'Docs',
  path: '/outside/iframe/docs',
  meta: { title: 'Docs', link: 'https://example.org/docs' }
}
const empty = { role_codes: [], actions: [], menus: [] }

test('refresh keeps the current URL, replaces grants and removes stale routes, tabs and iframes', async () => {
  profile.mock.mockImplementationOnce(async () => ({ ...empty, menus: [menu, frame] }))
  await router.push('/system/menu?q=role#list')
  const tabs = useWorktabStore()
  tabs.opened = [menu, frame]
  const store = useMenuStore()
  assert.equal(router.currentRoute.value.name, 'Menus')
  assert.equal(IframeRouteManager.getInstance().findByPath(frame.path).meta.link, frame.meta.link)
  assert.equal(systemInfo.name, 'Team')
  assert.deepEqual(settings.login.methods, ['email'])
  assert.equal(config.mock.callCount(), 1)

  const renamed = { ...menu, meta: { title: '新菜单' } }
  const next = { ...empty, actions: ['permission.menus.index'], menus: [renamed] }
  profile.mock.mockImplementationOnce(async () => next)
  await refreshRoutes(router)
  assert.equal(router.currentRoute.value.fullPath, '/system/menu?q=role#list')
  assert.equal(router.currentRoute.value.meta.title, '新菜单')
  assert.equal(router.hasRoute('Docs'), false)
  assert.equal(IframeRouteManager.getInstance().findByPath(frame.path), undefined)
  assert.deepEqual(user.info.actions, next.actions)
  assert.deepEqual(
    tabs.opened.map((t) => t.name),
    ['Menus']
  )
  assert.equal(store.menuList.at(-1).meta.title, '新菜单')
  assert.equal(router.resolve('/system/user-center').name, 'UserCenter')

  profile.mock.mockImplementationOnce(async () => empty)
  await refreshRoutes(router)
  assert.equal(router.currentRoute.value.name, 'Console')
  assert.equal(router.resolve(menu.path).name, 'Exception404')
  assert.deepEqual(user.info.actions, [])
  assert.equal(tabs.opened.length, 0)
  assert.equal(router.hasRoute('Menus'), false)
  assert.equal(router.resolve('/system/user-center').name, 'UserCenter')
  assert.equal(config.mock.callCount(), 1)
})

test('a late refresh cannot remove a newly added iframe', async () => {
  const slow = Promise.withResolvers()
  profile.mock.mockImplementationOnce(() => slow.promise)
  const previous = refreshRoutes(router)

  const added = { ...frame, name: '' }
  profile.mock.mockImplementationOnce(async () => ({ ...empty, menus: [menu, added] }))
  await refreshRoutes(router)
  slow.resolve({ ...empty, menus: [menu] })
  await previous

  await router.push(added.path)
  assert.equal(router.currentRoute.value.name, `Menu:${added.id}`)
  assert.equal(IframeRouteManager.getInstance().findByPath(added.path).meta.link, added.meta.link)
})

test('a failed refresh or an account change leaves the current navigation untouched', async () => {
  const current = { ...empty, menus: [menu] }
  profile.mock.mockImplementationOnce(async () => current)
  await refreshRoutes(router)

  profile.mock.mockImplementationOnce(async () => {
    throw new Error('unavailable')
  })
  await refreshRoutes(router)
  assert.equal(router.hasRoute('Menus'), true)
  assert.equal(user.info, current)

  profile.mock.mockImplementationOnce(async () => empty)
  const previous = refreshRoutes(router)
  user.accessToken = 'second'
  await previous
  assert.equal(user.info, current)
  assert.equal(router.hasRoute('Menus'), true)
})

async function logout() {
  user.isLogin = false
  user.accessToken = ''
  resetRouterState()
  assert.equal(settings.config, undefined)
  assert.equal(systemInfo.name, 'Default')
  await router.push({ name: 'Login' })
}

test('immediate sign-in reloads the new menu and the first click works without a reload', async () => {
  profile.mock.mockImplementationOnce(async () => ({ ...empty, menus: [frame] }))
  await refreshRoutes(router)
  await logout()
  assert.equal(router.hasRoute('Docs'), false)
  assert.deepEqual(useMenuStore().menuList, [])

  user.isLogin = true
  user.accessToken = 'new'
  profile.mock.mockImplementationOnce(async () => ({ ...empty, menus: [menu] }))
  await router.replace('/')
  assert.equal(router.currentRoute.value.name, 'Console')
  await router.push(menu.path)
  assert.equal(router.currentRoute.value.name, 'Menus')
  assert.equal(useMenuStore().menuList.at(-1).name, 'Menus')
})

test('an earlier sign-in cannot overwrite the new session when its profile arrives late', async () => {
  await logout()
  const started = Promise.withResolvers()
  const slow = Promise.withResolvers()
  user.isLogin = true
  user.accessToken = 'slow'
  const oldConfig = Promise.withResolvers()
  config.mock.mockImplementationOnce(() => oldConfig.promise)
  profile.mock.mockImplementationOnce(() => {
    started.resolve()
    return slow.promise
  })
  const previous = router.replace('/')
  await started.promise
  await logout()
  user.isLogin = true
  user.accessToken = 'next'
  const current = { ...empty, menus: [menu] }
  profile.mock.mockImplementationOnce(async () => current)
  await router.replace(menu.path)
  oldConfig.resolve({ basic: { name: 'Old' } })
  slow.resolve({ ...empty, menus: [frame] })
  await previous
  assert.equal(settings.basic.name, 'Team')
  assert.equal(systemInfo.name, 'Team')
  assert.equal(user.info, current)
  assert.equal(router.currentRoute.value.name, 'Menus')
  assert.equal(router.hasRoute('Docs'), false)
})

test('a second navigation during login shares the request and opens the last target', async () => {
  await logout()
  user.isLogin = true
  user.accessToken = 'concurrent'
  const slow = Promise.withResolvers()
  const calls = profile.mock.callCount()
  const configCalls = config.mock.callCount()
  profile.mock.mockImplementationOnce(() => slow.promise)
  const home = router.replace('/')
  await new Promise(setImmediate)
  assert.equal(config.mock.callCount(), configCalls + 1)
  const click = router.push(menu.path + '?q=role#list')
  await new Promise(setImmediate)
  slow.resolve({ ...empty, menus: [menu] })
  await Promise.all([home, click])
  assert.equal(profile.mock.callCount(), calls + 1)
  assert.equal(config.mock.callCount(), configCalls + 1)
  assert.equal(router.currentRoute.value.fullPath, '/system/menu?q=role#list')
  assert.equal(router.currentRoute.value.name, 'Menus')
})

test('only the latest configuration applies and a failed refresh preserves it', async () => {
  const slow = Promise.withResolvers()
  config.mock.mockImplementationOnce(() => slow.promise)
  const previous = settings.refresh()
  const updated = {
    basic: { name: 'Updated' },
    security: { min_length: 12 },
    upload: { file_kb: 100 }
  }
  config.mock.mockImplementationOnce(async () => updated)
  await settings.refresh()
  slow.resolve({ basic: { name: 'Stale' } })
  await previous
  assert.equal(systemInfo.name, 'Updated')
  assert.equal(settings.security.min_length, 12)
  assert.equal(settings.upload.file_kb, 100)
  config.mock.mockImplementationOnce(async () => {
    throw new Error('unavailable')
  })
  await assert.rejects(settings.refresh(), /unavailable/)
  assert.equal(settings.config, updated)
  await logout()
  const calls = config.mock.callCount()
  await settings.refresh()
  assert.equal(config.mock.callCount(), calls)
})
