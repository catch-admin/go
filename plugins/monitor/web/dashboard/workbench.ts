import { $t } from '@/locales'

export function riskLabel(
  page: { total: number; data: { level: string }[] },
  distribution?: { critical: number; high: number }
) {
  if (!distribution && page.total > page.data.length) return ''
  for (const level of ['critical', 'high'] as const) {
    const count = distribution?.[level] ?? page.data.filter((row) => row.level === level).length
    if (count)
      return $t(level === 'critical' ? 'admin.tasks.critical' : 'admin.tasks.high', { count })
  }
  return ''
}

type Metric = 'cpu_percent' | 'memory_percent' | 'disk_percent'
export function minuteSeries(
  asOf: string,
  minutes: number,
  samples: ({ sampled_at: string } & Partial<Record<Metric, number | null>>)[],
  metric: Metric
) {
  const end = Math.floor(Date.parse(asOf) / 60000)
  const byMinute = new Map(
    samples.map((s) => [Math.floor(Date.parse(s.sampled_at) / 60000), s[metric]])
  )
  return Array.from({ length: minutes }, (_, index) => {
    const minute = end - minutes + 1 + index
    return { time: minute * 60000, value: byMinute.get(minute) ?? null }
  })
}
