<script setup lang="ts">
  import { ElAlert, ElButton } from 'element-plus'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import { formatTime } from '@/utils/time'

  defineProps<{
    title: string
    subtitle: string
    time?: string
    loading?: boolean
    warning?: string
    error?: string
  }>()
  defineEmits<{ refresh: [] }>()
</script>

<template>
  <div class="monitor-page">
    <header class="monitor-heading">
      <div>
        <h2>{{ title }}</h2>
        <p class="monitor-muted">{{ subtitle }}</p>
      </div>
      <div class="monitor-controls">
        <span v-if="time" class="monitor-muted">{{
          $t('monitor.common.updated', { value: formatTime(time) })
        }}</span>
        <slot name="actions" />
        <ElButton :loading="loading" @click="$emit('refresh')" v-ripple>
          <template #icon><SvgIcon icon="ri:refresh-line" /></template>
          {{ $t('monitor.common.refresh') }}
        </ElButton>
      </div>
    </header>
    <ElAlert
      v-if="error || warning"
      :type="error ? 'error' : 'warning'"
      :title="error || warning"
      :closable="false"
      show-icon
    />
    <slot />
  </div>
</template>

<style>
  .monitor-page {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-width: 0;
    color: var(--el-text-color-primary);
    font-size: 14px;
    line-height: 1.55;
    font-variant-numeric: tabular-nums;
  }
  .monitor-page .monitor-heading,
  .monitor-page .monitor-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
  }
  .monitor-page .monitor-heading {
    justify-content: space-between;
    padding: 4px 0;
  }
  .monitor-page .monitor-controls .el-button + .el-button {
    margin-left: 0;
  }
  .monitor-page .monitor-heading h2 {
    font-weight: 600;
    font-size: 21px;
    margin: 0 0 3px;
  }
  .monitor-page .monitor-muted,
  .monitor-page .monitor-metric small {
    color: var(--el-text-color-secondary);
    font-size: 13px;
  }
  .monitor-page .monitor-metrics,
  .monitor-page .monitor-grid {
    display: grid;
    gap: 16px;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 225px), 1fr));
  }
  .monitor-page .monitor-grid {
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 420px), 1fr));
  }
  .monitor-page .monitor-metric,
  .monitor-page .monitor-panel {
    padding: 20px;
    min-width: 0;
  }
  .monitor-page .monitor-panel h3 {
    margin: 0 0 6px;
    font-size: 16px;
    font-weight: 600;
  }
  .monitor-page .monitor-metric {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
    text-align: left;
    color: inherit;
  }
  .monitor-page .monitor-metric > span {
    color: var(--el-text-color-regular);
    font-size: 14px;
  }
  .monitor-page .monitor-metric > strong {
    font-size: 28px;
    font-weight: 600;
    line-height: 1.45;
  }
  .monitor-page button.admin-card:enabled {
    cursor: pointer;
  }
  .monitor-page button.admin-card:enabled:hover,
  .monitor-page button.admin-card:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
  .monitor-page .admin-table-card:not(.el-full-screen) {
    margin-top: 0;
    flex: none;
  }
  .monitor-page .monitor-search .el-date-editor {
    width: 100%;
  }
  .monitor-page .monitor-metric small {
    overflow-wrap: anywhere;
  }
  @media (max-width: 650px) {
    .monitor-page,
    .monitor-page .monitor-metrics,
    .monitor-page .monitor-grid {
      gap: 12px;
    }
    .monitor-page .monitor-metrics {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .monitor-page .monitor-panel,
    .monitor-page .monitor-metric {
      padding: 14px;
    }
    .monitor-page .monitor-metric > strong {
      font-size: 22px;
    }
    .monitor-page .monitor-controls > span {
      width: 100%;
    }
  }
</style>
