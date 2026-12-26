<script setup lang="ts">
  import { defineAsyncComponent, onErrorCaptured, shallowRef, watch } from 'vue'
  import { $t } from '@/locales'
  import type { DashboardAlertSummary, DashboardWidget } from '@/types/dashboard'

  const props = defineProps<{ widget: DashboardWidget; refreshAt: number; active?: boolean }>()
  const emit = defineEmits<{ summary: [value: DashboardAlertSummary] }>()
  const Widget = defineAsyncComponent({ loader: props.widget.component, timeout: 15000 })
  const failed = shallowRef(false)

  onErrorCaptured(() => {
    failed.value = true
    // 提醒组件加载失败也要结束首屏等待，让待办和消息继续决定默认标签。
    if (props.widget.slot === 'alerts') emit('summary', { loading: false })
  })
  watch(
    () => props.refreshAt,
    () => {
      failed.value = false
    }
  )
</script>

<template>
  <template v-if="failed">
    <section
      v-if="widget.slot === 'card' || active"
      class="admin-card flex-cc py-10 text-sm text-g-600"
    >
      {{ $t('admin.common.loading_error') }}
    </section>
  </template>
  <Widget v-else-if="widget.slot === 'card'" :refresh-at="refreshAt" />
  <Widget v-else :active="active" :refresh-at="refreshAt" @summary="emit('summary', $event)" />
</template>
