export type ExcelReceipt = { task_id: number }

// 插件可按资源名补充导出筛选字段。
export interface ExcelExportFilters {
  [resource: string]: Record<string, unknown>
}

export interface ExcelTask {
  id: number
  name: string
  created_at: string | null
  can_download: boolean
  file_expired: boolean
  error: string
  failed: number
  succeeded: number
  total: number
  type: 'import' | 'export'
  status: 1 | 2 | 3 | 4
}
