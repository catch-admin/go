import path from 'node:path'
import type { Plugin } from 'vite'

export function watchPluginCatalogs(pluginDirs: string[]): Plugin {
  return {
    name: 'catchadmin:watch-plugin-catalogs',
    apply: 'serve',
    configureServer({ watcher }) {
      // 插件在 Vite 根目录外。监听尚未创建的 lang 目录，让首个语言包也能触发 glob 更新。
      watcher.add(pluginDirs.map((dir) => path.join(dir, 'lang')))
    }
  }
}
