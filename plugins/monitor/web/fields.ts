import { $t } from '@/locales'
import { searchInput } from '@/utils/form/fields'

export function countCodePoints(text: string) {
  return Array.from(text).length
}

export function labelOptions(labels: Record<string, string | { label: string }>) {
  return Object.entries(labels).map(([value, item]) => ({
    value,
    label: typeof item === 'string' ? item : item.label
  }))
}

export function keywordField(placeholder: string, ariaLabel: string) {
  const field = searchInput('keyword', $t('monitor.common.keyword'), placeholder)
  return { ...field, props: { ...field.props, ariaLabel } }
}
