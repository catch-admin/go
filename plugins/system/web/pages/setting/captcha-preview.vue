<script setup lang="ts">
  import { watch } from 'vue'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { previewCaptcha, type CaptchaSettings } from '../../api'

  const props = defineProps<{ options: CaptchaSettings }>()
  const { data, loading, failed, load } = useAsyncList<{ image: string } | null>(
    (signal) => previewCaptcha(props.options, signal),
    null,
    { clearOnError: true }
  )
  watch(() => props.options, load, { deep: true })
</script>

<template>
  <button
    type="button"
    class="captcha-preview"
    :disabled="loading"
    :aria-busy="loading"
    :aria-label="failed ? $t('system.captcha.reload') : $t('system.captcha.refresh')"
    @click="load"
  >
    <img v-if="data" :src="data.image" :alt="$t('system.captcha.preview')" />
    <span v-else>{{ failed ? $t('system.captcha.retry') : $t('system.ui.loading') }}</span>
  </button>
</template>

<style scoped>
  .captcha-preview {
    width: 116px;
    aspect-ratio: 116 / 50;
    overflow: hidden;
    color: var(--admin-accent);
    cursor: pointer;
    background: var(--admin-accent-soft);
    border-radius: 10px;
  }
  .captcha-preview img {
    display: block;
    width: 100%;
    height: 100%;
  }
</style>
