import type { ObjectDirective } from 'vue'
import type { FieldItem } from '@/components/core/forms/controls'

export interface PageForm {
  kind: 'form'
  readonly disabled: boolean
  getFields(): FieldItem<string>[]
  hasSlot(key: string): boolean
  isRequired(key: string): boolean
  getFieldValue(key: string): unknown
  setFieldValue(key: string, value: unknown): boolean
  trackModel(): () => boolean
}

export interface PageSearch {
  kind: 'search'
  getFields(): FieldItem<string>[]
}

export interface PageTable {
  kind: 'table'
  readonly loading: boolean
  readonly pagination?: Api.Common.PaginationParams
  getColumnLabels(): unknown[]
  getFilterKeys(): string[]
  getSelection(limit: number): { count: number; ids: unknown[] }
}

type PageControl = PageForm | PageSearch | PageTable

// Keep the live API on the mounted element's lifetime, never serialize data to HTML.
const controls = new WeakMap<HTMLElement, PageControl>()

export const vPageControl: ObjectDirective<HTMLElement, PageControl> = {
  mounted(element, { value }) {
    controls.set(element, value)
    element.dataset.adminControl = value.kind
  },
  unmounted(element) {
    controls.delete(element)
  }
}

export function pageControl(element: HTMLElement) {
  return controls.get(element)
}
