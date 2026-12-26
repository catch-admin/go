import { $t } from '@/locales'
import type { InputProps } from 'element-plus'
import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
import type { SearchFormItem } from '@/components/core/forms/admin-search-bar/index.vue'

export function textField(
  key: string,
  label: string,
  placeholder: string,
  maxlength: number,
  props?: Partial<InputProps>
): FormItem {
  return {
    key,
    label,
    type: 'input',
    props: { placeholder, maxlength, modelModifiers: { trim: true }, ...props }
  }
}

export function parentField(label: string, data: object[], disabled = false): FormItem {
  return {
    key: 'parent_id',
    label,
    type: 'treeselect',
    props: {
      nodeKey: 'id',
      data,
      props: { label: 'name' },
      checkStrictly: true,
      filterable: true,
      disabled
    }
  }
}

export const sortField: FormItem = {
  key: 'sort',
  get label() {
    return $t('common.sort')
  },
  type: 'number',
  props: { min: 0, precision: 0 }
}

export function searchInput(key: string, label: string, placeholder: string): SearchFormItem {
  return {
    key,
    label,
    type: 'input',
    props: { placeholder, clearable: true }
  }
}

export function searchSelect(
  key: string,
  label: string,
  placeholder: string,
  options: { label: string; value: string | number }[]
): SearchFormItem {
  return {
    key,
    label,
    type: 'select',
    props: { placeholder, clearable: true, options }
  }
}
