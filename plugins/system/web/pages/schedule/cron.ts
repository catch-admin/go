import { $t } from '@/locales'

export const weekdays = () => [
  $t('system.cron.mon'),
  $t('system.cron.tue'),
  $t('system.cron.wed'),
  $t('system.cron.thu'),
  $t('system.cron.fri'),
  $t('system.cron.sat'),
  $t('system.cron.sun')
]
export const intervals = [1, 2, 3, 4, 5, 6, 10, 12, 15, 20, 30]
export const hourIntervals = [1, 2, 3, 4, 6, 8, 12]
export type Period = '分钟' | '小时' | '每天' | '每周' | '每月' | '自定义'
export interface Rule {
  period: Period
  interval: number
  hours: number
  minute: number
  time: string
  days: number[]
  date: string
}

const fields: [string, number, number, string?][] = [
  ['system.cron.minute', 0, 59],
  ['system.cron.hour', 0, 23],
  ['system.cron.date', 1, 31],
  ['system.cron.month', 1, 12, 'JAN FEB MAR APR MAY JUN JUL AUG SEP OCT NOV DEC'],
  ['system.cron.day', 0, 7, 'SUN MON TUE WED THU FRI SAT']
]

export function shiftTime(value: string, hours: number) {
  const [hour, minute] = value.split(':')
  return `${String((Number(hour) + hours + 24) % 24).padStart(2, '0')}:${minute}`
}

// Match Laravel Go's five fields, including start/step, named ranges and L.
function expand(part: string, index: number) {
  const [labelKey, min, max, names] = fields[index]
  const values = new Set<number>()
  function number(text: string) {
    const named = names?.split(' ').indexOf(text) ?? -1
    const value = named !== -1 ? named + min : /^\+?\d+$/.test(text) ? Number(text) : NaN
    if (!(value >= min && value <= max))
      throw Error($t('system.cron.range', { label: $t(labelKey), min, max }))
    return value
  }
  for (const token of part.split(',')) {
    if (index === 2 && token === 'L') continue
    const [span, size = '1', extra] = token.split('/')
    if (extra != null || !/^\+?\d+$/.test(size) || +size < 1 || !Number.isSafeInteger(+size)) {
      throw Error($t('system.cron.step', { label: $t(labelKey) }))
    }
    const [start, end, rest] = span.split('-')
    if (rest != null) throw Error($t('system.cron.invalid_range', { label: $t(labelKey) }))
    const low = span === '*' ? min : number(start)
    const high = end != null ? number(end) : span === '*' || token.includes('/') ? max : low
    if (low > high) throw Error($t('system.cron.reverse_range', { label: $t(labelKey) }))
    for (let i = low; i <= high; i += +size) values.add(index === 4 && i === 7 ? 0 : i)
  }
  return [...values].sort((a, b) => a - b)
}

function parse(cron: string) {
  const parts = cron.trim().toUpperCase().split(/\s+/)
  if (parts.length !== 5) throw Error($t('system.cron.fields'))
  return { parts, values: parts.map(expand) }
}

export function forecast(cron: string, between: string[], now: number) {
  if (!cron.trim()) return { error: $t('system.cron.required'), times: [] }
  try {
    const times = preview(cron, between, now)
    if (times.length) return { times, error: '' }
    const conflict = between.length && preview(cron, [], now).length
    return {
      times,
      error: conflict ? $t('system.cron.conflict') : $t('system.cron.no_match')
    }
  } catch (e) {
    return { times: [], error: (e as Error).message }
  }
}

function preview(cron: string, between: string[], now: number) {
  const {
    parts,
    values: [minutes, hours, dates, months, days]
  } = parse(cron)
  const [from, to] = between
  const times = hours
    .flatMap((h) => minutes.map((m) => h * 60 + m))
    .filter((minute) => {
      if (!from || !to) return true
      const at = clock(minute)
      return from <= to ? from <= at && at <= to : at >= from || at <= to
    })
  const runs: number[] = []
  if (!times.length) return runs
  const day = new Date(now)
  day.setUTCHours(0, 0, 0, 0)
  const last = parts[2].split(',').includes('L')
  const either = parts[2] !== '*' && parts[4] !== '*'
  // When both fields are restricted, matching the date OR the weekday is sufficient.
  let end = now + 1461 * 86400000
  for (; +day <= end; day.setUTCDate(day.getUTCDate() + 1)) {
    if (!months.includes(day.getUTCMonth() + 1)) continue
    const date =
      dates.includes(day.getUTCDate()) || (last && new Date(+day + 86400000).getUTCDate() === 1)
    const weekday = days.includes(day.getUTCDay())
    if (!(either ? date || weekday : date && weekday)) continue
    for (const minute of times) {
      const at = +day + minute * 60000
      if (at <= now || at > end) continue
      runs.push(at)
      end = at + 1461 * 86400000
      if (runs.length === 3) return runs
    }
  }
  return runs
}

