<template>
  <Transition name="notice">
    <section
      v-show="value"
      class="admin-notification-panel admin-card-sm flex flex-col !shadow-xl"
      :aria-label="$t('notice.title')"
      @click.stop
      @keydown.esc="emit('update:value', false)"
    >
      <div class="flex-b px-4 pt-3.5">
        <span class="text-base font-medium text-g-800">{{ $t('notice.title') }}</span>
        <button
          type="button"
          class="text-xs text-theme hover:underline disabled:text-g-500 disabled:no-underline"
          :disabled="busy || !inbox.items.length || !inbox.hasUnread"
          @click="inbox.read()"
        >
          {{ $t('notice.readAll') }}
        </button>
      </div>
      <div class="flex gap-5 border-b-d px-4">
        <button
          v-for="unread in [false, true]"
          :key="String(unread)"
          type="button"
          class="h-11 text-[13px] text-g-700 hover:text-theme"
          :class="{ 'bar-active': inbox.unreadOnly === unread }"
          :aria-pressed="inbox.unreadOnly === unread"
          :disabled="inbox.saving"
          @click="select(unread)"
        >
          {{ $t(unread ? 'notice.unread' : 'notice.all')
          }}<span v-if="unread"> ({{ inbox.unreadCount }})</span>
        </button>
      </div>

      <button
        v-if="updated"
        type="button"
        class="bg-theme/10 py-2 text-xs text-theme"
        :disabled="busy"
        @click="select(inbox.unreadOnly)"
      >
        {{ $t('notice.refresh') }}
      </button>

      <div
        ref="scroll"
        class="scrollbar-thin min-h-0 flex-1 overflow-y-auto overscroll-contain"
        :aria-busy="inbox.loading"
      >
        <ul v-if="rows.length">
          <li
            v-for="{ item, action } in rows"
            :key="item.id"
            class="flex items-start gap-3 border-b-d px-3.5 py-3 last:border-b-0 hover:bg-hover-color"
          >
            <span
              class="relative flex-cc size-9 shrink-0 rounded-full"
              :class="item.read_at ? 'bg-g-200/60 text-g-500' : 'bg-theme/12 text-theme'"
            >
              <SvgIcon
                :icon="item.read_at ? 'ri:mail-open-line' : 'ri:notification-3-line'"
                class="text-lg"
              />
              <span
                v-if="!item.read_at"
                class="absolute top-0 right-0 size-2 rounded-full bg-danger"
              ></span>
            </span>
            <div class="min-w-0 flex-1">
              <button
                type="button"
                class="block w-full text-left [overflow-wrap:anywhere]"
                :disabled="busy"
                :aria-label="item.read_at ? item.title : item.title + ' · ' + $t('notice.read')"
                @click="openItem(item)"
              >
                <span
                  class="block text-sm leading-5"
                  :class="item.read_at ? 'text-g-600' : 'font-medium text-g-900'"
                >
                  {{ item.title }}
                </span>
                <span
                  v-if="item.content"
                  class="mt-1 block text-xs leading-4.5 whitespace-pre-line text-g-600"
                  :class="{ 'line-clamp-2': expanded !== item.id && !inbox.unreadOnly }"
                  >{{ item.content }}</span
                >
              </button>
              <div class="mt-1.5 flex flex-wrap items-center justify-between gap-x-2 text-xs">
                <time class="text-g-500" :datetime="item.created_at">{{
                  formatDateTime(item.created_at)
                }}</time>
                <ElButton
                  v-if="action"
                  link
                  type="primary"
                  size="small"
                  :loading="isPending(item.id)"
                  :disabled="busy"
                  @click="perform(item, action.run)"
                >
                  {{ $t(action.label) }}
                </ElButton>
              </div>
            </div>
          </li>
        </ul>
        <div
          v-else
          class="flex-cc h-full flex-col gap-3 text-center text-xs text-g-500"
          role="status"
        >
          <template v-if="inbox.loading">{{ $t('notice.loading') }}</template>
          <template v-else-if="inbox.failed">
            {{ $t('notice.failed') }}
            <ElButton @click="select(inbox.unreadOnly)">{{ $t('notice.retry') }}</ElButton>
          </template>
          <template v-else>
            <SvgIcon icon="ri:inbox-line" class="text-5xl" />
            {{ $t(inbox.unreadOnly ? 'notice.emptyUnread' : 'notice.empty') }}
          </template>
        </div>
      </div>
      <div v-if="rows.length && (inbox.hasMore || inbox.failed)" class="px-3.5 py-3">
        <ElButton
          class="w-full"
          :loading="inbox.loading"
          :disabled="busy"
          @click="inbox.load(true)"
        >
          {{ $t(inbox.failed ? 'notice.retry' : 'notice.more') }}
        </ElButton>
      </div>
    </section>
  </Transition>
</template>

<script setup lang="ts">
  import { computed, shallowRef, useTemplateRef, watch } from 'vue'
  import type { NotificationItem } from '@/types/api/notification'
  import { useRowAction } from '@/hooks/core/useRowAction'
  import { useNotificationStore } from '@/store/modules/notification'
  import { formatDateTime } from '@/utils/date'
  import { notificationAction } from '@/utils/notification'

  defineOptions({ name: 'NotificationPanel' })
  const props = defineProps<{ value: boolean }>()
  const emit = defineEmits<{ 'update:value': [value: boolean] }>()
  const inbox = useNotificationStore()
  const scroll = useTemplateRef('scroll')
  const expanded = shallowRef<number>()
  const updated = shallowRef(false)
  const { run, pending, isPending } = useRowAction<number>()
  const busy = computed(() => inbox.loading || inbox.saving || pending.value)
  const rows = computed(() =>
    inbox.items.map((item) => ({ item, action: notificationAction(item) }))
  )

  function select(unread: boolean) {
    expanded.value = undefined
    updated.value = false
    if (scroll.value) scroll.value.scrollTop = 0
    void inbox.show(unread)
  }

  function openItem(item: NotificationItem) {
    expanded.value = expanded.value === item.id ? undefined : item.id
    if (!item.read_at) void inbox.read(item)
  }

  function perform(item: NotificationItem, request: () => Promise<void>) {
    return run(item.id, {
      request,
      onSuccess: () => inbox.read(item)
    })
  }

  watch(
    () => props.value,
    (open) => {
      if (!open) return
      select(false)
      void inbox.refreshSummary()
    }
  )

  watch(
    () => inbox.latestId,
    (id, previous) => {
      if (!props.value || inbox.loading || id <= previous) return
      if (busy.value || expanded.value || scroll.value?.scrollTop) updated.value = true
      else select(inbox.unreadOnly)
    }
  )
</script>

<style scoped>
  @reference '@styles/core/tailwind.css';

  .admin-notification-panel {
    @apply absolute top-14.5 right-5 h-125 w-90 origin-top overflow-hidden
      max-[640px]:top-[65px] max-[640px]:right-0 max-[640px]:h-[80vh] max-[640px]:w-full;

    max-height: calc(100dvh - 80px);
  }

  .notice-enter-active,
  .notice-leave-active {
    transition:
      opacity 0.2s,
      transform 0.2s;
  }

  .notice-enter-from,
  .notice-leave-to {
    opacity: 0;
    transform: scaleY(0.9);
  }

  .bar-active {
    color: var(--theme-color);
    border-bottom: 2px solid var(--theme-color);
  }

  .scrollbar-thin::-webkit-scrollbar {
    width: 5px;
  }
</style>
