import { $t } from '@/locales'
import type { Operations } from '../../types/api.generated'

type Sessions = Operations['monitor.sessions.index']
type SessionState = keyof typeof sessionStates
export type SessionRow = Sessions['response']['data'][number] & { state: SessionState }
export type SessionDetail = Operations['monitor.sessions.show']['response']['data'] & {
  state: SessionState
}
export type SessionSummary = Operations['monitor.sessions.summary']['response']['data']
export type SessionFilters = Sessions['query'] & { state?: SessionState }

export const sessionStates = {
  get active() {
    return $t('monitor.session.active')
  },
  get idle() {
    return $t('monitor.session.idle')
  },
  get unknown() {
    return $t('monitor.session.unknown')
  }
}

export function sessionDuration(seconds: number | null) {
  if (seconds == null) return '—'
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return hours
    ? $t('monitor.time.hours', { hours, minutes })
    : $t('monitor.time.minutes', { minutes })
}
