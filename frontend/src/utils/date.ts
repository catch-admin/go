import i18n from '@/locales'
export function formatDateTime(value?: string | null, fallback = '—') {
  if (!value) return fallback
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? fallback
    : date.toLocaleString(i18n.global.locale.value === 'zh' ? 'zh-CN' : 'en-US', { hour12: false })
}
