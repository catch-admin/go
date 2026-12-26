import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createServer } from 'vite'
import { createMemoryHistory, createRouter } from 'vue-router'
import { resolveLoginPath } from '../src/router/loginPath.ts'

test('login path accepts static paths only and normalizes the default', () => {
  for (const raw of [undefined, ' ', '/auth/login', 'AUTH/Login/']) {
    assert.equal(resolveLoginPath(raw), '/auth/login')
  }
  assert.equal(resolveLoginPath('console/sign-in/'), '/console/sign-in')
  for (const raw of [
    '/',
    '//host',
    'https://host',
    '/a//b',
    '/../admin',
    '/:id',
    '/x?q=1',
    '/x#y',
    '/AUTH/register',
    '/404',
    '/outside/iframe/test',
    '/dashboard/console',
    '/system/role'
  ]) {
    assert.throws(() => resolveLoginPath(raw), /VITE_ADMIN_LOGIN_PATH/, raw)
  }
})

test('custom login replaces the default path and preserves named redirects', async (t) => {
  const previous = process.env.VITE_ADMIN_LOGIN_PATH
  process.env.VITE_ADMIN_LOGIN_PATH = '/console/sign-in'
  t.after(() => {
    if (previous === undefined) delete process.env.VITE_ADMIN_LOGIN_PATH
    else process.env.VITE_ADMIN_LOGIN_PATH = previous
  })
  const vite = await createServer({
    cacheDir: 'node_modules/.vite-test-login',
    server: { middlewareMode: true, ws: false, watch: null }
  })
  t.after(() => vite.close())
  const { staticRoutes } = await vite.ssrLoadModule('/src/router/routes/staticRoutes.ts')
  const router = createRouter({
    history: createMemoryHistory(),
    routes: staticRoutes.map((route) => ({ ...route, component: {} }))
  })

  assert.equal(router.resolve('/auth/login').name, 'Exception404')
  assert.equal(router.resolve('/console/sign-in').meta.isPublic, true)
  await router.push({ name: 'Login', query: { redirect: '/system/role' } })
  assert.equal(router.currentRoute.value.path, '/console/sign-in')
  assert.equal(router.currentRoute.value.query.redirect, '/system/role')
})
