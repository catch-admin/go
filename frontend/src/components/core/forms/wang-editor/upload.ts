import { $t } from '@/locales'
import { uploadImage } from '@/api/upload'

export type InsertImage = (url: string, alt: string, href: string) => void

export async function uploadEditorImage(file: File, insert: InsertImage) {
  const { url, original_name } = await uploadImage(file)
  if (!url) throw new Error($t('upload.noUrl'))
  insert(url, original_name, '')
}
