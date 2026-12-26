import { adminRequest } from '@/utils/http'
import type {
  NotificationItem,
  NotificationQuery,
  NotificationReadAllInput,
  NotificationReadCount,
  NotificationReadResult,
  NotificationSummary,
  NotificationSummaryQuery
} from '@/types/api/notification'

export type * from '@/types/api/notification'

const inbox = '/user/notifications'

export function getNotificationSummary(signal: AbortSignal, params?: NotificationSummaryQuery) {
  return adminRequest.get<NotificationSummary>({
    url: `${inbox}/summary`,
    params,
    signal,
    showErrorMessage: false
  })
}

export function getNotifications(
  unread: boolean,
  throughId: number | undefined,
  signal: AbortSignal
) {
  return adminRequest.page<NotificationItem>({
    url: inbox,
    params: {
      size: 5,
      unread: unread || undefined,
      through_id: throughId
    } satisfies NotificationQuery,
    signal,
    showErrorMessage: false
  })
}

export function markNotificationRead(id: number, signal: AbortSignal) {
  return adminRequest.put<NotificationReadResult>({ url: `${inbox}/${id}/read`, signal })
}

export function markNotificationsRead(throughId: number, signal: AbortSignal) {
  return adminRequest.put<NotificationReadCount>({
    url: `${inbox}/read`,
    data: { through_id: throughId } satisfies NotificationReadAllInput,
    signal
  })
}
