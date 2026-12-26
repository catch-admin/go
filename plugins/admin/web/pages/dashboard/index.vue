<script setup lang="ts">
  import i18n, { $t } from '@/locales'
  import { computed, shallowRef, watch } from 'vue'
  import { ElButton, ElAvatar } from 'element-plus'
  import AppConfig from '@/config'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import { useRouter } from 'vue-router'
  import { useUserStore } from '@/store/modules/user'
  import { useAction } from '@/hooks/core/useAction'
  import { formatTime, timeZone } from '@/utils/time'
  import WorkItems from './modules/work-items.vue'
  import DashboardWidget from './modules/dashboard-widget.vue'
  import { visibleWidgets } from './modules/widgets'
  import RecentActivity from './modules/recent-activity.vue'
  import QuickLinks from './modules/quick-links.vue'

  defineOptions({ name: 'Console' })

  const router = useRouter()
  const user = useUserStore()
  const { hasAction } = useAction()
  const widgets = computed(() => visibleWidgets(hasAction))
  const session = shallowRef(0)
  const refreshAt = shallowRef(Date.now())
  const date = computed(() =>
    new Date(refreshAt.value).toLocaleDateString(i18n.global.locale.value, {
      timeZone: timeZone.value,
      month: 'long',
      day: 'numeric',
      weekday: 'long'
    })
  )
  const greeting = computed(() => {
    const hour = Number(formatTime(refreshAt.value, 'minute').slice(0, 2))
    if (hour < 6 || hour >= 18) return $t('admin.dashboard.evening')
    return hour < 12 ? $t('admin.dashboard.morning') : $t('admin.dashboard.afternoon')
  })

  // 身份和授权变更时一并卸载旧列表、在途请求和弹窗。
  watch(
    [() => user.accessToken, () => user.info.id, () => user.info.actions],
    () => {
      session.value++
      refreshAt.value = Date.now()
    },
    { deep: true }
  )
</script>

<template>
  <div v-if="user.accessToken && user.info.id && !user.isLock" :key="session" class="console">
    <header class="flex-cb gap-3">
      <div class="flex-c min-w-0 gap-3.5">
        <button
          v-if="router.hasRoute('UserCenter')"
          type="button"
          :aria-label="$t('admin.profile.title')"
          class="profile"
          @click="router.push({ name: 'UserCenter' })"
        >
          <ElAvatar
            :size="44"
            :src="user.info.avatar || AppConfig.systemInfo.default_avatar || defaultAvatar"
            >{{ user.info.username?.slice(0, 1) }}</ElAvatar
          >
        </button>
        <div class="min-w-0">
          <h1 class="truncate text-[22px] font-semibold text-g-900">{{
            $t('admin.dashboard.greet', { greeting, name: user.info.username })
          }}</h1>
          <p class="mt-0.5 text-[13px] text-g-600">{{ date }}</p>
        </div>
      </div>
      <div class="flex-c shrink-0 gap-4">
        <span class="text-[13px] text-g-600 max-sm:hidden">{{
          $t('admin.dashboard.updated', { time: formatTime(refreshAt, 'second') })
        }}</span>
        <ElButton class="refresh" @click="refreshAt = Date.now()"
          ><SvgIcon :key="refreshAt" class="mr-1.5 text-base" icon="ri:refresh-line" />{{
            $t('admin.dashboard.refresh')
          }}</ElButton
        >
      </div>
    </header>
    <div class="desk" :class="{ compact: !widgets.cards.length }">
      <div class="column">
        <WorkItems class="work" :refresh-at="refreshAt" :alert-widget="widgets.alerts" />
        <RecentActivity class="activity" :refresh-at="refreshAt" />
      </div>
      <div class="column">
        <QuickLinks class="quick" :user-id="user.info.id" />
        <DashboardWidget
          v-for="widget in widgets.cards"
          :key="widget.key"
          :widget="widget"
          :refresh-at="refreshAt"
          class="widget"
        />
      </div>
    </div>
  </div>
</template>
<style scoped>
  .console {
    --gutter: clamp(16px, 4cqi, 24px);
    --panel-gap: 18px;

    font-variant-numeric: tabular-nums;
    container-type: inline-size;
  }

  header {
    margin: 2px 2px 16px;
  }

  .profile {
    display: flex;
    border-radius: 50%;
    box-shadow:
      0 0 0 3px var(--default-box-color),
      0 0 0 4px var(--admin-line-soft);
    transition: box-shadow 0.2s;
  }

  .profile:hover {
    box-shadow:
      0 0 0 3px var(--default-box-color),
      0 0 0 4px var(--admin-accent);
  }

  .refresh {
    padding-inline: 14px;
  }

  .desk {
    display: grid;
    grid-template-columns: minmax(0, 1.66fr) minmax(344px, 1fr);
    gap: var(--panel-gap);
  }

  .column {
    display: flex;
    flex-direction: column;
    gap: var(--panel-gap);
    min-width: 0;
  }

  .column > section {
    min-width: 0;
    container-type: inline-size;
    background-color: var(--default-box-color);
    border-radius: calc(var(--admin-panel-radius) + 4px);
  }

  @container (min-width: 881px) {
    .compact {
      grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
      align-items: start;
    }

    .compact .column {
      display: contents;
    }

    .compact .quick {
      grid-row: 1;
      grid-column: 1/-1;
    }
  }

  :deep(.section-head) {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    min-height: 64px;
    padding-inline: var(--gutter);
  }

  :deep(.section-head h2) {
    font-size: 17px;
    font-weight: 600;
    color: var(--admin-gray-900);
  }

  :deep(.more) {
    display: inline-flex;
    gap: 4px;
    align-items: center;
    justify-content: center;
    min-height: 34px;
    font-size: 13px;
    color: var(--admin-gray-600);
    white-space: nowrap;
    transition: color 0.16s;
  }

  :deep(.more:hover) {
    color: var(--admin-accent);
  }

  :deep(button:focus-visible) {
    outline: 2px solid var(--admin-accent);
    outline-offset: -2px;
  }

  @container (max-width: 880px) {
    .desk {
      display: flex;
      flex-direction: column;
      gap: 14px;
    }

    .column {
      display: contents;
    }

    .work {
      order: 1;
    }

    .quick {
      order: 2;
    }

    .activity {
      order: 3;
    }

    .widget {
      order: 4;
    }
  }

  @container (max-width: 480px) {
    header {
      margin: 0 0 16px;
    }

    h1 {
      font-size: 19px;
    }

    .profile :deep(.el-avatar) {
      --el-avatar-size: 38px !important;
    }

    :deep(.section-head) {
      min-height: 56px;
    }

    :deep(.section-head h2) {
      font-size: 16px;
    }
  }
</style>
