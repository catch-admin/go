<script setup lang="ts">
  import { ElProgress, ElTableColumn } from 'element-plus'
  import AdminTable from '@/components/core/tables/admin-table/index.vue'
  import { formatBytes, formatUsage, identifier } from './format'
  import { serverTableProps, type ServerSnapshot } from './types'

  defineProps<{ mounts: ServerSnapshot['disk']['mounts']; identifiersVisible: boolean }>()
</script>

<template>
  <section class="admin-card monitor-panel" aria-labelledby="server-mounts">
    <header class="server-section-heading">
      <h3 id="server-mounts">{{ $t('monitor.server.mounts') }}</h3>
      <span class="monitor-muted">{{ $t('monitor.server.rootHint') }}</span>
    </header>

    <AdminTable
      v-if="mounts?.length"
      :data="mounts"
      v-bind="serverTableProps"
      :aria-label="$t('monitor.server.mountDetails')"
    >
      <ElTableColumn :label="$t('monitor.server.mount')" min-width="135">
        <template #default="{ row }">{{
          row.is_root ? '/' : identifier(row.mount_point, identifiersVisible)
        }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.server.device')" min-width="155">
        <template #default="{ row }">
          {{ identifier(row.device, identifiersVisible) }}
          <small class="block monitor-muted">{{ row.filesystem }}</small>
        </template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.server.used')" min-width="115">
        <template #default="{ row }">{{ formatBytes(row.used_bytes) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.server.total')" min-width="115">
        <template #default="{ row }">{{ formatBytes(row.total_bytes) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.server.available')" min-width="115">
        <template #default="{ row }">{{ formatBytes(row.available_bytes) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.server.usage')" min-width="158">
        <template #default="{ row }">
          <div class="flex items-center gap-2">
            <ElProgress
              v-if="row.usage_percent !== null"
              class="min-w-16 flex-1"
              :percentage="Math.min(100, Math.max(0, row.usage_percent))"
              :show-text="false"
              :aria-label="$t('monitor.metric.disk')"
            />
            <span>{{ formatUsage(row.usage_percent) }}</span>
          </div>
        </template>
      </ElTableColumn>
    </AdminTable>
    <p v-else class="monitor-muted">{{
      mounts === null ? $t('monitor.server.noMountData') : $t('monitor.server.noMounts')
    }}</p>
  </section>
</template>
