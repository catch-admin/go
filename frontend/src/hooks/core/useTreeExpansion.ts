import { computed, shallowRef, toValue, watchEffect, type MaybeRefOrGetter } from 'vue'
import { treeBranches } from '@/utils/tree'

export interface TreeExpansionOptions<T> {
  rowKey?: string | ((row: T) => string)
  children?: string
  defaultExpanded?: boolean
  filtering?: boolean
  loading?: boolean
}

export function useTreeExpansion<T extends Record<string, any>>(
  rows: MaybeRefOrGetter<T[]>,
  options: MaybeRefOrGetter<TreeExpansionOptions<T>> = {}
) {
  const config = computed(() => toValue(options))
  function keyOf(row: T) {
    const key = config.value.rowKey ?? 'id'
    if (typeof key === 'function') return String(key(row))
    return String(key.split('.').reduce((value, part) => value[part], row))
  }

  const branches = computed(() => treeBranches(toValue(rows), config.value.children).map(keyOf))
  const filtering = computed(() => !!config.value.filtering)
  const expandedKeys = shallowRef<string[]>([])
  const hasBranches = computed(() => branches.value.length > 0)
  const allExpanded = computed(
    () => hasBranches.value && expandedKeys.value.length === branches.value.length
  )

  // 筛选只临时展开命中的路径，清空筛选后按完整树上的选择恢复。
  const saved = new Map<string, boolean>()
  watchEffect(() => {
    if (config.value.loading) return
    const keys = branches.value
    if (filtering.value) {
      expandedKeys.value = keys
      return
    }
    const current = new Set(keys)
    for (const key of saved.keys()) {
      if (!current.has(key)) saved.delete(key)
    }
    expandedKeys.value = keys.filter((key) => saved.get(key) ?? config.value.defaultExpanded)
  })

  function toggleAll() {
    const expand = !allExpanded.value
    if (!filtering.value) {
      for (const key of branches.value) saved.set(key, expand)
    }
    expandedKeys.value = expand ? branches.value : []
  }

  function onExpandChange(row: T, expanded: boolean | T[]) {
    if (typeof expanded !== 'boolean') return
    const key = keyOf(row)
    if (!branches.value.includes(key)) return
    const keys = new Set(expandedKeys.value)
    if (expanded) keys.add(key)
    else keys.delete(key)
    if (!filtering.value) saved.set(key, expanded)
    expandedKeys.value = [...keys]
  }

  return { expandedKeys, hasBranches, allExpanded, toggleAll, onExpandChange }
}
