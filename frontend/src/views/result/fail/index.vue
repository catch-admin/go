<template>
  <ResultPage
    type="fail"
    :title="$t('result.failed')"
    :message="$t('result.correct')"
    iconCode="ri:close-fill"
  >
    <template #content>
      <p>{{ $t('result.errors') }}</p>
      <p>
        <SvgIcon icon="ri:close-circle-line" class="text-red-500 mr-1" />
        <span>{{ $t('result.frozen') }}</span>
      </p>
      <p>
        <SvgIcon icon="ri:close-circle-line" class="text-red-500 mr-1" />
        <span>{{ $t('result.ineligible') }}</span>
      </p>
    </template>
    <template #buttons>
      <ElButton type="primary" v-ripple>{{ $t('result.edit') }}</ElButton>
      <ElButton v-ripple>{{ $t('common.view') }}</ElButton>
    </template>
  </ResultPage>
</template>

<script setup lang="ts">
  defineOptions({ name: 'ResultFail' })
</script>
