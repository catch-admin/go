<script setup lang="ts">
  import { ElTag } from 'element-plus'
  import { levels, type Level } from '../pages/security-audit/types'

  defineProps<{ level: Level; score?: number }>()
</script>

<template>
  <ElTag :type="levels[level]?.type ?? 'info'">
    {{ levels[level]?.label
    }}<template v-if="score != null"> {{ $t('monitor.audit.scoreSuffix', { score }) }}</template>
  </ElTag>
</template>
