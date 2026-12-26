import { $t } from '@/locales'
/**
 * 路由全局前置守卫模块
 *
 * 提供完整的路由导航守卫功能
 *
 * ## 主要功能
 *
 * - 登录状态验证和重定向
 * - 动态路由注册和权限控制
 * - 用户导航转换
 * - 用户信息获取和缓存
 * - 页面标题设置
 * - 工作标签页管理
 * - 进度条和加载动画控制
 * - 公开路由识别和处理
 * - 错误处理和异常跳转
 *
 * ## 使用场景
 *
 * - 路由跳转前的权限验证
 * - 动态菜单加载和路由注册
 * - 用户登录状态管理
 * - 页面访问控制
 * - 路由级别的加载状态管理
 *
 * ## 工作流程
 *
 * 1. 游客访问非公开页面时显示 404
 * 2. 首次访问时获取用户信息和菜单数据
 * 3. 根据权限动态注册路由
 * 4. 设置页面标题和工作标签页
 * 5. 处理根路径重定向到首页
 * 6. 未匹配路由跳转到 404 页面
 *
 * @module router/guards/beforeEach
 */
import type { Router, RouteLocationNormalized, NavigationGuardNext } from 'vue-router'
import { nextTick } from 'vue'
import NProgress from 'nprogress'
import { useSettingStore } from '@/store/modules/setting'
import { useUserStore } from '@/store/modules/user'
import { useSystemConfigStore } from '@/store/modules/systemConfig'
import { useMenuStore } from '@/store/modules/menu'
import { setWorktab } from '@/utils/navigation'
import { setPageTitle } from '@/utils/router'
import { loadingService } from '@/utils/ui'
import { useCommon } from '@/hooks/core/useCommon'
import { useWorktabStore } from '@/store/modules/worktab'
import { fetchGetUserInfo } from '@/api/auth'
import { ApiStatus } from '@/utils/http/status'
import { isHttpError } from '@/utils/http/error'
import { RouteRegistry, MenuProcessor, RoutePermissionValidator } from '../core'

// 路由注册器实例
let routeRegistry: RouteRegistry | null = null

// 菜单处理器实例
const menuProcessor = new MenuProcessor((message) => ElMessage.warning(message))

// 跟踪是否需要关闭 loading
let pendingLoading = false

// 同一次登录共用用户信息请求，只有最后一次导航可以注册路由并跳转。
let pendingInit: { token: string; data: Promise<[Api.Auth.UserInfo, void]> } | undefined
let refreshVersion = 0

/**
 * 获取 pendingLoading 状态
 */
export function getPendingLoading(): boolean {
  return pendingLoading
}

/**
 * 重置 pendingLoading 状态
 */
export function resetPendingLoading(): void {
  pendingLoading = false
}

/**
 * 设置路由全局前置守卫
 */
export function setupBeforeEachGuard(router: Router): void {
  // 初始化路由注册器
  routeRegistry = new RouteRegistry(router)

  router.beforeEach(
    async (
      to: RouteLocationNormalized,
      _from: RouteLocationNormalized,
      next: NavigationGuardNext
    ) => {
      try {
        await handleRouteGuard(to, next, router)
      } catch (error) {
        console.error('[RouteGuard] 路由守卫处理失败:', error)
        closeLoading()
        next({ name: 'Exception500' })
      }
    }
  )
}

/**
 * 关闭 loading 效果
 */
function closeLoading(): void {
  if (pendingLoading) {
    nextTick(() => {
      loadingService.hideLoading()
      pendingLoading = false
    })
  }
}

/**
 * 处理路由守卫逻辑
 */
async function handleRouteGuard(
  to: RouteLocationNormalized,
  next: NavigationGuardNext,
  router: Router
): Promise<void> {
  const settingStore = useSettingStore()
  const userStore = useUserStore()

  // 启动进度条
  if (settingStore.showNprogress) {
    NProgress.start()
  }

  // 登录前动态菜单已匹配兜底页，只需拦截其他非公开路由。
  if (!userStore.isLogin && to.meta.isPublic !== true && to.name !== 'Exception404') {
    next({ name: 'Exception404', params: { pathMatch: ['404'] }, replace: true })
    return
  }

  // 仅 500 页跳过初始化，避免循环。返回首页时重新获取用户信息和菜单。
  if (userStore.isLogin && !routeRegistry?.isRegistered() && to.name !== 'Exception500') {
    await handleDynamicRoutes(to, next, router)
    return
  }

  // 处理根路径重定向
  if (userStore.isLogin && handleRootPathRedirect(to, next)) {
    return
  }

  // 处理已匹配的路由
  if (to.matched.length > 0) {
    setWorktab(to)
    setPageTitle(to)
    next()
    return
  }

  // 未匹配到路由，跳转到 404
  next({ name: 'Exception404' })
}

