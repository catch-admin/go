import { $t } from '@/locales'
import type { Operations } from '../../types/api.generated'

export const eventsUrl = '/monitor/audit-events'
export const eventUrl = (no: string) => `${eventsUrl}/${encodeURIComponent(no)}`

export type Level = keyof typeof levels
export type Status = keyof typeof statuses
type Action = 'acknowledge' | 'resolve' | 'ignore' | 'reopen'
export type AuditType = keyof typeof types

type EventLabels = { type: AuditType; level: Level; status: Status }
type Events = Operations['monitor.audit.index']
export type EventRow = Events['response']['data'][number] & EventLabels
export type AuditFilters = Events['query'] & Partial<EventLabels> & { scope: 'all' | 'open' }
export type AuditOverview = NonNullable<
  Operations['monitor.overview.show']['response']['data']['security']
> & {
  highest_level: Level | null
}
type AuditSummary = Operations['monitor.audit.summary']['response']['data']
export interface Summary extends AuditSummary {
  highest_level: Level | null
  distribution: Pick<AuditSummary['distribution'], Level>
  recent: EventRow[]
}

type EventDetail = Operations['monitor.audit.show']['response']['data']
export interface Detail extends EventDetail {
  type: AuditType
  level: Level
  status: Status
  allowed_actions: Action[]
  actions: Array<EventDetail['actions'][number] & { action: Action }>
  // relatedLog 可能是提示文本、操作日志或登录日志。
  related_logs: (
    | string
    | {
        id: number
        username: string
        action: string
        http_code: number
        code: number | null
        created_at: string
      }
    | {
        id: number
        account: string
        status: number
        login_at: string
        browser: string | null
        platform: string | null
      }
  )[]
}

export const levels = {
  critical: {
    get label() {
      return $t('monitor.risk.critical')
    },
    type: 'danger'
  },
  high: {
    get label() {
      return $t('monitor.risk.high')
    },
    type: 'warning'
  },
  medium: {
    get label() {
      return $t('monitor.risk.medium')
    },
    type: 'primary'
  },
  low: {
    get label() {
      return $t('monitor.risk.low')
    },
    type: 'info'
  }
} as const
export const statuses = {
  pending: {
    get label() {
      return $t('monitor.status.pending')
    },
    type: 'danger'
  },
  acknowledged: {
    get label() {
      return $t('monitor.status.acknowledged')
    },
    type: 'warning'
  },
  resolved: {
    get label() {
      return $t('monitor.status.resolved')
    },
    type: 'success'
  },
  ignored: {
    get label() {
      return $t('monitor.status.ignored')
    },
    type: 'info'
  }
} as const
export const types = {
  get brute_force() {
    return $t('monitor.audit.bruteForce')
  },
  get new_ip() {
    return $t('monitor.audit.newIp')
  },
  get access_denied() {
    return $t('monitor.audit.denied')
  },
  get operation() {
    return $t('monitor.audit.operationType')
  }
}
export const actions: Record<Action, string> = {
  get acknowledge() {
    return $t('monitor.action.acknowledge')
  },
  get resolve() {
    return $t('monitor.action.resolve')
  },
  get ignore() {
    return $t('monitor.action.ignore')
  },
  get reopen() {
    return $t('monitor.action.reopen')
  }
}
