<template>
  <ResultPage
    type="success"
    :title="$t('result.success')"
    :message="$t('result.message')"
    iconCode="ri:check-fill"
  >
    <template #content>
      <p>{{ $t('result.pending') }}</p>
    </template>
    <template #buttons>
      <ElButton type="primary" v-ripple>{{ $t('result.edit') }}</ElButton>
      <ElButton v-ripple>{{ $t('common.view') }}</ElButton>
      <ElButton v-ripple>{{ $t('result.print') }}</ElButton>
    </template>
  </ResultPage>
</template>

<script setup lang="ts">
  defineOptions({ name: 'ResultSuccess' })
</script>
