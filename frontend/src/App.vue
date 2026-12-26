<template>
  <ElConfigProvider
    size="default"
    :locale="locales[language]"
    :z-index="3000"
    :card="{
      shadow: 'never'
    }"
  >
    <RouterView></RouterView>
  </ElConfigProvider>
</template>

<script setup lang="ts">
  import AppConfig from './config'
  import { useUserStore } from './store/modules/user'
  import zh from 'element-plus/es/locale/lang/zh-cn'
  import en from 'element-plus/es/locale/lang/en'
  import { toggleTransition } from './utils/ui/animation'
  import { initializeTheme } from './hooks/core/useTheme'

  const userStore = useUserStore()
  const { language } = storeToRefs(userStore)

  const locales = {
    zh: zh,
    en: en
  }

  watch(
    language,
    (value) => {
      document.documentElement.lang = value === 'zh' ? 'zh-CN' : value
    },
    { immediate: true }
  )

  onBeforeMount(() => {
    toggleTransition(true)
    initializeTheme()
  })

  onMounted(() => {
    const icon = document.querySelector<HTMLLinkElement>('link[rel~="icon"]')
    if (icon) {
      const original = icon.href
      watch(
        () => AppConfig.systemInfo.favicon,
        (value) => {
          icon.href = value || original
        },
        { immediate: true }
      )
    }
    toggleTransition(false)
  })
</script>
