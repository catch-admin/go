<template>
  <div class="admin-card p-5 flex-b mb-5 max-sm:mb-4">
    <div>
      <h2 class="text-2xl font-medium">{{ $t('admin.dashboard.about') }}</h2>
      <p class="text-g-700 mt-1">{{
        $t('admin.dashboard.ui', { name: AppConfig.systemInfo.name })
      }}</p>
      <p class="text-g-700 mt-1">{{ $t('admin.dashboard.built') }}</p>

      <div class="flex flex-wrap gap-3.5 max-w-150 mt-9">
        <a
          class="w-60 flex-cb h-12.5 px-3.5 border border-g-300 c-p rounded-lg text-sm bg-g-100 duration-300 hover:-translate-y-1 max-sm:w-full"
          v-for="link in linkList"
          :key="link.url"
          :href="link.url"
          target="_blank"
          rel="noopener noreferrer"
        >
          <span class="text-g-700">{{ link.label }}</span>
          <SvgIcon icon="ri:arrow-right-s-line" class="text-lg text-g-600" />
        </a>
      </div>
    </div>
    <img class="w-75 max-md:!hidden" src="@imgs/draw/draw1.png" alt="" />
  </div>
</template>

<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import AppConfig from '@/config'
  import { WEB_LINKS } from '@/utils/constants'

  const linkList = computed(() => [
    { label: $t('admin.dashboard.site'), url: WEB_LINKS.WEBSITE },
    { label: $t('admin.dashboard.php_docs'), url: WEB_LINKS.PHP_DOCS },
    { label: $t('admin.dashboard.php_source'), url: WEB_LINKS.PHP_REPOSITORY }
  ])
</script>
