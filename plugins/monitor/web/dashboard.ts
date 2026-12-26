import type { DashboardWidget } from '@/types/dashboard'

export default [
  {
    key: 'monitor.system-status',
    slot: 'card',
    permission: 'monitor.overview.show',
    component: () => import('./dashboard/system-status.vue')
  },
  {
    key: 'monitor.audit-events',
    slot: 'alerts',
    permission: 'monitor.audit.index',
    component: () => import('./dashboard/audit-events.vue')
  }
] satisfies DashboardWidget[]
