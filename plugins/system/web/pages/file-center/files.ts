import { $t, formatMenuTitle } from '@/locales'
import { adminRequest as request } from '@/utils/http'
import type {
  FileContentQuery,
  FileContentResponse,
  FileDetail,
  FileFilters,
  FileRow,
  Folder
} from '@/types/api/file'
import type { FileShareQuery, FileShareResponse, Operations } from '../../types/api.generated'

type Rename = Operations['permission.files.update']
type Move = Operations['permission.files.move']
type Remove = Operations['permission.files.destroy']
type CreateFolder = Operations['permission.file-folders.store']
type UpdateFolder = Operations['permission.file-folders.update']
type SummaryResult = Operations['permission.files.summary']['response']['data']

export interface Summary extends SummaryResult {
  folders: Folder[]
}

// Accounts with list access may not have permission to read the summary.
export const defaultProviders = [
  {
    value: 'oss',
    get label() {
      return $t('system.navigation.oss')
    }
  },
  {
    value: 'cos',
    get label() {
      return $t('system.navigation.cos')
    }
  },
  {
    value: 'kodo',
    get label() {
      return $t('system.navigation.kodo')
    }
  },
  {
    value: 'local',
    get label() {
      return $t('system.navigation.local')
    }
  }
]

export function providerLabel(code: string, summary?: Summary) {
  return formatMenuTitle(
    (summary?.providers ?? defaultProviders).find((p) => p.value === code)?.label ?? code
  )
}

export function uploadLocation(summary: Summary) {
  return summary.write_provider
    ? summary.write_name + ' · ' + providerLabel(summary.write_provider, summary)
    : $t('system.file.no_storage')
}

export const listFiles = (
  params: Api.Common.CommonSearchParams & FileFilters,
  signal?: AbortSignal
) => request.page<FileRow>({ url: '/files', params, signal })
export const getSummary = (
  params: Operations['permission.files.summary']['query'],
  signal: AbortSignal
) => request.get<Summary>({ url: '/files/summary', params, signal })
export const getFile = (id: number, signal: AbortSignal) =>
  request.get<FileDetail>({ url: `/files/${id}`, signal })
export const content = (id: number, inline: boolean, signal?: AbortSignal) =>
  request.get<FileContentResponse>({
    url: `/files/${id}/content`,
    params: { disposition: inline ? 'inline' : 'attachment' } satisfies FileContentQuery,
    responseType: 'blob',
    timeout: 60000,
    signal,
    showErrorMessage: !inline
  })
export const shareFile = (id: number, minutes: number) =>
  request.get<FileShareResponse['data']>({
    url: `/files/${id}/content`,
    params: { share_minutes: String(minutes) } satisfies FileShareQuery
  })
export const renameFile = (id: number, display_name: string) =>
  request.put<Rename['response']['data']>({
    url: `/files/${id}`,
    data: { display_name } satisfies Rename['body']
  })
export const moveFiles = (ids: number[], folder_id: number) =>
  request.post<Move['response']['data']>({
    url: '/file-moves',
    data: { ids, folder_id } satisfies Move['body']
  })
export const removeFiles = (ids: number[]) =>
  request.post<Remove['response']['data']>({
    url: '/file-deletions',
    data: { ids } satisfies Remove['body']
  })
export const createFolder = (data: CreateFolder['body']) =>
  request.post<CreateFolder['response']['data']>({
    url: '/file-folders',
    data
  })
export const updateFolder = (id: number, data: UpdateFolder['body']) =>
  request.put<UpdateFolder['response']['data']>({
    url: `/file-folders/${id}`,
    data
  })
export const removeFolder = (id: number) =>
  request.del<Operations['permission.file-folders.destroy']['response']['data']>({
    url: `/file-folders/${id}`
  })
