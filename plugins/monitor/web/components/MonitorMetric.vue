<script setup lang="ts">
  defineProps<{
    as?: 'button' | 'div'
    label: string
    value?: string | number | null
  }>()
</script>

<template>
  <component
    :is="as ?? 'div'"
    :type="as === 'button' ? 'button' : undefined"
    class="admin-card monitor-metric"
  >
    <span>{{ label }}</span>
    <strong>{{ value ?? '—' }}</strong>
    <small v-if="$slots.default"><slot /></small>
    <slot name="extra" />
  </component>
</template>
