<script setup lang="ts">
  import { formatMenuTitle } from '@/locales'
  import {
    ElAlert,
    ElDescriptions,
    ElDescriptionsItem,
    ElDrawer,
    ElTag,
    ElTree
  } from 'element-plus'
  import type { PluginInfo } from '../../api'

  defineProps<{ plugin: PluginInfo; dependents: string[]; restriction: string }>()
  const emit = defineEmits<{ close: [] }>()
</script>

<template>
  <ElDrawer
    :model-value="true"
    :title="formatMenuTitle(plugin.title || plugin.id)"
    size="min(540px, 96vw)"
    @closed="emit('close')"
  >
    <ElDescriptions :column="1" border>
      <ElDescriptionsItem :label="$t('system.plugin.id')">{{ plugin.id }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.description')">{{
        formatMenuTitle(plugin.description || '—')
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.version')">{{
        plugin.version
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.core')">{{
        plugin.core || $t('system.plugin.any')
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.status')">
        <ElTag :type="plugin.enabled ? 'success' : 'info'">{{
          plugin.enabled ? $t('system.ui.enabled') : $t('system.ui.disabled')
        }}</ElTag>
      </ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.dependencies')">{{
        plugin.dependencies.join($t('system.ui.separator')) || $t('system.ui.none')
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('system.plugin.dependents')">{{
        dependents.join($t('system.ui.separator')) || $t('system.ui.none')
      }}</ElDescriptionsItem>
    </ElDescriptions>
    <ElAlert
      v-if="restriction"
      class="mt-4"
      type="info"
      :title="restriction"
      :closable="false"
      show-icon
    />
    <h3 class="section-title">{{ $t('system.plugin.menus') }}</h3>
    <ElTree
      :data="plugin.menus"
      :props="{ label: 'title' }"
      default-expand-all
      :empty-text="$t('system.plugin.no_menus')"
    >
      <template #default="{ data }">
        <span class="max-w-1/2 shrink-0 truncate" :title="formatMenuTitle(data.title)">{{
          formatMenuTitle(data.title)
        }}</span>
        <code class="menu-path truncate" :title="data.path || data.meta?.link">{{
          data.path || data.meta?.link
        }}</code>
      </template>
    </ElTree>
    <h3 class="section-title">{{ $t('system.plugin.permissions') }}</h3>
    <ul v-if="plugin.permissions.length" class="permissions">
      <li v-for="key in plugin.permissions" :key="key"
        ><code>{{ key }}</code></li
      >
    </ul>
    <span v-else>{{ $t('system.plugin.no_permissions') }}</span>
  </ElDrawer>
</template>

<style scoped>
  .section-title {
    margin: 24px 0 10px;
    font-weight: 600;
  }

  .menu-path {
    margin-left: 12px;
    color: var(--el-text-color-secondary);
  }

  .permissions li {
    padding: 8px 0;
    overflow-wrap: anywhere;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
</style>
