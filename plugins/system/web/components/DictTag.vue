<script setup lang="ts">
  import { computed } from 'vue'
  import { ElTag } from 'element-plus'
  import type { DictOption } from '../api'
  import { dictOption, dictTagType } from './dictOptions'

  const props = defineProps<{ options: readonly DictOption[]; value?: string | null }>()
  const item = computed(() => dictOption(props.options, props.value))
</script>

<template>
  <ElTag v-if="item?.tag_type" :type="dictTagType(item.tag_type)">{{ item.label }}</ElTag>
  <span v-else>{{ item?.label ?? '—' }}</span>
</template>
