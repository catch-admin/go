import { computed } from 'vue'
import { $t } from '@/locales'
import type { SearchFormItem } from '@/components/core/forms/admin-search-bar/index.vue'
import type { ColumnOption } from '@/types/component'
import { searchSelect } from '@/utils/form/fields'
import { keywordField, labelOptions } from '../../fields'
import { formatTime } from '@/utils/time'
import { levels, statuses, types, type EventRow } from './types'

function dateField(key: 'from' | 'to', label: string): SearchFormItem {
  return {
    key,
    label,
    type: 'datetime',
    span: 7,
    props: {
      type: 'datetime',
      format: 'YYYY-MM-DD HH:mm',
      valueFormat: 'YYYY-MM-DD[T]HH:mm',
      placeholder: label,
      ariaLabel: label
    }
  }
}

export const searchItems = computed<SearchFormItem[]>(() => [
  keywordField($t('monitor.audit.query'), $t('monitor.audit.search')),
  searchSelect(
    'level',
    $t('monitor.audit.level'),
    $t('monitor.audit.allLevels'),
    labelOptions(levels)
  ),
  searchSelect(
    'status',
    $t('monitor.audit.status'),
    $t('monitor.audit.allStatuses'),
    labelOptions(statuses)
  ),
  searchSelect('type', $t('monitor.audit.type'), $t('monitor.audit.allTypes'), labelOptions(types)),
  {
    key: 'scope',
    label: $t('monitor.audit.scope'),
    span: 5,
    type: 'select',
    props: {
      options: labelOptions({ all: $t('monitor.audit.all'), open: $t('monitor.audit.openOnly') })
    }
  },
  dateField('from', $t('monitor.audit.from')),
  dateField('to', $t('monitor.audit.to'))
])

export function columnsFactory(): ColumnOption<EventRow>[] {
  return [
    {
      prop: 'event_no',
      label: $t('monitor.audit.eventId'),
      minWidth: 220,
      showOverflowTooltip: true
    },
    {
      prop: 'title',
      label: $t('monitor.audit.event'),
      minWidth: 150,
      showOverflowTooltip: true,
      disabled: true
    },
    { prop: 'level', label: $t('monitor.audit.risk'), width: 110, useSlot: true },
    { prop: 'score', label: $t('monitor.audit.score'), width: 70 },
    { prop: 'status', label: $t('monitor.audit.status'), width: 148, useSlot: true },
    {
      prop: 'username',
      label: $t('monitor.audit.user'),
      minWidth: 110,
      formatter: (row) => row.username || '—'
    },
    { prop: 'ip', label: $t('monitor.audit.ip'), minWidth: 130, formatter: (row) => row.ip || '—' },
    { prop: 'trigger_count', label: $t('monitor.audit.count'), width: 70 },
    {
      prop: 'last_at',
      label: $t('monitor.audit.last'),
      minWidth: 165,
      formatter: (row) => formatTime(row.last_at)
    }
  ]
}
