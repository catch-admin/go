import { computed } from 'vue'
import { $t } from '@/locales'
import type { ServerSnapshot } from './types'
import { formatPercent } from '@/utils/format'
import { decimal } from '../../format'

const alerts: Record<string, [metric: string, suggestion: string]> = {
  cpu_usage: ['monitor.metric.cpu', 'monitor.server.cpuTip'],
  memory_usage: ['monitor.metric.memory', 'monitor.server.memoryTip'],
  disk_usage: ['monitor.server.rootUsage', 'monitor.server.diskTip']
}
export function formatAlert(alert: ServerSnapshot['health']['alerts'][number]) {
  const keys = alerts[alert.code]
  if (!keys || (alert.severity !== 'warning' && alert.severity !== 'critical')) return alert
  const message =
    alert.severity === 'critical' ? 'monitor.server.criticalAlert' : 'monitor.server.warningAlert'
  return { ...alert, message: $t(message, { metric: $t(keys[0]) }), suggestion: $t(keys[1]) }
}

export const unavailable = computed(() => $t('monitor.common.missing'))

export function formatBytes(value: number | string | null) {
  if (value === null) return unavailable.value
  const bytes = BigInt(value)
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB', 'EiB']
  let scale = BigInt(1)
  let index = 0
  while (bytes >= scale * BigInt(1024) && index < units.length - 1) {
    scale *= BigInt(1024)
    index++
  }
  const rounded = (bytes * BigInt(10) + scale / BigInt(2)) / scale
  return `${decimal.format(Number(rounded) / 10)} ${units[index]}`
}

export function formatUsage(value: number | null | undefined) {
  return formatPercent(value, unavailable.value)
}

export function formatDuration(seconds: number | null) {
  if (seconds === null) return unavailable.value
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor(seconds / 3600) % 24
  const minutes = Math.floor(seconds / 60) % 60
  if (days > 0) return $t('monitor.time.days', { days, hours })
  if (hours > 0) return $t('monitor.time.hours', { hours, minutes })
  if (minutes > 0) return $t('monitor.time.secondsMinutes', { minutes, total: seconds % 60 })
  return $t('monitor.time.seconds', { seconds })
}

export function identifier(value: string | number | null, visible: boolean) {
  return visible ? (value ?? unavailable.value) : $t('monitor.common.hidden')
}

export function addressList(addresses: string[] | null, visible: boolean) {
  if (!visible) return $t('monitor.common.hidden')
  if (addresses === null) return unavailable.value
  return addresses.length > 0 ? addresses.join(' · ') : $t('monitor.common.none')
}
