import type { PluginCatalog } from './plugins'

export const catalogs = import.meta.glob<PluginCatalog>('@plugins/*/lang/*.json', {
  eager: true,
  import: 'default'
})
