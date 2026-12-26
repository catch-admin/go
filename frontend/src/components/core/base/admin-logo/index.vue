<!-- 系统logo -->
<template>
  <div class="flex-cc">
    <img
      :style="logoStyle"
      :src="AppConfig.systemInfo.logo || defaultLogo"
      :alt="AppConfig.systemInfo.name"
      class="rounded-md object-contain"
    />
  </div>
</template>

<script setup lang="ts">
  import { useDefaultLogo } from '@/hooks/core/useDefaultLogo'
  import AppConfig from '@/config'

  defineOptions({ name: 'AdminLogo' })

  interface Props {
    /** logo 大小 */
    size?: number | string
  }

  const props = withDefaults(defineProps<Props>(), {
    size: 36
  })

  const defaultLogo = useDefaultLogo()
  const logoStyle = computed(() => ({ width: `${props.size}px` }))
</script>
