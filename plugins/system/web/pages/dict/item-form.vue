<script setup lang="ts">
  import { $t } from '@/locales'
  import { computed, reactive } from 'vue'
  import { Lock } from '@element-plus/icons-vue'
  import { ElMessage, ElSegmented, ElTag, type FormRules } from 'element-plus'
  import type { FormItem } from '@/components/core/forms/admin-form/index.vue'
  import AdminFormDialog from '@/components/core/forms/admin-form-dialog/index.vue'
  import { sortField, textField } from '@/utils/form/fields'
  import { descriptionField } from '@plugins/admin/web/components/formFields'
  import { dictTagType } from '../../components/dictOptions'
  import {
    createDictItem,
    updateDictItem,
    type Dict,
    type DictItem,
    type DictTagType
  } from '../../api'

  const { dict, item } = defineProps<{ dict: Dict; item: DictItem | null }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const form = reactive({
    label: item?.label ?? '',
    value: item?.value ?? '',
    tag_type: item?.tag_type ?? '',
    sort: item?.sort ?? 1,
    description: item?.description ?? null
  })
  const tags = computed(
    () =>
      [
        { value: '', label: $t('system.dict.plain') },
        { value: 'primary', label: $t('system.dict.primary') },
        { value: 'success', label: $t('system.ui.success') },
        { value: 'warning', label: $t('system.dict.warning') },
        { value: 'danger', label: $t('system.dict.danger') },
        { value: 'info', label: $t('system.dict.info') }
      ] satisfies { value: DictTagType | ''; label: string }[]
  )
  const rules = computed<FormRules<typeof form>>(() => ({
    label: [
      { required: true, whitespace: true, message: $t('system.dict.enter_label'), trigger: 'blur' }
    ],
    value: item
      ? []
      : [
          {
            required: true,
            whitespace: true,
            message: $t('system.dict.enter_value'),
            trigger: 'blur'
          }
        ],
    sort: [
      {
        required: true,
        type: 'integer',
        min: 0,
        max: 2147483647,
        message: $t('system.dict.order_range')
      }
    ]
  }))
  const items = computed<FormItem[]>(() => [
    { key: 'dict_id', label: '' },
    {
      ...textField('label', $t('system.dict.label'), $t('system.dict.label_example'), 128),
      span: 12
    },
    {
      ...textField(
        'value',
        item ? $t('system.dict.value') : $t('system.dict.new_value'),
        $t('system.dict.value_example'),
        128,
        {
          readonly: !!item,
          suffixIcon: item ? Lock : undefined
        }
      ),
      span: 12
    },
    { key: 'tag_type', label: $t('system.dict.style') },
    { ...sortField, span: 12, props: { ...sortField.props, max: 2147483647 } },
    descriptionField($t('system.ui.notes'), 2)
  ])

  async function save() {
    const input = {
      label: form.label,
      tag_type: form.tag_type || null,
      sort: form.sort,
      description: form.description || null
    }
    if (item) await updateDictItem(dict.id, item.id, input)
    else await createDictItem(dict.id, { ...input, value: form.value })
    ElMessage.success(item ? $t('system.dict.item_updated') : $t('system.dict.item_created'))
  }
</script>

<template>
  <AdminFormDialog
    :title="item ? $t('system.navigation.edit_item') : $t('system.navigation.add_item')"
    width="min(600px, 96vw)"
    :form="form"
    :items="items"
    :rules="rules"
    :submit="save"
    @saved="emit('saved')"
    @closed="emit('closed')"
  >
    <template #dict_id>
      <div class="flex-c w-full gap-2 text-sm">
        <span class="shrink-0 text-g-600">{{ $t('system.dict.parent') }}</span>
        <span class="truncate font-medium" :title="dict.name">{{ dict.name }}</span>
        <code
          class="max-w-1/2 truncate rounded bg-g-100 px-1.5 py-0.5 text-xs text-g-600"
          :title="dict.code"
          >{{ dict.code }}</code
        >
      </div>
    </template>
    <template #tag_type>
      <div class="flex w-full flex-wrap items-center gap-x-5 gap-y-2">
        <ElSegmented
          v-model="form.tag_type"
          :options="tags"
          :aria-label="$t('system.dict.style')"
          class="tag-options"
        >
          <template #default="{ item: option }">
            <span
              class="flex-cc size-5 rounded-full"
              :style="{
                background: option.value ? 'var(--admin-' + option.value + ')' : undefined
              }"
              :title="option.label"
            >
              <span v-if="!option.value" aria-hidden="true">T</span>
              <span class="sr-only">{{ option.label }}</span>
            </span>
          </template>
        </ElSegmented>
        <div class="flex-c min-w-0 flex-auto basis-36 gap-2" aria-live="polite">
          <span class="shrink-0 text-xs text-g-600">{{ $t('system.ui.preview') }}</span>
          <ElTag
            v-if="form.tag_type"
            :type="dictTagType(form.tag_type)"
            class="min-w-0 [&_.el-tag__content]:min-w-0"
          >
            <span class="block truncate" :title="form.label">{{
              form.label || $t('system.dict.sample')
            }}</span>
          </ElTag>
          <span v-else class="truncate" :title="form.label">{{
            form.label || $t('system.dict.sample')
          }}</span>
        </div>
      </div>
    </template>
  </AdminFormDialog>
</template>

<style scoped>
  .tag-options {
    --el-segmented-item-selected-bg-color: var(--default-box-color);
    --el-segmented-item-selected-color: var(--admin-gray-900);

    max-width: 100%;
  }

  .tag-options :deep(.el-segmented__item-label) {
    overflow: visible;
  }

  .tag-options :deep(.is-selected .rounded-full) {
    outline: 2px solid var(--admin-accent);
    outline-offset: 2px;
  }
</style>
