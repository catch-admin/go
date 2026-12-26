import { $t } from '@/locales'
import { ElMessageBox } from 'element-plus'

export async function confirmAction(
  message: string,
  title: string,
  action: string
): Promise<boolean> {
  try {
    await ElMessageBox.confirm(message, title, {
      type: 'warning',
      confirmButtonText: action,
      cancelButtonText: $t('common.cancel')
    })
    return true
  } catch (reason) {
    if (reason === 'cancel' || reason === 'close') return false
    throw reason
  }
}
