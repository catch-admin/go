<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed } from 'vue'
  import { ElInputNumber } from 'element-plus'

  const kb = defineModel<number | null>({ required: true })
  const conversion = computed(() => {
    if (!kb.value) return ''
    const mb = kb.value / 1024
    const rounded = Number(mb.toFixed(3))
    return rounded === mb ? `${rounded} MB` : $t('system.upload.approx', { size: rounded })
  })
</script>

<template>
  <ElInputNumber
    v-model="kb"
    :min="1"
    :max="15 * 1024"
    :precision="0"
    controls-position="right"
    align="left"
    inputmode="numeric"
    class="size-limit"
  >
    <template #suffix>
      <output v-if="conversion" class="conversion">{{ conversion }}</output>
    </template>
  </ElInputNumber>
</template>

<style scoped>
  .size-limit {
    width: 100%;
    font-variant-numeric: tabular-nums;
  }
  .conversion {
    padding: 0 7px;
    border-radius: 4px;
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
    font-size: 12px;
    font-weight: 500;
    line-height: 22px;
    white-space: nowrap;
  }
</style>
