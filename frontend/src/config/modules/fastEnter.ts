import { $t } from '@/locales'
/**
 * 快速入口配置
 * 包含：应用列表、快速链接等配置
 */
import { WEB_LINKS } from '@/utils/constants'
import type { FastEnterConfig } from '@/types/config'

const fastEnterConfig: FastEnterConfig = {
  // 显示条件（屏幕宽度）
  minWidth: 1200,
  // 应用列表
  applications: [
    {
      get name() {
        return $t('menus.dashboard.console')
      },
      get description() {
        return $t('quickLinks.overview')
      },
      icon: 'ri:pie-chart-line',
      iconColor: '#377dff',
      enabled: true,
      order: 1,
      routeName: 'Console'
    },
    {
      get name() {
        return $t('quickLinks.website')
      },
      get description() {
        return $t('quickLinks.resources')
      },
      icon: 'ri:global-line',
      iconColor: '#ffb100',
      enabled: true,
      order: 2,
      link: WEB_LINKS.WEBSITE
    },
    {
      get name() {
        return $t('topBar.user.docs')
      },
      get description() {
        return $t('quickLinks.guide')
      },
      icon: 'ri:book-2-line',
      iconColor: '#ff6b6b',
      enabled: true,
      order: 3,
      link: WEB_LINKS.DOCS
    },
    {
      get name() {
        return $t('topBar.user.github')
      },
      get description() {
        return $t('quickLinks.source')
      },
      icon: 'ri:github-line',
      iconColor: '#FB7299',
      enabled: true,
      order: 4,
      link: WEB_LINKS.REPOSITORY
    }
  ],
  // 快速链接
  quickLinks: [
    {
      get name() {
        return $t('menus.login.title')
      },
      enabled: true,
      order: 1,
      routeName: 'Login'
    },
    {
      get name() {
        return $t('menus.register.title')
      },
      enabled: false,
      order: 2,
      routeName: 'Register'
    },
    {
      get name() {
        return $t('topBar.user.userCenter')
      },
      enabled: true,
      order: 4,
      routeName: 'UserCenter'
    }
  ]
}

export default Object.freeze(fastEnterConfig)
