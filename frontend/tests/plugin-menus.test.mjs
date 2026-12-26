import assert from 'node:assert/strict'
import { mock, test } from 'node:test'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { getFirstMenuPath } from '../src/utils/navigation/route.ts'
import { IframeRouteManager } from '../src/router/core/IframeRouteManager.ts'
import pluginRoutes from '../../plugins/admin/web/route.ts'

mock.module('../src/router/routes/pluginRoutes.ts', { namedExports: { pluginRoutes } })

mock.module('../src/router/core/ComponentLoader.ts', {
  namedExports: {
    ComponentLoader: class {
      load(path) {
        return { path }
      }
      loadLayout() {
        return {}
      }
      loadIframe() {
        return { name: 'IframeView' }
      }
    }
  }
})

const { MenuProcessor } = await import('../src/router/core/MenuProcessor.ts')
const { RoutePermissionValidator } = await import('../src/router/core/RoutePermissionValidator.ts')
const { RouteRegistry } = await import('../src/router/core/RouteRegistry.ts')

function page(id, name, path, component) {
  return { id, type: 2, name, path, component, meta: { title: name } }
}

function pages(routes) {
  return routes.flatMap((route) => (route.children?.length ? pages(route.children) : [route]))
}

function checkProfile(info) {
  const original = structuredClone(info)
  const menu = new MenuProcessor().getMenuList(info.menus)
  const expected = [
    '/dashboard/console',
    '/system/user-center',
    ...pages(info.menus).map((route) => route.path)
  ]
  assert.deepEqual(
    pages(menu)
      .map((route) => route.path)
      .sort(),
    expected.sort()
  )

  const router = createRouter({ history: createMemoryHistory(), routes: [] })
  new RouteRegistry(router).register(menu)
  for (const path of expected) {
    assert.equal(RoutePermissionValidator.hasPermission(path, menu), true, path)
    assert.ok(router.resolve(path).matched.length, path)
  }
  for (const { id, type, path, component } of pages(info.menus)) {
    const route = pages(menu).find((route) => route.path === path)
    assert.equal(route.id, id)
    assert.equal(route.type, type)
    assert.equal(router.resolve(path).matched.at(-1).components.default.path, component)
  }
  assert.deepEqual(info, original)
  return menu
}

test('admin and system routes come from the plugin profile without duplicates', () => {
  checkProfile({
    role_codes: ['R_SUPER'],
    menus: [
      page(2, 'Menus', '/system/menu', '/plugins/admin/menu'),
      page(8, 'Role', '/system/role', '/plugins/admin/role'),
      page(14, 'Admins', '/system/admins', '/plugins/admin/admin'),
      page(32, 'PluginManager', '/system/plugins', '/plugins/system/plugins')
    ]
  })
})

test('empty grants leave only the console and profile even for R_SUPER', () => {
  const menu = checkProfile({ role_codes: ['R_SUPER'], menus: [] })
  for (const path of [
    '/system/user',
    '/system/role',
    '/system/menu',
    '/system/admins',
    '/system/plugins'
  ]) {
    assert.equal(RoutePermissionValidator.hasPermission(path, menu), false, path)
  }
})

test('navigation exposes granted pages from other plugins without explicit role names', () => {
  checkProfile({
    role_codes: [],
    menus: [page(10, 'History', '/announcements/history', '/plugins/announcement/history')]
  })
})

test('only warns when a nonempty profile produces no dynamic menus', () => {
  const warning = mock.fn()
  const processor = new MenuProcessor(warning)
  const empty = processor.getMenuList([])
  const legacy = { name: 'System', path: '/system', meta: { title: '系统管理' } }
  processor.getMenuList([legacy, page(2, 'Menus', '/system/menu', '/plugins/admin/menu')])
  assert.equal(warning.mock.callCount(), 0)
  assert.deepEqual(processor.getMenuList([legacy]), empty)
  assert.equal(warning.mock.callCount(), 1)
  assert.match(warning.mock.calls[0].arguments[0], /导航菜单转换失败/)
})

test('a directory without a name, path or component registers its absolute child path', () => {
  const menu = checkProfile({
    role_codes: [],
    menus: [
      {
        id: 9,
        type: 1,
        name: '',
        path: '',
        meta: { title: '自定义目录', openNewTab: true },
        children: [page(10, 'History', '/announcements/history', '/plugins/announcement/history')]
      }
    ]
  })
  assert.equal(pages(menu).find((route) => route.name === 'History').meta.openNewTab, true)
})

