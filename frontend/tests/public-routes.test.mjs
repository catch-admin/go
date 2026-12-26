import assert from 'node:assert/strict'
import { after, test } from 'node:test'
import { createPinia, setActivePinia } from 'pinia'
import { createServer } from 'vite'
import { createMemoryHistory, createRouter } from 'vue-router'
import { getFirstMenuPath } from '../src/utils/navigation/route.ts'

// 默认入口用例独立于开发者的 .env.local。
const previousLoginPath = process.env.VITE_ADMIN_LOGIN_PATH
process.env.VITE_ADMIN_LOGIN_PATH = '/auth/login'
after(() => {
  if (previousLoginPath === undefined) delete process.env.VITE_ADMIN_LOGIN_PATH
  else process.env.VITE_ADMIN_LOGIN_PATH = previousLoginPath
})
const vite = await createServer({
  cacheDir: 'node_modules/.vite-test',
  server: { middlewareMode: true, ws: false, watch: null }
})
after(() => vite.close())
const { staticRoutes } = await vite.ssrLoadModule('/src/router/routes/staticRoutes.ts')

test('menu suggestions and validation use the same host and plugin pages as the router', async () => {
  const { ComponentLoader } = await vite.ssrLoadModule('/src/router/core/ComponentLoader.ts')
  const loader = new ComponentLoader()
  const menu = '/plugins/admin/menu'
  const paths = ComponentLoader.suggest('').map(({ value }) => value)
  assert.ok(paths.includes('/plugins/admin/dashboard'))
  assert.equal(ComponentLoader.has('/dashboard/console'), false)
  for (const legacy of ['user', 'role', 'menu', 'user-center']) {
    assert.ok(!paths.includes(`/system/${legacy}`))
    assert.equal(ComponentLoader.has(`/system/${legacy}`), false)
  }
  for (const page of ['plugins', 'setting', 'file-center', 'dict', 'login-log', 'operation-log']) {
    assert.ok(paths.includes(`/plugins/system/${page}`), page)
    assert.equal(ComponentLoader.has(`/plugins/admin/${page}`), false, page)
  }
  for (const page of ['admin', 'login', 'menu', 'role', 'user-center']) {
    assert.ok(paths.includes(`/plugins/admin/${page}`), page)
  }
  assert.ok(ComponentLoader.has(`${menu}/form`))
  assert.ok(!paths.includes(`${menu}/form`))
  assert.equal(new Set(paths).size, paths.length)
  assert.ok(paths.every(ComponentLoader.has))
  assert.deepEqual(ComponentLoader.suggest('ADMIN/MENU'), [{ value: menu }])
  assert.equal(typeof loader.load(menu), 'function')
  assert.equal(ComponentLoader.has(`${menu}/index`), false)
  assert.ok(ComponentLoader.has('/index'))
  assert.equal(ComponentLoader.has('/index/index'), false)
  assert.ok(!ComponentLoader.has('/plugins/admin/does-not-exist'))
  assert.ok(!ComponentLoader.has(''))
})

test('static routes include the admin plugin login and native public pages', async () => {
  const { ComponentLoader } = await vite.ssrLoadModule('/src/router/core/ComponentLoader.ts')
  const router = createRouter({ history: createMemoryHistory(), routes: staticRoutes })
  const login = router.resolve('/auth/login')
  const loadLogin = login.matched[0].components.default

  assert.equal(login.name, 'Login')
  assert.equal(login.meta.isPublic, true)
  assert.equal(login.matched.length, 1)
  for (const path of ['/403', '/500']) {
    assert.equal(router.resolve(path).meta.isPublic, true, path)
  }
  for (const path of ['/auth/register', '/outside/iframe/docs', '/missing-page']) {
    assert.equal(router.resolve(path).meta.isPublic, undefined, path)
  }
  assert.equal(router.resolve({ name: 'Login' }).path, '/auth/login')
  assert.equal(typeof loadLogin, 'function')
  assert.equal(loadLogin, new ComponentLoader().load('/plugins/admin/login'))
  assert.equal(router.resolve('/auth/register').name, 'Register')
  assert.equal(router.resolve('/auth/forget-password').name, 'Exception404')
  assert.equal(router.resolve('/missing-page').name, 'Exception404')
})

