import { $t } from '@/locales'
import { DataRange } from '../../api'

export const dataRanges = [
  DataRange.Unset,
  DataRange.All,
  DataRange.Self,
  DataRange.Department,
  DataRange.DepartmentAndDescendants,
  DataRange.Custom
]

const labels = {
  [DataRange.Unset]: () => $t('admin.role.scope_unset'),
  [DataRange.All]: () => $t('admin.role.all'),
  [DataRange.Self]: () => $t('admin.role.self'),
  [DataRange.Department]: () => $t('admin.role.department'),
  [DataRange.DepartmentAndDescendants]: () => $t('admin.role.descendants'),
  [DataRange.Custom]: () => $t('admin.role.custom')
}

export function dataRangeLabel(value = DataRange.Unset) {
  return labels[value]()
}
