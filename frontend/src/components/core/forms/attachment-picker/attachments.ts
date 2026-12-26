import { adminRequest } from '@/utils/http'
import type { FileDetail, FileFilters, FileRow, Folder } from '@/types/api/file'

export type Attachment = FileRow
export type SelectedAttachment = FileDetail
export type Summary = { folders: Folder[] }
export type Filters = Omit<FileFilters, 'provider'>

export const listFiles = (params: Filters & Api.Common.CommonSearchParams, signal: AbortSignal) =>
  adminRequest.page<Attachment>({ url: '/files', params, signal })

export const getSummary = (params: Pick<Filters, 'scope'>, signal: AbortSignal) =>
  adminRequest.get<Summary>({ url: '/files/summary', params, signal, showErrorMessage: false })

// The list omits storage paths. Resolve only the confirmed selection.
export const selectedAttachments = (files: Attachment[], signal: AbortSignal) =>
  Promise.all(
    files.map(({ id }) => adminRequest.get<SelectedAttachment>({ url: `/files/${id}`, signal }))
  )
