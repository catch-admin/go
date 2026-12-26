import { $t } from '@/locales'
import type { SystemConfig } from '@/types/api/system'

type UploadPolicy = SystemConfig['upload']

export const missingUploadConfig = () => $t('upload.noConfig')

export function fileError(file: File, limitKB: number) {
  if (Array.from(file.name).length > 255) return $t('upload.longName')
  if (!file.size) return $t('upload.empty')
  if (file.size > limitKB * 1024) return $t('upload.tooLarge', { max: limitKB })
}

export function uploadError(file: File, policy: UploadPolicy | undefined, image: boolean) {
  if (!policy) return missingUploadConfig()
  const ext = file.name.match(/\.([^.]+)$/)?.[1].toLowerCase()
  if (!ext || !policy.extensions.includes(ext)) return $t('upload.unsupported')
  const isImage = policy.image_extensions.includes(ext)
  if (!isImage && (image || file.type.startsWith('image/'))) return $t('upload.badImage')
  return fileError(file, isImage ? policy.image_kb : policy.file_kb)
}
