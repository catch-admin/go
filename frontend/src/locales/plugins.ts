import type { MessageContext, MessageFunction } from 'vue-i18n'

type Translation = string | (Record<string, string> & { other: string })
export type PluginCatalog = Record<string, Translation>

// Laravel 的占位符区分 :name、:Name 和 :NAME，缺少参数时保留原文。
function substitute(text: string, values: Record<string, unknown>) {
  return text.replace(/:([a-zA-Z0-9_]+)/g, (token, key: string) => {
    if (Object.hasOwn(values, key)) return String(values[key])
    const upper = key === key.toUpperCase()
    const name = upper ? key.toLowerCase() : key[0].toLowerCase() + key.slice(1)
    if (!Object.hasOwn(values, name)) return token
    const value = String(values[name])
    return upper ? value.toUpperCase() : value.charAt(0).toUpperCase() + value.slice(1)
  })
}

export function pluginMessages(files: Record<string, PluginCatalog>) {
  const messages: Record<string, Record<string, MessageFunction>> = {}
  for (const [path, catalog] of Object.entries(files)) {
    const match = path.match(/\/([a-z][a-z0-9]*)\/lang\/(zh-CN|en)\.json$/)
    if (!match) continue
    const [, plugin, locale] = match
    const lang = locale === 'zh-CN' ? 'zh' : locale
    const entries = (messages[lang] ??= {})
    const plurals = new Intl.PluralRules(locale)
    for (const [key, line] of Object.entries(catalog)) {
      if (!(typeof line === 'string' ? line : line.other)) continue
      // 使用消息函数，避免 Vue I18n 将插件原文中的 @、| 和花括号解释为模板语法。
      entries[`${plugin}.${key}`] = ({ values }: MessageContext) => {
        if (typeof line === 'string') return substitute(line, values)
        const count = Number(values.count)
        const text = line[`=${count}`] || line[plurals.select(count)] || line.other
        return substitute(text, values)
      }
    }
  }
  return messages
}
