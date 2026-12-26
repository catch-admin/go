<script setup lang="ts">
  import { IframeRouteManager } from '@/router/core'
  import { isHttpLink } from '@/utils/navigation/route'

  defineOptions({ name: 'IframeView' })

  const menu = IframeRouteManager.getInstance().findByPath(useRoute().path)
  const link = menu?.meta.link
  const iframeUrl = isHttpLink(link) ? link : undefined
  const isLoading = shallowRef(!!iframeUrl)
</script>

<template>
  <div class="box-border w-full h-full" v-loading="isLoading">
    <iframe
      v-if="iframeUrl"
      :src="iframeUrl"
      :title="menu?.meta.title"
      frameborder="0"
      class="w-full h-full min-h-[calc(100vh-120px)] border-none"
      @load="isLoading = false"
    ></iframe>
  </div>
</template>
