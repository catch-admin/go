export type FileKind = 'image' | 'document' | 'video' | 'audio' | 'archive' | 'other'

export interface FileRow {
  id: number
  display_name: string
  original_name: string
  kind: FileKind
  mime_type: string
  size_bytes: number
  folder_id: number
  folder_name: string
  creator_id: number
  creator_name: string
  created_at: string
  provider: string
  storage_name: string
  is_public: boolean
}

export interface FileDetail extends FileRow {
  disk: string
  object_key: string
}

export interface Folder {
  id: number
  parent_id: number
  name: string
  count: number
  children: Folder[]
}

export interface FileFilters {
  scope: 'self' | 'all'
  folder_id?: string
  keyword?: string
  kind?: FileRow['kind']
  provider?: string
}

export interface UploadedFile {
  id: number
  disk: string
  path: string
  original_name: string
  mime_type: string
  size: number
  is_public: boolean
  url: string | null
}

export type FileContentQuery = { disposition?: 'inline' | 'attachment' }
export type FileContentResponse = Blob

export interface UploadOptions {
  folderId?: number
  signal?: AbortSignal
  onProgress?: (percent: number) => void
}
