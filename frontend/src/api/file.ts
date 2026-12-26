import { $t } from '@/locales'
import type { FileKind } from '@/types/api/file'

export const kinds = {
  get image() {
    return $t('attachment.image')
  },
  get document() {
    return $t('attachment.document')
  },
  get video() {
    return $t('attachment.video')
  },
  get audio() {
    return $t('attachment.audio')
  },
  get archive() {
    return $t('attachment.archive')
  },
  get other() {
    return $t('attachment.other')
  }
} satisfies Record<FileKind, string>
