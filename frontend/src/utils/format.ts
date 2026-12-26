export function formatPercent(value: number | null | undefined, fallback = '—') {
  return value == null ? fallback : `${value.toFixed(1)}%`
}

export function bytes(value: number) {
  const n = Math.min(4, Math.floor(Math.log(Math.max(value, 1)) / Math.log(1024)))
  return Number((value / 1024 ** n).toFixed(2)) + ' ' + ['B', 'KB', 'MB', 'GB', 'TB'][n]
}

export function formatDuration(seconds: number, locale = 'zh') {
  const units = { day: 86400, hour: 3600, minute: 60, second: 1 }
  const parts: string[] = []
  for (const [unit, size] of Object.entries(units)) {
    const value = Math.floor(seconds / size)
    seconds %= size
    if (!value) continue
    const formatter = new Intl.NumberFormat(locale, { style: 'unit', unit, unitDisplay: 'long' })
    parts.push(formatter.format(value))
  }
  return parts.join(' ')
}
