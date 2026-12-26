export interface NotificationItem {
  id: number
  title: string
  content: string
  type: string
  data: unknown
  created_at: string
  read_at: string | null
}

export type NotificationQuery = Partial<Api.Common.CommonSearchParams> & {
  category?: string
  through_id?: number
  unread?: boolean
}
export type NotificationSummaryQuery = { by_category?: boolean }
export interface NotificationSummary {
  by_category?: Record<string, number>
  latest_id: number
  unread_count: number
}
export type NotificationReadResult = NotificationItem
export type NotificationReadAllInput = { category?: string; through_id: number }
export type NotificationReadCount = { updated: number }