function clock(minutes: number) {
  return [Math.floor(minutes / 60), minutes % 60].map((n) => String(n).padStart(2, '0')).join(':')
}

function shiftDays(days: number[], shift: number) {
  return days.map((n) => ((n + shift + 6) % 7) + 1).sort((a, b) => a - b)
}

export function readRule(cron: string, offset: number): Rule {
  const rule: Rule = {
    period: '自定义',
    interval: 5,
    hours: 1,
    minute: 0,
    time: '09:00',
    days: [1],
    date: '1'
  }
  let parsed
  try {
    parsed = parse(cron)
  } catch {
    return rule
  }
  const {
    parts: [m, h, d, month, w],
    values: [minutes, hours, dates, , days]
  } = parsed
  if (month !== '*') return rule
  if (d === '*' && w === '*' && h === '*') {
    const interval = m === '*' ? 1 : Number(m.match(/^\*\/(\d+)$/)?.[1])
    if (intervals.includes(interval)) return { ...rule, period: '分钟', interval }
  }
  if (d === '*' && w === '*' && minutes.length === 1) {
    const step = h === '*' ? 1 : Number(h.match(/^\*\/(\d+)$/)?.[1])
    if (hourIntervals.includes(step))
      return { ...rule, period: '小时', hours: step, minute: minutes[0] }
  }
  if (hours.length !== 1 || minutes.length !== 1) return rule
  const tomorrow = hours[0] + offset >= 24
  rule.time = shiftTime(clock(hours[0] * 60 + minutes[0]), offset)
  if (d === '*') {
    if (w === '*') return { ...rule, period: '每天' }
    return { ...rule, period: '每周', days: shiftDays(days, Number(tomorrow)) }
  }
  if (w !== '*' || (d !== 'L' && (d.includes('L') || dates.length !== 1))) return rule
  // A late UTC run on the 28th can become either the 29th or the 1st in Beijing.
  if (tomorrow && dates[0] >= 28) return rule
  const date = d === 'L' ? (tomorrow ? '1' : 'L') : String(dates[0] + Number(tomorrow))
  return { ...rule, period: '每月', date }
}

export function writeRule(rule: Rule, offset: number) {
  const { period, time, interval, minute, days, date } = rule
  if (period === '分钟') return `${interval === 1 ? '*' : '*/' + interval} * * * *`
  if (period === '小时') return `${minute} ${rule.hours === 1 ? '*' : '*/' + rule.hours} * * *`
  const [h, m] = shiftTime(time, -offset).split(':').map(Number)
  const yesterday = h + offset >= 24
  if (period === '每周') {
    if (!days.length) return ''
    const week = shiftDays(days, yesterday ? -1 : 0)
    const list = week.length > 2 && week.at(-1)! - week[0] === week.length - 1
    return `${m} ${h} * * ${list ? week[0] + '-' + week.at(-1) : week.join(',')}`
  }
  if (period === '每月') {
    if (yesterday && (date === 'L' || Number(date) > 28)) return ''
    const day = yesterday ? (date === '1' ? 'L' : Number(date) - 1) : date
    return `${m} ${h} ${day} * *`
  }
  return `${m} ${h} * * *`
}

export function weekLabel(days: number[]) {
  if (days.length === 7) return $t('system.cron.daily')
  const sorted = [...days].sort((a, b) => a - b)
  const week = weekdays()
  const names = sorted.map((d) => week[d - 1])
  const span = days.length > 2 && sorted.at(-1)! - sorted[0] === days.length - 1
  return span
    ? $t('system.cron.week_span', { start: names[0], end: names.at(-1) })
    : $t('system.cron.weekday', { day: names.join($t('system.ui.separator')) })
}

export function describe(cron: string, offset: number) {
  const { period, interval, hours, minute, time, days, date } = readRule(cron, offset)
  switch (period) {
    case '分钟':
      return interval === 1
        ? $t('system.cron.every_minute')
        : $t('system.cron.every_minutes', interval)
    case '小时':
      if (hours > 1) return $t('system.cron.hourly_interval', { hours, minute })
      return minute ? $t('system.cron.hourly_minute', { minute }) : $t('system.cron.hourly')
    case '每天':
      return $t('system.cron.daily_at', { time })
    case '每周':
      return days.length === 7
        ? $t('system.cron.daily_at', { time })
        : $t('system.cron.weekly_at', { days: weekLabel(days), time })
    case '每月':
      return date === 'L'
        ? $t('system.cron.month_end_at', { time })
        : $t('system.cron.monthly_at', { date, time })
    default:
      return $t('system.cron.custom_period')
  }
}
