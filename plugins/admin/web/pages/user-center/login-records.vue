<script setup lang="ts">
  import { onActivated } from 'vue'
  import { ElButton, ElCard, ElEmpty, ElPagination, ElSkeleton, ElTag } from 'element-plus'
  import { formatDateTime } from '@/utils/date'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import { useTable } from '@/hooks/core/useTable'
  import { getMyLoginLogs } from '../../api'

  const { data, loading, error, pagination, handleCurrentChange, refreshData } = useTable({
    core: {
      apiFn: getMyLoginLogs,
      apiParams: { size: 5 }
    }
  })

  onActivated(() => {
    if (!loading.value) refreshData()
  })

  function deviceIcon(platform: string | null) {
    if (platform === 'iOS' || platform === 'Android') return 'ri:smartphone-line'
    if (platform === 'Windows') return 'ri:windows-fill'
    if (platform === 'macOS') return 'ri:apple-fill'
    return 'ri:computer-line'
  }
</script>

<template>
  <ElCard shadow="never">
    <template #header>
      <h3 class="font-semibold">{{ $t('admin.profile.logins') }}</h3>
      <p class="mt-1 text-sm text-g-600">
        <span v-if="!error && !loading" class="me-1">{{
          $t('admin.profile.login_count', { count: pagination.total })
        }}</span
        >{{ $t('admin.profile.login_hint') }}
      </p>
    </template>

    <ElSkeleton v-if="loading && !data.length" :rows="3" animated />
    <div v-else-if="error" class="flex-cc gap-2 py-5 text-sm text-g-600">
      {{ $t('admin.profile.logins_error') }}
      <ElButton type="primary" link @click="refreshData">{{ $t('admin.common.retry') }}</ElButton>
    </div>
    <ElEmpty
      v-else-if="!data.length"
      :description="$t('admin.profile.logins_empty')"
      :image-size="80"
    />
    <template v-else>
      <ul class="flex flex-col gap-3">
        <li
          v-for="log in data"
          :key="log.id"
          class="flex items-center gap-4 rounded-lg border border-g-300 px-4 py-5 max-sm:gap-2 max-sm:p-3"
        >
          <div class="flex-cc size-11 shrink-0 rounded-lg bg-theme/10 max-sm:size-8">
            <SvgIcon :icon="deviceIcon(log.platform)" class="text-xl text-theme max-sm:text-lg" />
          </div>
          <div class="min-w-0 flex-1 text-sm">
            <div class="flex items-start justify-between gap-2">
              <span class="font-semibold">{{
                log.platform
                  ? $t('admin.profile.device', { platform: log.platform })
                  : $t('admin.profile.unknown_device')
              }}</span>
              <ElTag :type="log.status === 1 ? 'success' : 'danger'" size="small">
                {{ log.status === 1 ? $t('admin.common.success') : $t('admin.common.failed') }}
              </ElTag>
            </div>
            <div class="mt-2 flex flex-wrap gap-x-4 gap-y-1 break-all text-[13px] text-g-600">
              <span v-if="log.browser">{{ log.browser }}</span>
              <span>IP {{ log.ip }}</span>
              <span v-if="log.location"><SvgIcon icon="ri:map-pin-line" /> {{ log.location }}</span>
              <time :datetime="log.login_at">
                {{ $t('admin.profile.login_time') }}
                {{ formatDateTime(log.login_at) }}
              </time>
            </div>
            <p v-if="log.status === 2 && log.message" class="mt-1.5 break-all text-xs text-danger">
              {{ log.message }}
            </p>
          </div>
        </li>
      </ul>
      <ElPagination
        class="mt-5 justify-end max-sm:justify-center"
        layout="prev, pager, next"
        size="small"
        :pager-count="5"
        :total="pagination.total"
        :page-size="pagination.size"
        :current-page="pagination.current"
        :disabled="loading"
        hide-on-single-page
        @current-change="handleCurrentChange"
      />
    </template>
  </ElCard>
</template>
