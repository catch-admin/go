import { $t } from '@/locales'
import type { Operations } from '../types/api.generated'

export type DictOption = Operations['permission.dicts.options']['response']['data'][number]

const tagTypes = ['primary', 'success', 'warning', 'danger', 'info'] as const
export type DictTagType = (typeof tagTypes)[number]

// The API also accepts custom strings. Only pass supported styles to ElTag.
export const dictTagType = (value: string) => tagTypes.find((type) => type === value)

function display(item: DictOption) {
  return item.disabled ? { ...item, label: item.label + $t('system.ui.disabled_suffix') } : item
}

function missing(value: string): DictOption {
  return { value, label: value + $t('system.ui.invalid_suffix'), tag_type: null, disabled: true }
}

export function dictOption(options: readonly DictOption[], value?: string | null) {
  if (!value) return
  const item = options.find((option) => option.value === value)
  return item ? display(item) : missing(value)
}

export function fieldOptions(options: readonly DictOption[], current?: string | string[] | null) {
  const selected = new Set(Array.isArray(current) ? current : current ? [current] : [])
  const result = options.filter((item) => !item.disabled || selected.has(item.value)).map(display)
  for (const item of result) selected.delete(item.value)
  for (const value of selected) if (value) result.push(missing(value))
  return result
}
