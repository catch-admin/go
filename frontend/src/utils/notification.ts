import { $t } from '@/locales'
import FileSaver from 'file-saver'
import { downloadExcelTask } from '@/api/excel'
import type { NotificationItem } from '@/types/api/notification'

export function notificationAction(item: NotificationItem) {
  const rejected = item.type === 'excel.import.rejected'
  if (!rejected && item.type !== 'excel.export.completed') return
  const { data } = item
  if (!data || typeof data !== 'object' || !('task_id' in data)) return
  const id = data.task_id
  if (typeof id !== 'number' || !Number.isSafeInteger(id) || id <= 0) return

  return {
    label: rejected ? 'notice.corrections' : 'notice.download',
    async run() {
      const blob = await downloadExcelTask(id)
      FileSaver.saveAs(
        blob,
        `${rejected ? $t('excel.corrections') : $t('excel.result')}-${id}.xlsx`
      )
    }
  }
}
