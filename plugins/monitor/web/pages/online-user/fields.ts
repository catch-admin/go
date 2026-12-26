import { computed } from 'vue'
import { $t } from '@/locales'
import type { ColumnOption } from '@/types/component'
import { searchSelect } from '@/utils/form/fields'
import { keywordField, labelOptions } from '../../fields'
import { formatTime } from '@/utils/time'
import { sessionDuration, sessionStates, type SessionRow } from './types'

export const searchItems = computed(() => [
  keywordField($t('monitor.session.query'), $t('monitor.session.search')),
  searchSelect(
    'state',
    $t('monitor.session.state'),
    $t('monitor.common.allStates'),
    labelOptions(sessionStates)
  )
])

export function columnsFactory(): ColumnOption<SessionRow>[] {
  return [
    {
      prop: 'username',
      label: $t('monitor.session.account'),
      minWidth: 145,
      useSlot: true,
      disabled: true
    },
    {
      prop: 'department',
      label: $t('monitor.session.organization'),
      minWidth: 150,
      showOverflowTooltip: true,
      formatter: (row) =>
        [row.department, ...(row.positions || [])].filter(Boolean).join(' / ') || '—'
    },
    {
      prop: 'roles',
      label: $t('monitor.session.role'),
      minWidth: 110,
      showOverflowTooltip: true,
      formatter: (row) => row.roles?.join($t('monitor.common.separator')) || '—'
    },
    { prop: 'ip', label: $t('monitor.session.ip'), minWidth: 130 },
    { prop: 'state', label: $t('monitor.common.status'), width: 165, useSlot: true },
    {
      prop: 'last_seen_at',
      label: $t('monitor.session.lastSeen'),
      minWidth: 165,
      formatter: (row) => formatTime(row.last_seen_at)
    },
    {
      prop: 'duration_seconds',
      label: $t('monitor.session.duration'),
      minWidth: 115,
      formatter: (row) => sessionDuration(row.duration_seconds)
    }
  ]
}
