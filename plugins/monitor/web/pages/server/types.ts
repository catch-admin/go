import { $t } from '@/locales'
import type { Operations } from '../../types/api.generated'

export const serverTableProps = {
  showTableHeader: false,
  height: 'auto',
  class: 'server-table',
  scrollbarAlwaysOn: true,
  style: { height: 'auto' },
  scrollbarTabindex: 0
}

export const healthStates = {
  healthy: {
    get short() {
      return $t('monitor.health.healthy')
    },
    get label() {
      return $t('monitor.health.healthy')
    },
    type: 'success'
  },
  warning: {
    get short() {
      return $t('monitor.health.warning')
    },
    get label() {
      return $t('monitor.health.attention')
    },
    type: 'warning'
  },
  critical: {
    get short() {
      return $t('monitor.risk.critical')
    },
    get label() {
      return $t('monitor.health.critical')
    },
    type: 'danger'
  },
  unknown: {
    get short() {
      return $t('monitor.health.unknown')
    },
    get label() {
      return $t('monitor.health.unknown')
    },
    type: 'info'
  }
} as const

type ServerData = Operations['monitor.server.show']['response']['data']
type Network = ServerData['network']
type Health = {
  status: keyof typeof healthStates
  alerts: Array<ServerData['health']['alerts'][number] & { severity: 'warning' | 'critical' }>
}
export type ServerSummary = NonNullable<
  Operations['monitor.overview.show']['response']['data']['server']
> & {
  health: Health
}

// 刷新时先隐藏本地地址，防止继续展示上次获得的标识信息。
export type ServerSnapshot = Omit<ServerData, 'network'> & {
  health: Health
  issues: Array<
    ServerData['issues'][number] & {
      section: 'system' | 'cpu' | 'memory' | 'disk' | 'process' | 'network'
      code: 'unsupported' | 'unavailable' | 'timeout' | 'limit_reached'
    }
  >
  network: Omit<Network, 'internal_addresses' | 'external_addresses'> & {
    internal_addresses: Network['internal_addresses'] | null
    external_addresses: Network['external_addresses'] | null
  }
}
