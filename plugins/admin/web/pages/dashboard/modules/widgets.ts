import type { DashboardWidget } from '@/types/dashboard'

const modules = import.meta.glob<DashboardWidget[]>('@plugins/*/web/dashboard.ts', {
  eager: true,
  import: 'default'
})
const widgets = Object.values(modules).flat()

export function visibleWidgets(hasAction: (permission: string) => boolean) {
  const allowed = widgets.filter((item) => hasAction(item.permission))
  return {
    cards: allowed.filter((item) => item.slot === 'card'),
    alerts: allowed.find((item) => item.slot === 'alerts')
  }
}
