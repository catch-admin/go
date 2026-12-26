import i18n from '@/locales'
import { computed } from 'vue'
import { useSystemConfigStore } from '@/store/modules/systemConfig'

export const timeZone = computed(() => useSystemConfigStore().config?.timezone)

const clocks = computed(() => {
  const locale = i18n.global.locale.value === 'zh' ? 'zh-CN' : 'en-US'
  const options = {
    timeZone: timeZone.value,
    hourCycle: 'h23',
    hour: '2-digit',
    minute: '2-digit'
  } as const
  return {
    minute: new Intl.DateTimeFormat(locale, options),
    second: new Intl.DateTimeFormat(locale, { ...options, second: '2-digit' }),
    full: new Intl.DateTimeFormat(locale, {
      ...options,
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      second: '2-digit'
    })
  }
})

export function formatTime(
  value?: string | number | null,
  precision: keyof typeof clocks.value = 'full'
) {
  const timestamp = typeof value === 'number' ? value : Date.parse(value ?? '')
  return Number.isFinite(timestamp) ? clocks.value[precision].format(timestamp) : '—'
}

export function displayTime(at: string | null, reference: number) {
  const [date, time] = formatTime(at).split(' ')
  return date === formatTime(reference).split(' ')[0] ? time?.slice(0, 5) : date
}
