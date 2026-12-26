<script setup lang="ts">
  import { computed, ref, shallowRef, watch } from 'vue'
  import { Close, Plus } from '@element-plus/icons-vue'
  import { ElButton, ElInput, ElOption, ElSegmented, ElSelect, ElSwitch } from 'element-plus'
  import { readParams, writeParams, type ParamRow } from './params'

  const params = defineModel<string>({ required: true })
  const emit = defineEmits<{ valid: [valid: boolean] }>()
  const decoded = computed(() => readParams(params.value))
  const mode = shallowRef(decoded.value.rows ? '键值对' : 'JSON')
  const jsonMode = computed(() => mode.value === 'JSON')

  function newRow(row: ParamRow = { key: '', type: '字符串', value: '' }) {
    return { ...row, id: Symbol() }
  }

  function loadRows() {
    return decoded.value.rows?.length ? decoded.value.rows.map(newRow) : [newRow()]
  }

  const rows = ref(loadRows())
  const encoded = computed(() => writeParams(rows.value))
  const error = computed(() => (jsonMode.value ? decoded.value.error : encoded.value.error))
  watch(error, (message) => emit('valid', !message), { immediate: true })

  watch(mode, () => {
    if (jsonMode.value) {
      if (decoded.value.formatted) params.value = decoded.value.formatted
    } else {
      rows.value = loadRows()
    }
  })

  watch(
    rows,
    (current, previous) => {
      // Loading rows from JSON should not rewrite the original text.
      if (current === previous && encoded.value.json !== undefined)
        params.value = encoded.value.json
    },
    { deep: true }
  )

  function changeType(row: ParamRow) {
    if (row.type === '布尔值' && row.value !== 'true') row.value = 'false'
  }
</script>

<template>
  <div class="params">
    <div class="flex items-center justify-between gap-2">
      <span>{{ $t('system.params.title') }}</span>
      <ElSegmented
        v-model="mode"
        :options="[
          { value: '键值对', label: $t('system.params.pairs') },
          { value: 'JSON', label: 'JSON' }
        ]"
        :aria-label="$t('system.params.mode')"
        size="small"
        :disabled="!!error || (jsonMode && !decoded.rows)"
      />
    </div>

    <template v-if="jsonMode">
      <ElInput
        v-model="params"
        type="textarea"
        class="json"
        :aria-label="$t('system.params.json')"
        :placeholder="$t('system.params.example')"
        spellcheck="false"
        :autosize="{ minRows: 4, maxRows: 9 }"
      />
      <div class="flex items-start justify-between gap-2">
        <span class="text-xs text-g-600">{{ !error ? decoded.hint : '' }}</span>
        <ElButton
          link
          type="primary"
          :disabled="!decoded.formatted"
          @click="params = decoded.formatted!"
          >{{ $t('system.params.format') }}</ElButton
        >
      </div>
    </template>

    <template v-else>
      <div v-for="(row, index) in rows" :key="row.id" class="param-row">
        <ElInput
          v-model="row.key"
          :aria-label="$t('system.params.key_number', { number: index + 1 })"
          :placeholder="$t('system.params.key')"
        />
        <ElSelect
          v-model="row.type"
          :aria-label="$t('system.params.type_number', { number: index + 1 })"
          @change="changeType(row)"
        >
          <ElOption
            v-for="(label, type) in {
              字符串: $t('system.params.string'),
              数字: $t('system.params.number'),
              布尔值: $t('system.params.boolean'),
              JSON: 'JSON'
            }"
            :key="type"
            :label="label"
            :value="type"
          />
        </ElSelect>
        <ElSwitch
          v-if="row.type === '布尔值'"
          v-model="row.value"
          :aria-label="$t('system.params.value_number', { number: index + 1 })"
          active-value="true"
          inactive-value="false"
          active-text="true"
          inactive-text="false"
          inline-prompt
          class="justify-self-center"
        />
        <ElInput
          v-else
          v-model="row.value"
          :aria-label="$t('system.params.value_number', { number: index + 1 })"
          :placeholder="
            row.type === 'JSON' ? $t('system.params.object') : $t('system.params.value')
          "
          :inputmode="row.type === '数字' ? 'decimal' : 'text'"
        />
        <ElButton
          link
          :icon="Close"
          :aria-label="$t('system.params.remove_number', { number: index + 1 })"
          :title="$t('system.params.remove')"
          @click="rows.splice(index, 1)"
        />
      </div>
      <ElButton
        class="justify-self-start"
        type="primary"
        link
        :icon="Plus"
        @click="rows.push(newRow())"
        >{{ $t('system.params.add') }}</ElButton
      >
    </template>

    <p v-if="error" role="alert" class="text-xs text-red-500">{{ error }}</p>
  </div>
</template>

<style scoped>
  .params {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
    padding-top: 4px;
  }

  .param-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 92px minmax(0, 1fr) 20px;
    gap: 6px;
    align-items: center;
  }

  .json :deep(textarea) {
    font-family: var(--font-mono, monospace);
    font-size: 13px;
  }
</style>
