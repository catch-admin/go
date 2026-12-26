<script setup lang="ts">
  import { computed, shallowRef, useId, useTemplateRef, watch } from 'vue'
  import { useTimeout } from '@vueuse/core'
  import { ElAlert, ElButton, ElDialog, ElSkeleton, type FormRules } from 'element-plus'
  import AdminForm, { type FormItem } from '@/components/core/forms/admin-form/index.vue'
  import { editorFormProps } from '@/components/core/forms/admin-form/editor'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import type { MenuNode, RoleNode } from '../api'
  import AssignmentTree from './AssignmentTree.vue'

  type Option = RoleNode | MenuNode
  const formId = useId()
  const formRef = useTemplateRef<InstanceType<typeof AdminForm>>('formRef')
  const assignmentTree = useTemplateRef<InstanceType<typeof AssignmentTree>>('assignmentTree')
  const visible = shallowRef(true)
  const props = defineProps<{
    kind: 'roles' | 'permissions'
    title: string
    editing: boolean
    form: Record<string, unknown>
    items: FormItem[]
    rules: FormRules
    submit: (ids?: number[]) => Promise<void>
    load?: (retry: boolean) => Promise<{ nodes: Option[]; ids?: number[] }>
  }>()
  const emit = defineEmits<{ closed: []; refresh: [] }>()
  const roles = computed(() => props.kind === 'roles')
  const nodes = shallowRef<Option[]>()
  const loading = shallowRef(false)
  const { ready: maskReady, start: delayMask } = useTimeout(150, {
    immediate: false,
    controls: true
  })
  const loadError = shallowRef<'failed' | 'stale'>()
  const { saving, submit: save } = useFormSubmit(formRef, async (ids?: number[]) => {
    await props.submit(ids)
    visible.value = false
  })
  const saveDisabled = computed(
    () => saving.value || (!!props.load && (loading.value || !!loadError.value || !nodes.value))
  )
  const initial = shallowRef<number[]>([])
  const selected = shallowRef<number[]>([])
  const options = new Set<number>()

  function indexOptions(items: Option[]) {
    for (const item of items) {
      options.add(item.id)
      indexOptions(item.children)
    }
  }

  async function loadOptions() {
    const load = props.load
    const retry = !!loadError.value
    loadError.value = undefined
    loading.value = !!load
    if (!load) {
      nodes.value = undefined
      return
    }
    // 切换上级时保留树的占位，快速响应无需显示遮罩。
    if (nodes.value) delayMask()
    try {
      const data = await load(retry)
      if (load !== props.load) return
      options.clear()
      indexOptions(data.nodes)
      if (!Array.isArray(data.ids) || data.ids.some((id) => !options.has(id))) {
        loadError.value = 'stale'
        return
      }
      selected.value = changed.value ? selected.value.filter((id) => options.has(id)) : data.ids
      initial.value = data.ids
      nodes.value = data.nodes
    } catch {
      if (load === props.load) loadError.value = 'failed'
    } finally {
      if (load === props.load) loading.value = false
    }
  }

  const changed = computed(() => {
    const ids = new Set(selected.value)
    return ids.size !== initial.value.length || initial.value.some((id) => !ids.has(id))
  })

  function handleSubmit() {
    if (saveDisabled.value) return
    const include = props.load && (!props.editing || changed.value)
    if (!include) return save()
    return save(roles.value ? selected.value : assignmentTree.value?.getPermissionIds())
  }

  function refreshAccounts() {
    visible.value = false
    emit('refresh')
  }

  watch(() => props.load, loadOptions, { immediate: true })
</script>

<template>
  <ElDialog
    v-model="visible"
    :title="title"
    align-center
    :width="load ? 'min(864px, 96vw)' : 'min(460px, 96vw)'"
    body-class="assignment-body"
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
    :show-close="!saving"
    @closed="emit('closed')"
  >
    <div class="layout" :class="{ split: load }">
      <section class="details min-w-0 p-5">
        <h3 v-if="load" class="mb-4 font-semibold">{{
          roles ? $t('admin.assignment.account') : $t('admin.assignment.role')
        }}</h3>
        <AdminForm
          ref="formRef"
          v-bind="editorFormProps"
          :form-id="formId"
          :model-value="form"
          :items="items"
          :rules="rules"
          :disabled="saving"
          @submit="handleSubmit"
        />
        <slot />
      </section>
      <section
        v-if="load"
        v-loading="!!nodes && loading && maskReady"
        :aria-busy="loading"
        class="assignment relative min-w-0 p-5"
      >
        <div v-if="nodes" :inert="loading" :class="{ invisible: loadError }">
          <AssignmentTree
            ref="assignmentTree"
            :roles="roles"
            :nodes="nodes"
            :disabled="saving"
            v-model="selected"
          />
        </div>
        <div
          v-if="loadError"
          class="flex flex-col items-start gap-3"
          :class="{ 'absolute inset-5': nodes }"
        >
          <template v-if="roles && loadError === 'stale'">
            <ElAlert :title="$t('admin.assignment.stale')" type="warning" :closable="false" />
            <ElButton @click="refreshAccounts">{{ $t('admin.assignment.refresh') }}</ElButton>
          </template>
          <template v-else>
            <ElAlert
              :title="
                roles ? $t('admin.assignment.load_roles') : $t('admin.assignment.load_permissions')
              "
              type="error"
              :closable="false"
            />
            <ElButton @click="loadOptions">{{ $t('admin.common.reload') }}</ElButton>
          </template>
        </div>
        <ElSkeleton v-else-if="!nodes" :rows="5" animated />
      </section>
    </div>
    <template #footer>
      <ElButton :disabled="saving" @click="visible = false">{{
        $t('admin.common.cancel')
      }}</ElButton>
      <ElButton
        type="primary"
        native-type="submit"
        :form="formId"
        :loading="saving"
        :disabled="saveDisabled"
      >
        {{ $t('admin.common.save') }}
      </ElButton>
    </template>
  </ElDialog>
</template>

<style scoped>
  :global(.el-dialog__body.assignment-body) {
    padding: 0 !important;
    margin-inline: calc(-1 * var(--el-dialog-padding-primary));
    max-height: calc(100dvh - 150px);
    overflow: auto;
    border-block: 1px solid var(--el-border-color-lighter);
  }

  .layout {
    color: var(--el-text-color-primary);
  }

  .split {
    display: grid;
    grid-template-columns: 2fr 3fr;
  }

  .assignment {
    border-left: 1px solid var(--el-border-color-lighter);
  }

  .details :deep(.el-form-item__label) {
    height: auto !important;
    line-height: 20px !important;
    margin-bottom: 6px;
  }

  @media (max-width: 720px) {
    .split {
      grid-template-columns: 1fr;
    }

    .assignment {
      border-left: 0;
      border-top: 1px solid var(--el-border-color-lighter);
    }
  }
</style>
