<script setup lang="ts">
  import { computed } from 'vue'
  import { ElRadio, ElRadioGroup } from 'element-plus'
  import type { DictOption } from '../api'
  import { fieldOptions } from './dictOptions'

  const props = defineProps<{ options: readonly DictOption[] }>()
  const model = defineModel<string | null>()
  const choices = computed(() => fieldOptions(props.options, model.value))
</script>

<template>
  <ElRadioGroup :model-value="model ?? undefined" @update:model-value="model = String($event)">
    <span v-if="!choices.length" role="status">{{ $t('system.ui.no_options') }}</span>
    <ElRadio
      v-for="item in choices"
      :key="item.value"
      :value="item.value"
      :disabled="item.disabled"
    >
      {{ item.label }}
    </ElRadio>
  </ElRadioGroup>
</template>
