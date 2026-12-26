<script setup lang="ts">
  defineProps<{ provider: string }>()
  const paths: Record<string, string> = {
    oss: 'M9 5H5Q2.5 5 2.5 8v8q0 3 2.5 3h4m6 0h4q2.5 0 2.5-3V8q0-3-2.5-3h-4M8 12h8',
    cos: 'M9 18H6a4.5 4.5 0 0 1-.6-9 6.5 6.5 0 0 1 12.5-.5A4.8 4.8 0 0 1 18 18h-4M6 14l5-5 2 2m5 1-5.7 5.7',
    kodo: 'M11 3 3 7v10l9 5 9-5V7l-8-4M3 7l9 5 9-5M12 12v10M7.5 4.5l9 5V14',
    local: 'M5.5 4h13l3 9v5a2 2 0 0 1-2 2h-15a2 2 0 0 1-2-2v-5zM3 13h18M6.5 16.5h1M11 16.5h.1'
  }
</script>
<template>
  <svg
    :class="provider"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.7"
    stroke-linejoin="round"
    stroke-linecap="round"
    aria-hidden="true"
  >
    <path :d="paths[provider] ?? paths.local" />
  </svg>
</template>
<style scoped>
  svg {
    width: 1em;
    height: 1em;
    flex-shrink: 0;
  }
  .oss {
    color: #ed7924;
  }
  .cos {
    color: #3983e8;
  }
  .local {
    color: var(--el-text-color-secondary);
  }
  .kodo {
    color: #19a399;
  }
</style>
