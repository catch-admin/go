import type { Component } from 'vue'

export interface DashboardWidget {
  key: string
  slot: 'card' | 'alerts'
  permission: string
  component: () => Promise<{ default: Component }>
}

export interface DashboardAlertSummary {
  loading: boolean
  total?: number
  urgent?: boolean
  risk?: string
}