function applyNavigation(router: Router, info: Api.Auth.UserInfo) {
  const menus = menuProcessor.getMenuList(info.menus)
  routeRegistry?.register(menus)

  const user = useUserStore()
  user.setUserInfo(info)
  user.checkAndClearWorktabs()

  useMenuStore().setMenuList(menus)
  useWorktabStore().validateWorktabs(router)
  return menus
}

export async function refreshRoutes(router: Router) {
  const version = ++refreshVersion
  try {
    const user = useUserStore()
    const token = user.accessToken
    const info = await fetchGetUserInfo()
    if (version !== refreshVersion || token !== user.accessToken) return

    applyNavigation(router, info)
    const current = router.currentRoute.value
    if (current.meta.isPublic === true) return

    // 地址未变也要重新匹配，才能更新当前页面的组件和元数据。
    const target = router.resolve(current.fullPath)
    await router.replace(
      target.name === current.name ? current.fullPath : useMenuStore().getHomePath() || '/'
    )
  } catch (error) {
    if (!isHttpError(error)) ElMessage.warning($t('common.navFailed'))
  }
}

/**
 * 处理动态路由注册
 */
async function handleDynamicRoutes(
  to: RouteLocationNormalized,
  next: NavigationGuardNext,
  router: Router
): Promise<void> {
  // 显示 loading
  pendingLoading = true
  loadingService.showLoading()

  const user = useUserStore()
  const token = user.accessToken
  const data =
    pendingInit && pendingInit.token === token
      ? pendingInit.data
      : Promise.all([fetchGetUserInfo(), useSystemConfigStore().refresh()])
  const init = { token, data }
  pendingInit = init
  const isCurrent = () => pendingInit === init && user.isLogin && user.accessToken === token

  try {
    const [info] = await data
    if (!isCurrent()) return next(false)
    const menuList = applyNavigation(router, info)

    // 公开路由不依赖菜单权限，初始化后直接恢复目标地址。
    if (to.meta.isPublic === true) {
      next({
        path: to.path,
        query: to.query,
        hash: to.hash,
        replace: true
      })
      return
    }

    // 验证目标路径权限
    const { homePath } = useCommon()
    const { path: validatedPath, hasPermission } = RoutePermissionValidator.validatePath(
      to.path,
      menuList,
      homePath.value || '/'
    )

    if (!hasPermission) {
      // 无权限访问，跳转到首页
      closeLoading()

      // 输出警告信息
      console.warn(`[RouteGuard] 用户无权限访问路径: ${to.path}，已跳转到首页`)

      // 直接跳转到首页
      next({
        path: validatedPath,
        replace: true
      })
    } else {
      // 有权限，正常导航
      next({
        path: to.path,
        query: to.query,
        hash: to.hash,
        replace: true
      })
    }
  } catch (error) {
    if (!isCurrent()) return next(false)
    console.error('[RouteGuard] 动态路由注册失败:', error)

    // 关闭 loading
    closeLoading()

    // 后台请求已统一处理登录过期
    if (isUnauthorizedError(error)) {
      next(false)
      return
    }

    // 输出详细错误信息，便于排查
    if (isHttpError(error)) {
      console.error(`[RouteGuard] 错误码: ${error.code}, 消息: ${error.message}`)
    }

    // 跳转到 500 页面，使用 replace 避免产生历史记录
    next({ name: 'Exception500', replace: true })
  } finally {
    if (pendingInit === init) pendingInit = undefined
  }
}

/**
 * 重置路由相关状态
 */
export function resetRouterState(): void {
  pendingInit = undefined
  useSystemConfigStore().reset()
  refreshVersion++
  routeRegistry?.unregister()
  useMenuStore().setMenuList([])
}

/**
 * 处理根路径重定向到首页
 * @returns true 表示已处理跳转，false 表示无需跳转
 */
function handleRootPathRedirect(to: RouteLocationNormalized, next: NavigationGuardNext): boolean {
  if (to.path !== '/') {
    return false
  }

  const { homePath } = useCommon()
  if (homePath.value && homePath.value !== '/') {
    next({ path: homePath.value, replace: true })
    return true
  }

  return false
}

/**
 * 判断是否为未授权错误（401）
 */
function isUnauthorizedError(error: unknown): boolean {
  return isHttpError(error) && error.code === ApiStatus.unauthorized
}
