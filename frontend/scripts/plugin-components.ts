import { existsSync, readdirSync } from 'node:fs'
import path from 'node:path'
import { pascalCase } from 'unplugin-vue-components'

// unplugin-vue-components 遇到重名只会警告并忽略其中一个。构建前明确报告两个来源。
export function componentGlobs(root: string) {
  const names = new Map<string, string>()
  const host = path.resolve(root, 'src/components')
  for (const file of readdirSync(host, { recursive: true, withFileTypes: true })) {
    if (!file.isFile() || !file.name.endsWith('.vue')) continue
    const name =
      file.name === 'index.vue' ? path.basename(file.parentPath) : path.parse(file.name).name
    names.set(pascalCase(name), path.join(file.parentPath, file.name))
  }

  const plugins = path.resolve(root, '../plugins')
  for (const id of readdirSync(plugins)) {
    const dir = path.join(plugins, id, 'web/components/public')
    if (!existsSync(dir)) continue
    const prefix = pascalCase(id)
    for (const file of readdirSync(dir, { withFileTypes: true })) {
      if (!file.isFile() || !file.name.endsWith('.vue')) continue
      const source = path.join(dir, file.name)
      const name = path.parse(file.name).name
      if (
        !/^[a-z][a-z0-9]*$/.test(id) ||
        !name.startsWith(prefix) ||
        !/^[A-Z][A-Za-z0-9]*$/.test(name.slice(prefix.length))
      ) {
        throw new Error(`公开组件须以 ${prefix} 开头并使用 PascalCase：${source}`)
      }
      if (
        /^El[A-Z]/.test(name) ||
        ['RouterLink', 'RouterView', 'KeepAlive', 'TransitionGroup'].includes(name)
      ) {
        throw new Error(`公开组件不能覆盖框架组件 ${name}：${source}`)
      }
      const previous = names.get(name)
      if (previous) throw new Error(`组件 ${name} 重名：${previous}、${source}`)
      names.set(name, source)
    }
  }

  return ['src/components/**/*.vue', '../plugins/*/web/components/public/*.vue']
}
