<!-- 用户菜单 -->
<template>
  <ElPopover
    placement="bottom-end"
    :width="246"
    :hide-after="120"
    :offset="10"
    :trigger="canHover ? 'hover' : 'click'"
    :show-arrow="false"
    popper-class="user-menu-popover"
  >
    <template #reference>
      <button type="button" class="avatar-trigger mr-5 cursor-pointer rounded-full max-sm:mr-4">
        <img
          class="size-8.5 rounded-full object-cover max-sm:size-6.5"
          :src="avatar"
          :alt="$t('common.userAvatar')"
        />
      </button>
    </template>
    <template #default="{ hide }">
      <div class="rounded-t-[15px] rounded-b-xl bg-box p-1.5 shadow-sm">
        <RouterLink to="/system/user-center" class="menu-item group h-13 px-2.5" @click="hide">
          <span class="relative shrink-0">
            <img class="size-8 rounded-[10px] object-cover" :src="avatar" alt="" />
            <span
              v-if="isLogin"
              class="absolute -right-px -bottom-px size-[9px] rounded-full bg-emerald-500 ring-2 ring-box group-hover:ring-hover-color dark:bg-emerald-400"
            >
              <span class="sr-only">{{ $t('topBar.user.signedIn') }}</span>
            </span>
          </span>
          <span class="truncate text-[15px] font-semibold" :title="userInfo.username">{{
            userInfo.username
          }}</span>
          <span
            class="ml-auto flex shrink-0 items-center gap-1 text-xs text-g-600 group-hover:text-theme"
          >
            {{ $t('topBar.user.userCenter') }}
            <SvgIcon icon="lucide:chevron-right" class="text-sm" />
          </span>
        </RouterLink>
        <div class="mx-2.5 my-1.5 border-t border-g-300"></div>
        <button type="button" class="menu-item action" @click="lockScreen(hide)">
          <SvgIcon icon="lucide:lock-keyhole" />
          {{ $t('topBar.user.lockScreen') }}
        </button>
        <button type="button" class="menu-item action" @click="confirmLogout(hide)">
          <SvgIcon icon="lucide:log-out" />
          {{ $t('topBar.user.logout') }}
        </button>
      </div>
      <div class="flex h-11 items-center px-1 text-xs text-g-600">
        <a class="project-link" :href="WEB_LINKS.DOCS" target="_blank" rel="noopener noreferrer">
          <SvgIcon icon="lucide:book-open" class="text-[15px]" />
          {{ $t('topBar.user.docs') }}
        </a>
        <div class="h-3.5 border-l border-g-400"></div>
        <a
          class="project-link"
          :href="WEB_LINKS.REPOSITORY"
          target="_blank"
          rel="noopener noreferrer"
        >
          <SvgIcon icon="ri:github-fill" class="text-[17px]" />
          {{ $t('topBar.user.github') }}
        </a>
      </div>
    </template>
  </ElPopover>
</template>

<script setup lang="ts">
  import { useI18n } from 'vue-i18n'
  import { ElMessageBox } from 'element-plus'
  import AppConfig from '@/config'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import { logoutAdmin } from '@/api/auth'
  import { useUserStore } from '@/store/modules/user'
  import { WEB_LINKS } from '@/utils/constants'
  import { mittBus } from '@/utils/sys'

  defineOptions({ name: 'UserMenu' })

  const { t } = useI18n()
  const canHover = useMediaQuery('(hover: hover)')
  const { getUserInfo: userInfo, isLogin } = storeToRefs(useUserStore())
  const avatar = computed(
    () => userInfo.value.avatar || AppConfig.systemInfo.default_avatar || defaultAvatar
  )

  const lockScreen = (hide: () => void) => {
    hide()
    mittBus.emit('openLockScreen')
  }

  const confirmLogout = (hide: () => void) => {
    hide()
    ElMessageBox.confirm(t('common.logOutTips'), t('common.tips'), {
      confirmButtonText: t('common.confirm'),
      cancelButtonText: t('common.cancel'),
      customClass: 'login-out-dialog'
    }).then(logoutAdmin, () => {})
  }
</script>

<style scoped>
  @reference '@styles/core/tailwind.css';

  :global(.el-popover.user-menu-popover) {
    --el-popover-bg-color: var(--admin-gray-100);
    --el-popover-padding: 0;
    --el-box-shadow-light: 0 3px 6px -2px rgb(18 23 42 / 12%), 0 13px 32px -6px rgb(18 23 42 / 12%);

    border-radius: 15px !important;
  }

  .avatar-trigger[aria-describedby] {
    outline: 2px solid color-mix(in srgb, var(--admin-accent) 38%, transparent);
    outline-offset: 2px;
  }

  .menu-item {
    @apply flex w-full cursor-pointer items-center gap-2.5 rounded-lg text-sm text-g-900 transition-colors hover:bg-hover-color focus-visible:bg-hover-color;
  }

  .action {
    @apply h-9.5 px-3;

    .admin-svg-icon {
      @apply text-[17px] text-g-600;
    }

    &:is(:hover, :focus-visible) .admin-svg-icon {
      @apply text-theme;
    }
  }

  .project-link {
    @apply flex h-full flex-1 items-center justify-center gap-1.5 transition-colors hover:text-theme;
  }
</style>