test('anonymous directory identifiers survive sorting and redirects skip hidden pages', () => {
  const hidden = page(11, 'Detail', '/detail', '/plugins/example/detail')
  hidden.meta.isHide = true
  const visible = page(12, 'List', '/list', '/plugins/example/list')
  const folder = {
    id: 10,
    type: 1,
    name: '',
    path: '',
    meta: { title: '目录' },
    children: [hidden, visible]
  }
  const other = page(13, 'Other', '/other', '/plugins/example/other')
  const processor = new MenuProcessor()
  for (const menus of [
    [folder, other],
    [other, folder]
  ]) {
    const route = processor.getMenuList(menus).find((item) => item.id === folder.id)
    assert.equal(route.path, '/_menu-10')
    assert.equal(route.name, 'Menu:10')
    assert.equal(route.redirect, visible.path)
    assert.equal(route.children[0].meta.isHide, true)
  }
})

test('plugin pages can retain a component and nested navigation', () => {
  const parent = page(10, 'Reports', '/reports', '/plugins/example/reports')
  const child = page(11, 'Daily', '/reports/daily', '/plugins/example/daily')
  parent.children = [child]
  const menu = new MenuProcessor().getMenuList([parent])
  const route = menu.find((item) => item.id === parent.id)
  assert.equal(route.component, parent.component)
  assert.equal(route.redirect, child.path)
  assert.equal(route.children[0].component, child.component)
})

test('only navigable types reach the router and pages keep their component', () => {
  const item = page(1, 'List', '/list', '/plugins/example/list')
  item.meta.isPublic = true
  const menu = new MenuProcessor().getMenuList([
    item,
    { ...item, id: 2, type: 3, name: 'Edit', path: '/edit' },
    { ...item, id: 3, type: 99, name: 'Unknown', path: '/unknown' }
  ])
  const router = createRouter({ history: createMemoryHistory(), routes: [] })
  new RouteRegistry(router).register(menu)
  assert.equal(router.resolve(item.path).meta.isPublic, undefined)
  assert.equal(router.hasRoute('Edit'), false)
  assert.equal(router.hasRoute('Unknown'), false)
  assert.equal(router.resolve(item.path).matched.at(-1).components.default.path, item.component)
  assert.equal(menu.find((route) => route.id === item.id).meta.isIframe, false)
})

test('external links stay in the menu and iframe pages register with distinct targets', async (t) => {
  const iframe = (id, name) => ({
    id,
    type: 4,
    name,
    path: `/outside/iframe/${name}`,
    meta: { title: name, link: `https://example.org/${name}`, keepAlive: true }
  })
  const link = {
    id: 1,
    type: 5,
    name: '',
    path: '',
    meta: { title: 'Site', link: 'https://example.org' }
  }
  const guide = iframe(2, 'Guide')
  const docs = iframe(3, 'Docs')
  const demo = { ...iframe(4, 'Demo'), name: '' }
  const unsafe = iframe(5, 'Unsafe')
  unsafe.meta.link = 'javascript:alert(1)'
  const menu = new MenuProcessor().getMenuList([
    link,
    guide,
    docs,
    unsafe,
    {
      id: 6,
      type: 1,
      name: 'Tools',
      path: '/tools',
      meta: { title: 'Tools' },
      children: [link, demo]
    },
    { id: 7, type: 1, name: 'Links', path: '/links', meta: { title: 'Links' }, children: [link] }
  ])
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/outside/iframe/:path', name: 'Iframe', component: {} },
      { path: '/:pathMatch(.*)*', name: 'Exception404', component: {} }
    ]
  })
  const manager = IframeRouteManager.getInstance()
  t.after(() => manager.clear())
  new RouteRegistry(router).register(menu)

  const site = menu.find((item) => item.id === link.id)
  assert.equal(site.name, 'Menu:1')
  assert.equal(site.path, '/_menu-1')
  assert.equal(site.meta.link, link.meta.link)
  const links = menu.find((item) => item.path === '/links')
  const guideRoute = menu.find((item) => item.id === guide.id)
  assert.equal(guideRoute.meta.isIframe, true)
  assert.equal(getFirstMenuPath([site, links, guideRoute]), guide.path)
  assert.equal(RoutePermissionValidator.hasPermission(site.path, menu), false)
  assert.equal(RoutePermissionValidator.hasPermission('/links', menu), false)
  assert.equal(router.resolve(site.path).name, 'Exception404')
  assert.equal(router.resolve('/links').name, 'Exception404')
  assert.equal(manager.findByPath(unsafe.path), undefined)
  await router.push('/tools')
  assert.equal(router.currentRoute.value.path, demo.path)
  assert.equal(router.currentRoute.value.name, 'Menu:4')
  assert.equal(router.currentRoute.value.meta.isFirstLevel, undefined)
  for (const item of [guide, docs, guide]) {
    await router.push(item.path)
    const route = router.currentRoute.value
    assert.equal(route.name, item.name)
    assert.equal(route.meta.keepAlive, true)
    assert.equal(route.meta.isFirstLevel, true)
    assert.equal(route.matched.at(-1).components.default.name, 'IframeView')
    assert.equal(manager.findByPath(route.path).meta.link, item.meta.link)
  }
})

