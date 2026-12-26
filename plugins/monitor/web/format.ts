export const bytesPerMiB = 1024 * 1024
export const decimal = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 1 })

export function formatMiB(bytes: number | null) {
  return bytes == null ? '—' : `${(bytes / bytesPerMiB).toFixed(1)} MiB`
}
