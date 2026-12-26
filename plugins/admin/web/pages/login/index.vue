<script setup lang="ts">
  import { computed, onMounted } from 'vue'
  import { useI18n } from 'vue-i18n'
  import { useRoute, useRouter } from 'vue-router'
  import AppConfig from '@/config'
  import { useUserStore } from '@/store/modules/user'
  import { useStorage } from '@vueuse/core'
  import { StorageConfig } from '@/utils/storage'
  import { useDefaultLogo } from '@/hooks/core/useDefaultLogo'
  import CenterLayout from './center.vue'
  import RightLayout from './right.vue'
  import LoginForm from './form.vue'
  import LoginToolbar, { type LoginPosition } from './toolbar.vue'

  defineOptions({ name: 'Login' })

  const { t } = useI18n({ useScope: 'global' })
  const route = useRoute()
  const router = useRouter()
  const user = useUserStore()
  const branding = AppConfig.systemInfo
  const defaultLogo = useDefaultLogo()
  const layout = useStorage<LoginPosition>(
    StorageConfig.generateStorageKey('login-layout'),
    'right'
  )
  const centered = computed(() => layout.value === 'center')
  const subtitle = computed(
    () =>
      branding.login_subtitle ||
      (centered.value ? t('login.subTitle') : t('admin.login.subtitle', { name: branding.name }))
  )
  const year = new Date().getFullYear()
  const background = computed(() => {
    const url = branding.login_background
    return url && /^(\/[^/\\\s]|https:\/\/[^/\\\s])[^\\\s]*$/.test(url) ? url : ''
  })

  function leaveLogin() {
    const redirect = route.query.redirect
    const returnTo =
      typeof redirect === 'string' &&
      redirect.startsWith('/') &&
      !redirect.startsWith('//') &&
      router.resolve(redirect).name !== 'Login'
    return router.replace(returnTo ? redirect : '/')
  }

  onMounted(() => {
    if (user.isLogin) return leaveLogin()
  })
</script>

<template>
  <div v-if="!user.isLogin" class="login-layout" :class="{ centered }">
    <img v-if="background" class="custom" :src="background" alt="" referrerpolicy="no-referrer" />
    <RightLayout
      v-else-if="layout === 'right'"
      :show-intro="branding.name === 'CatchAdmin' && !branding.logo"
    />
    <header>
      <div v-if="!centered" class="brand">
        <img
          :class="{ 'default-logo': !branding.logo }"
          :src="branding.logo || defaultLogo"
          alt=""
          referrerpolicy="no-referrer"
        />
        <strong>{{ branding.name }}</strong>
      </div>
      <LoginToolbar :layout="layout" @select="layout = $event" />
    </header>
    <CenterLayout :active="centered">
      <h1>{{ $t('login.title') }}</h1>
      <p class="subtitle">{{ subtitle }}</p>
      <p v-if="branding.announcement" class="announcement">
        {{ branding.announcement }}
      </p>
      <LoginForm :centered="centered" @success="leaveLogin" />
    </CenterLayout>
    <footer v-if="!centered || branding.copyright">
      {{ branding.copyright || `© ${year} ${branding.name}` }}
    </footer>
  </div>
</template>

<style scoped>
  .login-layout {
    --gutter: clamp(24px, 3.5vw, 70px);
    --cover: min(53.5%, 100% - 510px);

    position: relative;
    isolation: isolate;
    display: grid;
    grid-template-columns: var(--cover) minmax(0, 1fr);
    grid-template-rows: auto 1fr auto;
    min-height: 100svh;
    background: var(--default-box-color);
    color: var(--admin-gray-900);
  }

  .centered {
    --cover: 0px;

    grid-template-rows: 1fr auto 1fr;
    background: var(--default-bg-color);
  }

  .centered header {
    align-self: start;
    justify-content: flex-end;
  }

  .centered footer {
    align-self: end;
  }

  .centered h1 {
    font-size: 26px;
    font-weight: 700;
    text-align: center;
  }

  .centered .subtitle {
    margin: 8px 0 26px;
    font-size: 14px;
    text-align: center;
  }

  .custom {
    position: absolute;
    inset: 0;
    z-index: -1;
    width: var(--cover);
    height: 100%;
    object-fit: cover;
    mask-image: linear-gradient(transparent, black 28% 78%, transparent);
  }

  .centered .custom {
    width: 100%;
  }

  header {
    grid-column: 1 / -1;
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    padding: 20px var(--gutter);
  }

  .brand {
    display: flex;
    align-items: center;
    max-width: 50%;
    min-width: 0;
    font-size: clamp(22px, 1.75vw, 28px);
    line-height: 1.2;
    letter-spacing: -0.035em;
    overflow-wrap: anywhere;
  }

  .brand img {
    width: 2.1em;
    height: 2.1em;
    margin-left: -0.42em;
    flex: none;
    object-fit: contain;
  }

  .brand img.default-logo {
    width: 1.4em;
    height: 1.4em;
    margin: 0 0.38em 0 0;
  }

  h1 {
    font-size: clamp(28px, 2.2vw, 34px);
    font-weight: 650;
    line-height: 1.3;
    letter-spacing: -0.025em;
  }

  .subtitle {
    margin: 8px 0 32px;
    color: var(--admin-gray-600);
    font-size: 15px;
    line-height: 1.6;
    overflow-wrap: anywhere;
  }

  .announcement {
    margin: -14px 0 22px;
    max-height: 8rem;
    overflow: auto;
    padding: 12px 16px;
    color: var(--admin-gray-700);
    background: var(--admin-accent-soft);
    border-radius: var(--el-border-radius-base);
    font-size: 14px;
    line-height: 1.7;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  footer {
    grid-column: 2;
    padding: 28px var(--gutter);
    font-size: 13px;
    color: var(--admin-gray-600);
    text-align: center;
    overflow-wrap: anywhere;
  }

  @media (width < 900px) {
    .login-layout {
      --cover: 0px;
      --gutter: clamp(16px, 5vw, 32px);
    }
    .custom {
      width: 100%;
      height: 26%;
    }
    .centered .custom {
      height: 100%;
    }
    .brand {
      max-width: none;
      font-size: clamp(18px, 5vw, 24px);
    }
  }

  @media (height < 860px) {
    header,
    footer {
      padding-block: 10px;
    }
  }

  @media (height < 710px) {
    h1 {
      font-size: 27px;
    }

    .subtitle {
      margin: 5px 0 20px;
      font-size: 14px;
    }
  }
</style>
