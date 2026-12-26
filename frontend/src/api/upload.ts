import { adminRequest } from '@/utils/http'
import type {
  FileContentQuery,
  FileContentResponse,
  FileDetail,
  UploadedFile,
  UploadOptions
} from '@/types/api/file'

export type { FileContentQuery, FileContentResponse, UploadedFile }

function upload(url: string, file: File, { folderId = 0, signal, onProgress }: UploadOptions) {
  const data = new FormData()
  data.append('file', file)
  data.append('folder_id', String(folderId))
  return adminRequest.post<UploadedFile>({
    url,
    data,
    signal,
    timeout: 60000,
    showErrorMessage: false,
    onUploadProgress: ({ progress }) => onProgress?.(Math.round((progress ?? 0) * 100))
  })
}

export const uploadFile = (file: File, options: UploadOptions = {}) =>
  upload('/upload/file', file, options)

export const uploadImage = (file: File, options: UploadOptions = {}) =>
  upload('/upload/image', file, options)

export const getFile = (id: number, signal: AbortSignal) =>
  adminRequest.get<FileDetail>({
    url: `/files/${id}`,
    signal,
    showErrorMessage: false
  })

export const getFileContent = (id: number, signal: AbortSignal) =>
  adminRequest.get<FileContentResponse>({
    url: `/files/${id}/content`,
    params: { disposition: 'inline' } satisfies FileContentQuery,
    responseType: 'blob',
    signal,
    timeout: 60000,
    showErrorMessage: false
  })
