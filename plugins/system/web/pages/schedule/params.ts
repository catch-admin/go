import { $t } from '@/locales'
export interface ParamRow {
  key: string
  type: '字符串' | '数字' | '布尔值' | 'JSON'
  value: string
}

function lengthError(json: string) {
  return json.length > 16000 && [...json.trim()].length > 16000 ? $t('system.params.too_long') : ''
}

function parse(json: string) {
  let unsafe = false
  const value = JSON.parse(json, (_, v) => {
    if (
      typeof v === 'number' &&
      (!Number.isFinite(v) || (Number.isInteger(v) && !Number.isSafeInteger(v)))
    )
      unsafe = true
    return v
  })
  return { value, unsafe }
}

export function readParams(json: string): {
  rows?: ParamRow[]
  formatted?: string
  error?: string
  hint?: string
} {
  if (!json.trim()) return { rows: [] }
  const error = lengthError(json)
  if (error) return { error }
  try {
    const { value, unsafe } = parse(json)
    // Keep the original JSON text when converting through a JS number would lose digits.
    if (unsafe) return { hint: $t('system.params.unsafe') }
    const pretty = JSON.stringify(value, null, 2)
    const formatted = lengthError(pretty) ? undefined : pretty
    if (value === null || typeof value !== 'object' || Array.isArray(value)) {
      return { formatted, hint: $t('system.params.pairs_only') }
    }
    const rows: ParamRow[] = []
    for (const [key, item] of Object.entries(value)) {
      if (!key.trim()) return { formatted, hint: $t('system.params.empty_name') }
      const type =
        typeof item === 'string'
          ? '字符串'
          : typeof item === 'number'
            ? '数字'
            : typeof item === 'boolean'
              ? '布尔值'
              : 'JSON'
      rows.push({ key, type, value: type === '字符串' ? String(item) : JSON.stringify(item) })
    }
    return { rows, formatted, hint: formatted ? '' : $t('system.params.format_limit') }
  } catch {
    return { error: $t('system.params.invalid_json') }
  }
}

export function writeParams(rows: ParamRow[]) {
  const values = new Map<string, unknown>()
  for (const [i, { key, type, value }] of rows.entries()) {
    if (!key && !value && type === '字符串') continue
    const row = i + 1
    if (!key.trim()) return { error: $t('system.params.missing_key', { row }) }
    if (values.has(key)) return { error: $t('system.params.duplicate', { row }) }
    if (type === '字符串') {
      values.set(key, value)
      continue
    }
    try {
      const parsed = parse(value)
      if (parsed.unsafe) return { error: $t('system.params.unsafe_row', { row }) }
      if (type === '数字' && typeof parsed.value !== 'number')
        return { error: $t('system.params.enter_number', { row }) }
      if (type === '布尔值' && typeof parsed.value !== 'boolean')
        return { error: $t('system.params.choose_boolean', { row }) }
      values.set(key, parsed.value)
    } catch {
      return {
        error:
          type === '数字'
            ? $t('system.params.enter_number', { row })
            : $t('system.params.invalid_row', { row })
      }
    }
  }
  const json = values.size ? JSON.stringify(Object.fromEntries(values)) : ''
  return { json, error: lengthError(json) }
}
