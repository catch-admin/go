import { $t } from '@/locales'
import { adminRequest } from '@/utils/http'
import { fileError, missingUploadConfig } from '@/utils/upload'
import type { ExcelExportFilters, ExcelReceipt, ExcelTask } from '@/types/api/excel'

export type * from '@/types/api/excel'

export const downloadTemplate = (resource: string) =>
  adminRequest.get<Blob>({ url: `/${resource}/template`, responseType: 'blob' })

export function excelFileError(file: File, upload?: { extensions: string[]; file_kb: number }) {
  if (!upload) return missingUploadConfig()
  if (!upload.extensions.includes('xlsx')) return $t('excel.disabled')
  if (!/\.xlsx$/i.test(file.name)) return $t('excel.invalid')
  return fileError(file, upload.file_kb)
}

export function importExcel(resource: string, file: File) {
  const data = new FormData()
  data.append('file', file)
  return adminRequest.post<ExcelReceipt>({
    url: `/${resource}/import`,
    data,
    timeout: 60000
  })
}

export const exportExcel = <R extends string>(resource: R, filters?: ExcelExportFilters[R]) =>
  adminRequest.post<ExcelReceipt>({
    url: `/${resource}/export`,
    data: filters ?? {}
  })

export const getExcelTasks = (params: Api.Common.CommonSearchParams, signal?: AbortSignal) =>
  adminRequest.page<ExcelTask>({ url: '/excel-tasks', params, signal })

export const downloadExcelTask = (id: number) =>
  adminRequest.get<Blob>({
    url: `/excel-tasks/${id}/download`,
    responseType: 'blob'
  })