test('plugin routes keep the visible dashboard and hidden profile behind login', async () => {
  const { MenuProcessor } = await vite.ssrLoadModule('/src/router/core/MenuProcessor.ts')
  const { ComponentLoader } = await vite.ssrLoadModule('/src/router/core/ComponentLoader.ts')
  const { RouteRegistry } = await vite.ssrLoadModule('/src/router/core/RouteRegistry.ts')
  const router = createRouter({ history: createMemoryHistory(), routes: staticRoutes })
  const menu = new MenuProcessor().getMenuList([])
  const [dashboard, profile] = menu
  assert.deepEqual(
    menu.map((item) => item.name),
    ['Dashboard', 'UserCenter']
  )
  assert.equal(getFirstMenuPath(menu), '/dashboard/console')
  assert.ok(!dashboard.meta.isHide)
  assert.equal(dashboard.redirect, '/dashboard/console')
  const home = dashboard.children[0]
  assert.ok(!home.meta.isHide)
  assert.equal(home.meta.fixedTab, true)
  assert.equal(home.component, '/plugins/admin/dashboard')
  assert.equal(profile.path, '/system/user-center')
  assert.equal(profile.component, '/plugins/admin/user-center')
  assert.equal(profile.meta.isHide, true)
  assert.equal(profile.meta.isHideTab, true)
  for (const page of [home, profile]) {
    assert.ok(ComponentLoader.has(page.component))
    assert.equal(router.resolve(page.path).name, 'Exception404')
  }
  const registry = new RouteRegistry(router)
  registry.register(menu)
  for (const page of [home, profile]) {
    const target = router.resolve(page.path)
    assert.equal(target.name, page.name)
    assert.ok(!target.meta.isPublic)
    assert.equal(
      target.matched.at(-1).components.default,
      new ComponentLoader().load(page.component)
    )
  }
  registry.unregister()
  assert.equal(router.hasRoute('Login'), true)
  assert.equal(router.hasRoute('Console'), false)
  assert.equal(router.hasRoute('UserCenter'), false)
})

test('returning home retries profile and config failures and opens the console', async (t) => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: staticRoutes.map((route) => ({ ...route, component: {} }))
  })
  const user = {
    isLogin: false,
    info: {},
    logOut: t.mock.fn(),
    setUserInfo() {},
    checkAndClearWorktabs() {}
  }
  const profile = t.mock.fn(async () => ({
    role_codes: [],
    actions: [],
    menus: [
      {
        id: 2,
        type: 2,
        name: 'Menus',
        path: '/system/menu',
        component: '/plugins/admin/menu',
        meta: { title: '菜单管理' }
      }
    ]
  }))
  profile.mock.mockImplementationOnce(async () => {
    throw new Error('profile unavailable')
  })
  const stub = (file, namedExports) => t.mock.module(`../src/${file}.ts`, { namedExports })
  const refresh = t.mock.fn(async () => {})
  stub('store/modules/systemConfig', { useSystemConfigStore: () => ({ refresh }) })
  stub('api/auth', { fetchGetUserInfo: profile })
  stub('store/modules/user', { useUserStore: () => user })
  stub('store/modules/setting', { useSettingStore: () => ({}) })
  stub('store/modules/worktab', { useWorktabStore: () => ({ validateWorktabs() {} }) })
  stub('utils/index', { getFirstMenuPath })
  stub('utils/navigation/index', { setWorktab() {} })
  stub('utils/router', { setPageTitle() {} })
  stub('utils/ui/index', { loadingService: { showLoading() {}, hideLoading() {} } })
  stub('utils/http/error', { isHttpError: () => false })
  stub('router/index', { HOME_PAGE_PATH: '' })
  stub('router/routes/pluginRoutes', await vite.ssrLoadModule('/src/router/routes/pluginRoutes.ts'))
  stub('router/core/ComponentLoader', {
    ComponentLoader: class {
      load() {
        return {}
      }
      loadLayout() {
        return {}
      }
    }
  })
  setActivePinia(createPinia())
  const { setupBeforeEachGuard } = await import('../src/router/guards/beforeEach.ts')
  router.addRoute({ path: '/private', name: 'Private', component: {} })
  setupBeforeEachGuard(router)
  router.addRoute({ path: '/guest', name: 'Guest', component: {}, meta: { isPublic: true } })
  await router.push('/guest')
  assert.equal(router.currentRoute.value.name, 'Guest')
  for (const path of [
    '/',
    '/auth/register',
    '/outside/iframe/docs',
    '/private',
    '/dashboard/console?from=test#home',
    '/system/user-center',
    '/missing'
  ]) {
    await router.push(path)
    assert.equal(router.currentRoute.value.name, 'Exception404', path)
    assert.equal(router.currentRoute.value.query.redirect, undefined)
  }
  await router.push({ name: 'Login' })
  assert.equal(router.currentRoute.value.path, '/auth/login')
  assert.equal(profile.mock.callCount(), 0)
  assert.equal(refresh.mock.callCount(), 0)

  user.isLogin = true
  const logError = t.mock.method(console, 'error', () => {})
  await router.replace('/')
  assert.equal(router.currentRoute.value.name, 'Exception500')
  assert.equal(profile.mock.callCount(), 1)
  refresh.mock.mockImplementationOnce(async () => {
    throw new Error('config unavailable')
  })
  await router.push('/')
  logError.mock.restore()
  assert.equal(router.currentRoute.value.name, 'Exception500')
  assert.equal(router.hasRoute('Menus'), false)

  await router.push('/')
  assert.equal(router.currentRoute.value.name, 'Console')
  assert.equal(router.currentRoute.value.path, '/dashboard/console')
  assert.equal(profile.mock.callCount(), 3)
  assert.equal(refresh.mock.callCount(), 3)
  assert.equal(router.resolve('/system/menu').name, 'Menus')
  assert.equal(user.logOut.mock.callCount(), 0)
  assert.equal(router.resolve('/403').name, 'Exception403')
  assert.equal(router.resolve('/missing-page').name, 'Exception404')
  assert.equal(router.resolve('/500').name, 'Exception500')
})
