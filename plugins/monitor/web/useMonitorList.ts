import { $t } from '@/locales'
import { computed, shallowRef } from 'vue'
import { useAction } from '@/hooks/core/useAction'
import { useTable } from '@/hooks/core/useTable'
import type { ColumnOption } from '@/types/component'
import { defaultPageSize, pageLoader } from './api'
import { useMonitorIdentity } from './useMonitorIdentity'
import { useMonitorSnapshot } from './useMonitorSnapshot'

export function useMonitorList<Row, Filters extends object, Summary>(options: {
  url: string
  permission: string
  filters: Filters
  columnsFactory: () => ColumnOption<Row>[]
  detailWidth: number
  onIdentityChange?: () => void
}) {
  const { url, permission, filters, columnsFactory, detailWidth } = options
  const { hasAction } = useAction()
  const canList = computed(() => hasAction(permission + '.index'))
  const canShow = computed(() => hasAction(permission + '.show'))
  const canSummary = computed(() => hasAction(permission + '.summary'))
  const selected = shallowRef<Row | null>(null)

  function showDetail(row: Row) {
    selected.value = row
  }

  function closeDetail() {
    selected.value = null
  }

  const summary = useMonitorSnapshot<Summary>(url + '/summary', { enabled: canSummary })
  const table = useTable({
    core: {
      immediate: canList.value,
      apiFn: pageLoader<Row, Filters>(url, closeDetail),
      apiParams: { size: defaultPageSize, ...filters },
      columnsFactory
    }
  })

  // 详情操作跟随实时权限，不参与用户勾选和排序。
  const operation = computed<ColumnOption<Row>>(() => ({
    prop: 'operation',
    label: $t('monitor.common.actions'),
    fixed: 'right',
    width: detailWidth,
    useSlot: true
  }))
  const tableProps = computed(() => {
    const props = table.tableProps.value
    if (!canShow.value) return props
    return { ...props, columns: [...(props.columns ?? []), operation.value] }
  })

  function reloadList() {
    if (canList.value) return table.refreshCreate()
  }

  const identity = useMonitorIdentity(
    closeDetail,
    table.cancelRequest,
    table.clearData,
    reloadList,
    summary.reset,
    () => options.onIdentityChange?.()
  )

  return {
    tableProps,
    columnChecks: table.columnChecks,
    search: table.search,
    resetSearchParams: table.resetSearchParams,
    refreshData: table.refreshData,
    hasData: table.hasData,
    summary: summary.data,
    summaryFailed: summary.failed,
    loading: computed(() => table.loading.value || summary.loading.value),
    refresh: () => Promise.all([canList.value && table.refreshData(), summary.load()]),
    refreshFirstPage: () => Promise.all([reloadList(), summary.load()]),
    canList,
    canSummary,
    canShow,
    selected,
    showDetail,
    closeDetail,
    identity
  }
}
