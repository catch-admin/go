<script setup lang="ts">
  import { computed } from 'vue'
  import { $t } from '@/locales'
  import { useMediaQuery } from '@vueuse/core'
  import { ElDescriptions, ElDescriptionsItem, ElTableColumn, ElTag } from 'element-plus'
  import AdminTable from '@/components/core/tables/admin-table/index.vue'
  import { addressList, formatBytes, identifier, unavailable } from './format'
  import { serverTableProps, type ServerSnapshot } from './types'

  defineProps<{ network: ServerSnapshot['network']; identifiersVisible: boolean }>()
  const compact = useMediaQuery('(max-width: 660px)')
  const addressLabels = computed(() => ({
    internal: $t('monitor.network.internal'),
    external_candidate: $t('monitor.network.candidate'),
    other: $t('monitor.network.other')
  }))
</script>

<template>
  <section class="admin-card monitor-panel" aria-labelledby="server-network">
    <header class="server-section-heading">
      <h3 id="server-network">{{ $t('monitor.network.interfaces') }}</h3>
      <span class="monitor-muted">{{ $t('monitor.network.cumulative') }}</span>
    </header>
    <ElDescriptions class="server-facts" direction="vertical" :column="compact ? 2 : 4">
      <ElDescriptionsItem :label="$t('monitor.network.rx')">{{
        formatBytes(network.rx_bytes)
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('monitor.network.tx')">{{
        formatBytes(network.tx_bytes)
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('monitor.network.local')">{{
        addressList(network.internal_addresses, identifiersVisible)
      }}</ElDescriptionsItem>
      <ElDescriptionsItem :label="$t('monitor.network.external')">{{
        addressList(network.external_addresses, identifiersVisible)
      }}</ElDescriptionsItem>
    </ElDescriptions>

    <AdminTable
      v-if="network.interfaces?.length"
      :data="network.interfaces"
      v-bind="serverTableProps"
      :aria-label="$t('monitor.network.details')"
    >
      <ElTableColumn :label="$t('monitor.network.interface')" min-width="105">
        <template #default="{ row }">{{ identifier(row.name, identifiersVisible) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.common.status')" width="90">
        <template #default="{ row }">
          <ElTag :type="row.up ? 'success' : 'info'" size="small" effect="plain">
            {{ row.up ? $t('monitor.common.enabled') : $t('monitor.network.down') }}
          </ElTag>
        </template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.network.address')" min-width="195">
        <template #default="{ row }">
          <template v-if="row.addresses?.length">
            <div v-for="(item, index) in row.addresses" :key="index" class="server-address">
              {{ identifier(item.address, identifiersVisible) }}
              <small class="block monitor-muted"
                >{{ item.family.toUpperCase() }} ·
                {{ addressLabels[item.scope as keyof typeof addressLabels] }}</small
              >
            </div>
          </template>
          <template v-else>{{
            row.addresses === null ? unavailable : $t('monitor.common.none')
          }}</template>
        </template>
      </ElTableColumn>
      <ElTableColumn label="MAC" min-width="165">
        <template #default="{ row }">{{ identifier(row.mac, identifiersVisible) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.network.received')" min-width="115">
        <template #default="{ row }">{{ formatBytes(row.rx_bytes) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="$t('monitor.network.sent')" min-width="115">
        <template #default="{ row }">{{ formatBytes(row.tx_bytes) }}</template>
      </ElTableColumn>
    </AdminTable>
    <p v-else class="monitor-muted">{{
      network.interfaces === null ? $t('monitor.network.missing') : $t('monitor.network.none')
    }}</p>
  </section>
</template>

<style scoped>
  .server-address + .server-address {
    margin-top: 0.4rem;
  }
</style>
