/**
 * 国际化配置
 *
 * 基于 vue-i18n 实现的多语言国际化解决方案。
 * 支持中文和英文切换，自动从本地存储恢复用户的语言偏好。
 *
 * ## 主要功能
 *
 * - 多语言支持 - 支持中文（简体）和英文两种语言
 * - 语言切换 - 运行时动态切换语言，无需刷新页面
 * - 持久化存储 - 自动保存和恢复用户的语言偏好
 * - 全局注入 - 在任何组件中都可以使用 $t 函数进行翻译
 * - 类型安全 - 提供 TypeScript 类型支持
 *
 * ## 支持的语言
 *
 * - zh: 简体中文
 * - en: English
 *
 * @module locales
 */

import { createI18n } from 'vue-i18n'
import { LanguageEnum } from '@/enums/appEnum'
import { StorageConfig } from '@/utils/storage'
import { pluginMessages } from './plugins'
import { catalogs } from './catalogs'

// 同步导入语言文件
import enMessages from './langs/en.json'
import zhMessages from './langs/zh.json'

/**
 * 语言消息对象
 */
const plugins = pluginMessages(catalogs)
const messages = {
  [LanguageEnum.EN]: { ...enMessages, ...plugins.en },
  [LanguageEnum.ZH]: { ...zhMessages, ...plugins.zh }
}

/**
 * 语言选项列表
 * 用于语言切换下拉框
 */
export const languageOptions = [
  { value: LanguageEnum.ZH, label: '简体中文' },
  { value: LanguageEnum.EN, label: 'English' }
]

/**
 * 从存储中获取语言设置
 * @returns 语言设置，如果获取失败则返回默认语言
 */
const getDefaultLanguage = (): LanguageEnum => {
  if (typeof localStorage === 'undefined') return LanguageEnum.ZH
  try {
    const user = localStorage.getItem(StorageConfig.generateStorageKey('user'))
    if (user) {
      const { language } = JSON.parse(user)
      if (Object.values(LanguageEnum).includes(language)) return language
    }
  } catch (error) {
    console.warn('[i18n] 读取语言设置失败:', error)
  }
  return LanguageEnum.ZH
}

/**
 * i18n 配置选项
 */
const i18n = createI18n({
  locale: getDefaultLanguage(),
  legacy: false,
  globalInjection: true,
  fallbackLocale: LanguageEnum.ZH,
  messages
})

/**
 * 全局翻译函数
 * 可在任何地方使用，无需导入 useI18n
 */
export const $t = i18n.global.t

// Persisted navigation titles may predate translation keys. Only map plugin
// defaults and leave custom titles unchanged.
const navigation = new Map<string, string>()
for (const [path, catalog] of Object.entries(catalogs)) {
  const plugin = path.match(/\/([a-z][a-z0-9]*)\/lang\/zh-CN\.json$/)?.[1]
  if (!plugin) continue
  for (const [key, value] of Object.entries(catalog)) {
    if (key.startsWith('navigation.') && typeof value === 'string' && value) {
      navigation.set(value, plugin + '.' + key)
    }
  }
}

export function formatMenuTitle(title = '') {
  const key = navigation.get(title)
  if (key) return $t(key)
  if (title.includes('.navigation.') && Object.hasOwn(plugins.zh ?? {}, title)) return $t(title)
  return title.startsWith('menus.') && i18n.global.te(title) ? $t(title) : title
}

export default i18n
