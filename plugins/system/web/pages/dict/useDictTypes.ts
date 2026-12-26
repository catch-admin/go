import { computed, ref, shallowRef, watch } from 'vue'
import { useTable } from '@/hooks/core/useTable'
import { getDicts, type DictFilters } from '../../api'

export function useDictTypes() {
  const filters = ref<DictFilters>({})
  const selectedId = shallowRef<number>()
  const table = useTable({
    core: { apiFn: getDicts, apiParams: { size: 10 } }
  })
  const selected = computed(() => table.data.value.find((row) => row.id === selectedId.value))

  watch(table.data, (rows) => {
    if (!selected.value) selectedId.value = rows[0]?.id
  })

  function applyFilters() {
    return table.search({
      keyword: filters.value.keyword?.trim() || undefined,
      status: filters.value.status
    })
  }

  function selectCreated(id: number) {
    filters.value = {}
    selectedId.value = id
    return applyFilters()
  }

  return {
    data: table.data,
    pagination: table.pagination,
    loading: table.loading,
    error: table.error,
    handleCurrentChange: table.handleCurrentChange,
    refreshData: table.refreshData,
    // 编辑名称或启停也可能移除筛选结果的最后一行。
    refreshAfterChange: table.refreshRemove,
    filters,
    selectedId,
    selected,
    applyFilters,
    selectCreated
  }
}
