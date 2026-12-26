<script setup lang="ts">
  import { computed, reactive, ref, shallowRef, useTemplateRef, watch } from 'vue'
  import {
    ElButton,
    ElInput,
    ElMessage,
    ElRadio,
    ElRadioGroup,
    ElTree,
    type CheckedInfo
  } from 'element-plus'
  import { $t } from '@/locales'
  import { useAction } from '@/hooks/core/useAction'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import {
    DataRange,
    getDepartments,
    updateRoleDataRange,
    type DepartmentNode,
    type RoleNode
  } from '../../api'
  import { dataRangeLabel, dataRanges } from './data-range'

  const { role } = defineProps<{ role: RoleNode }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const { hasAction } = useAction()
  const form = reactive({
    data_range: role.data_range ?? DataRange.Unset,
    department_ids: [] as number[]
  })
  const custom = computed(() => form.data_range === DataRange.Custom)
  const canChoose = computed(() => hasAction('permission.departments.index'))
  const departments = shallowRef<DepartmentNode[]>()
  const failed = ref(false)
  const retry = ref(0)
  const tree = useTemplateRef<InstanceType<typeof ElTree>>('tree')
  const items = computed(() => [
    { key: 'name', label: $t('admin.role.name') },
    { key: 'data_range', label: $t('admin.role.scope_options') },
    {
      key: 'department_ids',
      label: $t('admin.role.choose'),
      hidden: !custom.value || !canChoose.value
    }
  ])

  watch(
    [custom, canChoose, retry],
    async ([selected, allowed], _, onCleanup) => {
      if (!allowed) {
        departments.value = undefined
        form.department_ids = []
        return
      }
      if (!selected || departments.value) return
      const controller = new AbortController()
      const { signal } = controller
      onCleanup(() => controller.abort())
      failed.value = false
      try {
        const nodes = await getDepartments(signal)
        if (signal.aborted) return
        form.department_ids = role.department_ids?.slice() ?? []
        departments.value = nodes
      } catch {
        if (!signal.aborted) failed.value = true
      }
    },
    { immediate: true }
  )

  function check(_: unknown, { checkedNodes }: CheckedInfo) {
    form.department_ids = checkedNodes.map((node) => node.id)
  }

  async function save() {
    await updateRoleDataRange(role.id, {
      data_range: form.data_range,
      ...(custom.value && { department_ids: form.department_ids })
    })
    ElMessage.success($t('admin.role.scope_saved'))
  }
</script>

<template>
  <AdminFormDialog
    :title="$t('admin.role.scope')"
    width="min(540px, 96vw)"
    :form="form"
    :items="items"
    :submit="save"
    @saved="emit('saved')"
    @closed="emit('closed')"
  >
    <template #name>
      <span class="font-semibold break-all">{{ role.name }}</span>
    </template>
    <template #data_range>
      <ElRadioGroup
        v-model="form.data_range"
        class="scope-options"
        :aria-label="$t('admin.role.scope_options')"
      >
        <ElRadio
          v-for="value in dataRanges"
          :key="value"
          :value="value"
          :disabled="value === DataRange.Custom && !canChoose"
        >
          {{ value === DataRange.Unset ? $t('admin.role.unset') : dataRangeLabel(value) }}
        </ElRadio>
      </ElRadioGroup>
      <p v-if="!canChoose" class="text-xs text-[var(--el-text-color-secondary)]">
        {{ $t('admin.role.scope_unavailable') }}
      </p>
    </template>
    <template #department_ids>
      <div class="w-full" :aria-busy="!departments && !failed">
        <template v-if="departments">
          <ElInput
            clearable
            :placeholder="$t('admin.role.scope_search')"
            :aria-label="$t('admin.role.scope_search')"
            @input="tree?.filter($event)"
          />
          <ElTree
            ref="tree"
            class="mt-2 max-h-56 overflow-auto"
            node-key="id"
            :data="departments"
            :props="{ label: 'name' }"
            :default-checked-keys="form.department_ids"
            :filter-node-method="
              (keyword, node) => node.name.toLowerCase().includes(keyword.trim().toLowerCase())
            "
            check-strictly
            show-checkbox
            default-expand-all
            :expand-on-click-node="false"
            @check="check"
          />
          <span class="text-xs text-[var(--el-text-color-secondary)]">{{
            $t('admin.role.selection_hint')
          }}</span>
        </template>
        <template v-else-if="failed">
          {{ $t('admin.role.scope_load_error') }}
          <ElButton link type="primary" @click="retry++">{{ $t('admin.common.reload') }}</ElButton>
        </template>
        <div v-else v-loading="true" class="h-16" />
      </div>
    </template>
    <template #footer="{ formId, saving, cancel }">
      <ElButton :disabled="saving" @click="cancel">{{ $t('common.cancel') }}</ElButton>
      <ElButton
        type="primary"
        native-type="submit"
        :form="formId"
        :loading="saving"
        :disabled="custom && (!canChoose || !departments || !form.department_ids.length)"
      >
        {{ $t('common.save') }}
      </ElButton>
    </template>
  </AdminFormDialog>
</template>

<style scoped>
  .scope-options {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    width: 100%;
  }

  .scope-options :deep(.el-radio) {
    margin-right: 0;
    height: auto;
    min-height: 36px;
    white-space: normal;
  }

  @media (max-width: 480px) {
    .scope-options {
      grid-template-columns: 1fr;
    }
  }
</style>
