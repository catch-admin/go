import { defineStore } from 'pinia'
import { computed, shallowRef } from 'vue'
import {
  getNotifications,
  getNotificationSummary,
  markNotificationRead,
  markNotificationsRead,
  type NotificationItem
} from '@/api/notification'

export const useNotificationStore = defineStore('notification', () => {
  const unreadCount = shallowRef(0)
  const summaryReady = shallowRef(false)
  const latestId = shallowRef(0)
  const items = shallowRef<NotificationItem[]>([])
  const unreadOnly = shallowRef(false)
  const hasMore = shallowRef(false)
  const loading = shallowRef(false)
  const failed = shallowRef(false)
  const saving = shallowRef(false)
  const hasUnread = computed(
    () => items.value.some((item) => !item.read_at) || unreadCount.value > 0
  )

  let summary: AbortController | undefined
  let list: AbortController | undefined
  let write: AbortController | undefined

  async function refreshSummary() {
    summary?.abort()
    summary = new AbortController()
    const { signal } = summary
    try {
      const result = await getNotificationSummary(signal)
      if (signal.aborted) return
      unreadCount.value = result.unread_count
      latestId.value = result.latest_id
      summaryReady.value = true
    } catch {
      // Keep the last known count until the next poll.
    }
  }

  async function load(more = false) {
    // Continue below the last visible ID even if an unread row has disappeared.
    const last = items.value.at(-1)
    if (more && (!hasMore.value || !last || loading.value)) return
    list?.abort()
    list = new AbortController()
    const { signal } = list
    loading.value = true
    failed.value = false
    try {
      const page = await getNotifications(
        unreadOnly.value,
        more && last ? last.id - 1 : undefined,
        signal
      )
      if (signal.aborted) return
      items.value = more ? [...items.value, ...page.data] : page.data
      hasMore.value = page.total > page.data.length
    } catch {
      if (!signal.aborted) failed.value = true
    } finally {
      if (!signal.aborted) loading.value = false
    }
  }

  function show(unread = false) {
    unreadOnly.value = unread
    items.value = []
    hasMore.value = false
    return load()
  }

  async function read(item?: NotificationItem) {
    const throughId = item?.id ?? items.value[0]?.id
    if (!throughId || saving.value || item?.read_at) return
    saving.value = true
    write = new AbortController()
    const { signal } = write
    try {
      if (item) {
        const updated = await markNotificationRead(item.id, signal)
        if (signal.aborted) return
        items.value = unreadOnly.value
          ? items.value.filter((row) => row.id !== item.id)
          : items.value.map((row) => (row.id === item.id ? updated : row))
      } else {
        await markNotificationsRead(throughId, signal)
        if (signal.aborted) return
      }
      const reload = !item || (unreadOnly.value && !items.value.length && hasMore.value)
      await Promise.all([refreshSummary(), reload && show(unreadOnly.value)])
    } catch {
      // adminRequest reports write failures. Keep the previous read state.
    } finally {
      if (!signal.aborted) saving.value = false
    }
  }

  function reset() {
    summary?.abort()
    list?.abort()
    write?.abort()
    unreadCount.value = 0
    latestId.value = 0
    summaryReady.value = false
    items.value = []
    unreadOnly.value = false
    hasMore.value = false
    loading.value = false
    failed.value = false
    saving.value = false
  }

  return {
    unreadCount,
    summaryReady,
    latestId,
    items,
    unreadOnly,
    hasMore,
    hasUnread,
    loading,
    failed,
    saving,
    refreshSummary,
    load,
    show,
    read,
    reset
  }
})
