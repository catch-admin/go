import type { AppRouteRecord } from '@/types/router'

const modules = import.meta.glob<AppRouteRecord[]>('@plugins/*/web/route.ts', {
  eager: true,
  import: 'default'
})

export const pluginRoutes = Object.values(modules).flat()
