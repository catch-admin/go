<script setup lang="ts">
  import { ElOption, ElSelect } from 'element-plus'
  import type { DictOption } from '../api'
  import { fieldOptions } from './dictOptions'

  defineProps<{ options: readonly DictOption[]; multiple?: boolean }>()
  const model = defineModel<string | string[] | null>()
</script>

<template>
  <ElSelect v-model="model" :multiple="multiple">
    <!-- 多选允许移除历史值，移除后该选项消失。 -->
    <ElOption
      v-for="item in fieldOptions(options, model)"
      :key="item.value"
      :value="item.value"
      :label="item.label"
      :disabled="item.disabled && !multiple"
    />
  </ElSelect>
</template>