test('menu clicks resolve the first visible leaf and open browser tabs safely', async (t) => {
  const router = createRouter({
    history: createMemoryHistory('/host/#/admin'),
    routes: [
      { path: '/reports', component: {} },
      { path: '/outside/iframe/chart', component: {} }
    ]
  })
  t.mock.module('../src/router/index.ts', { namedExports: { router } })
  const { handleMenuJump, handleNewTabClick } = await import('../src/utils/navigation/jump.ts')
  const calls = []
  globalThis.window = { open: (...args) => calls.push(args) }
  t.after(() => delete globalThis.window)

  const page = { path: '/reports', meta: { title: 'Reports' } }
  const chart = {
    path: '/outside/iframe/chart',
    meta: { title: 'Chart', isIframe: true, link: 'https://example.org/chart' }
  }
  const site = { path: '/_menu-5', meta: { title: 'Site', link: 'http://example.org/@me' } }
  const directory = (child, openNewTab = false) => ({
    path: '/menu',
    meta: { title: 'Menu', openNewTab },
    children: [{ path: '/hidden', meta: { isHide: true } }, child]
  })

  await handleMenuJump(chart)
  assert.equal(router.currentRoute.value.path, chart.path)
  await handleMenuJump(page)
  assert.equal(router.currentRoute.value.path, page.path)
  await handleMenuJump(directory(directory(chart), true), true)
  assert.equal(router.currentRoute.value.path, chart.path)
  assert.deepEqual(calls, [])

  const pageInTab = { ...page, meta: { ...page.meta, openNewTab: true } }
  const click = new Event('click')
  const stop = t.mock.method(click, 'stopImmediatePropagation')
  handleNewTabClick(click, chart, handleMenuJump)
  assert.equal(stop.mock.callCount(), 0)
  handleNewTabClick(click, pageInTab, handleMenuJump)
  assert.equal(stop.mock.callCount(), 1)
  handleMenuJump(directory(pageInTab), true)
  handleMenuJump(directory(page, true), true)
  handleMenuJump(site)
  handleMenuJump(directory(site), true)
  for (const link of [
    'javascript:alert(1)',
    '//example.org',
    'https://',
    'https://bad host',
    'https://name:pass@example.org',
    'https://@example.org',
    'https://example.org/a b',
    'https://example.org/a\\b'
  ]) {
    await handleMenuJump({ ...site, meta: { link } })
    await handleMenuJump({ ...chart, meta: { link, isIframe: true } })
  }
  const tab = (url) => [url, '_blank', 'noopener,noreferrer']
  const reports = tab('#/admin/reports')
  assert.deepEqual(calls, [reports, reports, reports, tab(site.meta.link), tab(site.meta.link)])
  assert.equal(router.currentRoute.value.path, chart.path)
})

test('refreshing permissions drops revoked tabs even with a catch-all route', async (t) => {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/dashboard/console', name: 'Console', component: {} },
      { path: '/:pathMatch(.*)*', name: 'Exception404', component: {} }
    ]
  })
  t.mock.module('../src/router/index.ts', { namedExports: { router } })
  t.mock.module('../src/hooks/core/useCommon.ts', { namedExports: { useCommon() {} } })
  Object.defineProperty(globalThis, 'localStorage', { value: {}, configurable: true })
  t.after(() => delete globalThis.localStorage)
  setActivePinia(createPinia())
  const { useWorktabStore } = await import('../src/store/modules/worktab.ts')
  const tabs = useWorktabStore()
  tabs.opened = [
    { name: 'Console', path: '/dashboard/console' },
    { name: 'PluginManager', path: '/system/plugins' },
    { name: 'Console', path: '/old-console' }
  ]
  tabs.current = tabs.opened[1]
  tabs.validateWorktabs(router)
  assert.deepEqual(
    tabs.opened.map((tab) => tab.path),
    ['/dashboard/console']
  )
  assert.equal(tabs.current.name, 'Console')
})

test('worktabs use the converted iframe flag even when a page shares the iframe prefix', async (t) => {
  const opened = []
  const tabs = { openTab: (tab) => opened.push(tab) }
  t.mock.module('../src/store/modules/worktab.ts', {
    namedExports: { useWorktabStore: () => tabs }
  })
  t.mock.module('../src/store/modules/setting.ts', {
    namedExports: { useSettingStore: () => ({ showWorkTab: true }) }
  })
  t.mock.module('../src/hooks/core/useCommon.ts', { namedExports: { useCommon() {} } })
  const { setWorktab } = await import('../src/utils/navigation/worktab.ts')
  const item = page(10, 'Report', '/outside/iframe/report', '/plugins/example/report')
  const menu = new MenuProcessor().getMenuList([item])
  const router = createRouter({ history: createMemoryHistory(), routes: [] })
  new RouteRegistry(router).register(menu)
  setWorktab(router.resolve(item.path))
  assert.deepEqual(
    opened.map((tab) => tab.title),
    ['Report']
  )
})
