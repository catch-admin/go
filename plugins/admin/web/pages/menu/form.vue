<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import { computed, reactive, shallowRef, useId, useTemplateRef, watch } from 'vue'
  import {
    ElAutocomplete,
    ElButton,
    ElDivider,
    ElDrawer,
    ElMessage,
    ElRadioButton,
    ElRadioGroup,
    type FormRules
  } from 'element-plus'
  import { editorFormProps, preventImplicitSubmit } from '@/components/core/forms/admin-form/editor'
  import { textField } from '@/utils/form/fields'
  import { useFormSubmit } from '@/hooks/core/useFormSubmit'
  import AdminForm, { type FormItem } from '@/components/core/forms/admin-form/index.vue'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import { ComponentLoader } from '@/router/core/ComponentLoader'
  import { MenuType } from '@/types/menu'
  import { isHttpLink } from '@/utils/navigation/route'
  import {
    createMenu,
    menuTypeOptions,
    menuTypes,
    updateMenu,
    type MenuInput,
    type MenuNode
  } from '../../api'

  const props = defineProps<{
    node?: MenuNode
    parent?: MenuNode
    nodes: MenuNode[]
    keys: string[]
  }>()
  const emit = defineEmits<{ saved: []; closed: [] }>()
  const visible = shallowRef(true)
  const formId = useId()
  const formRef = useTemplateRef<InstanceType<typeof AdminForm>>('formRef')
  const { node, parent } = props
  type MenuForm = Omit<MenuInput, 'parent_id'> & {
    parent_id?: number
    component: string
    icon: string
  }
  const form = reactive<MenuForm>({
    parent_id: node?.parent_id ?? parent?.id ?? 0,
    type:
      node?.type ??
      (parent?.type === MenuType.Page
        ? MenuType.Action
        : parent
          ? MenuType.Page
          : MenuType.Directory),
    title: node?.title ?? '',
    name: node?.name ?? '',
    path: node?.path ?? '',
    component: node?.component ?? '',
    permission_key: node?.permission_key ?? '',
    icon: node?.icon ?? '',
    sort: node?.sort ?? 0,
    hidden: node?.hidden ?? false,
    status: node?.status ?? 1,
    meta: { ...node?.meta }
  })
  const isButton = computed(() => form.type === MenuType.Action)
  const isLink = computed(() => form.type === MenuType.Iframe || form.type === MenuType.External)
  const typeLabel = computed(() => menuTypes[form.type])

  interface ParentOption {
    id: number
    label: string
    disabled?: boolean
    children?: ParentOption[]
  }

  const allowRoot = computed(() => !isButton.value || node?.parent_id === 0)
  const parentOptions = computed(() => {
    function options(nodes: MenuNode[]): ParentOption[] {
      return nodes.flatMap((item) => {
        if (item.id === node?.id) return []
        const option = { id: item.id, label: formatMenuTitle(item.title) }
        if (isButton.value && item.type === MenuType.Page) return [option]
        if (item.type !== MenuType.Directory) return []
        const children = options(item.children)
        if (isButton.value && !children.length) return []
        return [{ ...option, disabled: isButton.value, children }]
      })
    }
    const items = options(props.nodes)
    if (allowRoot.value) items.unshift({ id: 0, label: $t('admin.menu.root') })
    return items
  })

  const icons = [
    'ri:folder-line',
    'ri:menu-line',
    'ri:home-line',
    'ri:dashboard-line',
    'ri:user-line',
    'ri:team-line',
    'ri:shield-user-line',
    'ri:settings-line',
    'ri:file-list-line',
    'ri:pie-chart-line',
    'ri:notification-line',
    'ri:book-line',
    'ri:global-line',
    'ri:links-line'
  ]
  function suggestIcons(query: string) {
    return icons.filter((icon) => icon.includes(query.toLowerCase())).map((value) => ({ value }))
  }

  const localPath = {
    validator: (_rule: unknown, value?: string) =>
      !value ||
      (value.startsWith('/') &&
        !/[:?#\\%\p{Cc}]|\/\//u.test(value) &&
        !value.split('/').some((part) => part === '.' || part === '..') &&
        (value === '/' || !value.endsWith('/'))),
    get message() {
      return $t('admin.menu.absolute_path')
    },
    trigger: 'blur'
  }

  const rules = computed<FormRules<MenuInput>>(() => ({
    parent_id: [
      {
        type: 'integer',
        required: true,
        min: allowRoot.value ? 0 : 1,
        message: $t('admin.menu.choose_parent'),
        trigger: 'change'
      }
    ],
    title: [
      {
        required: true,
        whitespace: true,
        message: $t('admin.common.name_required'),
        trigger: 'blur'
      }
    ],
    name: [
      {
        required: form.type === MenuType.Page,
        whitespace: true,
        message: $t('admin.menu.enter_route_name'),
        trigger: 'blur'
      }
    ],
    path: [
      {
        required: form.type === MenuType.Page || form.type === MenuType.Iframe,
        message: $t('admin.menu.enter_path'),
        trigger: 'blur'
      },
      localPath,
      {
        validator: (_rule, value) =>
          form.type !== MenuType.Iframe || /^\/outside\/iframe\/[^/\s]+$/.test(value),
        message: $t('admin.menu.iframe_hint'),
        trigger: 'blur'
      }
    ],
    component: [
      { required: true, message: $t('admin.menu.enter_component'), trigger: 'blur' },
      localPath,
      {
        validator: (_rule, value) => ComponentLoader.has(value),
        message: $t('admin.menu.no_component'),
        trigger: 'blur'
      }
    ],
    permission_key: [
      { required: isButton.value, message: $t('admin.menu.choose_permission'), trigger: 'change' }
    ],
    'meta.link': [
      { required: true, message: $t('admin.menu.enter_link'), trigger: 'blur' },
      {
        validator: (_rule, value) => isHttpLink(value),
        message: $t('admin.menu.link_hint'),
        trigger: 'blur'
      }
    ],
    'meta.activePath': [localPath]
  }))

  watch(
    () => form.type,
    (type, previous) => {
      if (type === MenuType.Action || previous === MenuType.Action) {
        const pageId = parent?.type === MenuType.Page ? parent.id : undefined
        const directoryId = parent?.type === MenuType.Directory ? parent.id : 0
        form.parent_id = type === MenuType.Action ? pageId : directoryId
        form.permission_key = ''
        form.icon = ''
        form.hidden = false
      }
      if (type === MenuType.Action || type === MenuType.External) form.name = ''
      if (isButton.value || isLink.value || previous === MenuType.Iframe) form.path = ''
      form.component = ''
      form.meta = isLink.value && form.meta.link ? { link: form.meta.link } : {}
    }
  )

  const items = computed<FormItem[]>(() => {
    const page = form.type === MenuType.Page
    const button = isButton.value
    const link = isLink.value
    const pathHint =
      form.type === MenuType.Iframe
        ? $t('admin.menu.iframe_example')
        : form.type === MenuType.Directory
          ? $t('admin.menu.optional_path')
          : $t('admin.menu.path_example')

    return [
      { key: 'type', label: $t('admin.menu.type'), span: 24 },
      {
        key: 'parent_id',
        label: $t('admin.menu.parent'),
        type: 'treeselect',
        props: {
          nodeKey: 'id',
          data: parentOptions.value,
          disabled: !!node?.plugin_id && button,
          placeholder: $t('admin.menu.choose_parent'),
          checkStrictly: true,
          defaultExpandAll: true,
          filterable: true
        }
      },
      textField(
        'title',
        $t('admin.menu.item_name', { type: typeLabel.value }),
        $t('admin.menu.enter_item', { type: typeLabel.value }),
        128
      ),
      {
        ...textField('path', $t('admin.menu.path'), pathHint, 255),
        hidden: button || form.type === MenuType.External
      },
      { key: 'component', label: $t('admin.menu.component'), hidden: !page },
      {
        ...textField('meta.link', $t('admin.menu.link'), $t('admin.menu.link_example'), 2048),
        hidden: !link
      },
      {
        key: 'permission_key',
        label: $t('admin.menu.permission_key'),
        type: 'select',
        hidden: !button,
        props: {
          disabled: !!node,
          placeholder: $t('admin.menu.permission_hint'),
          filterable: true,
          clearable: true,
          valueOnClear: '',
          options: props.keys.map((key) => ({ label: key, value: key }))
        }
      },
      { key: 'icon', label: $t('admin.menu.icon'), hidden: button },
      {
        key: 'sort',
        label: $t('admin.common.sort'),
        type: 'number',
        props: { precision: 0, controlsPosition: 'right', style: { width: '100%' } }
      },
      {
        ...textField('meta.showTextBadge', $t('admin.menu.badge'), $t('admin.menu.badge_hint'), 64),
        hidden: !page && !link
      },
      {
        ...textField(
          'name',
          $t('admin.menu.route'),
          page ? $t('admin.menu.unique_name') : $t('admin.menu.optional_name'),
          128,
          {
            disabled: !!node?.plugin_id
          }
        ),
        hidden: button || (form.type === MenuType.External && !node?.name)
      },
      {
        ...textField(
          'meta.activePath',
          $t('admin.menu.active_path'),
          $t('admin.menu.highlight'),
          255
        ),
        hidden: !page
      },
      { key: 'settings', label: '', span: 24 },
      {
        key: 'status',
        label: $t('admin.menu.enabled'),
        type: 'switch',
        props: { activeValue: 1, inactiveValue: 2 }
      },
      { key: 'meta.keepAlive', label: $t('admin.menu.keep_alive'), type: 'switch', hidden: !page },
      { key: 'hidden', label: $t('admin.menu.hide'), type: 'switch', hidden: button },
      { key: 'meta.showBadge', label: $t('admin.menu.show_badge'), type: 'switch', hidden: button },
      {
        key: 'meta.openNewTab',
        label: $t('admin.menu.new_window'),
        type: 'switch',
        hidden: form.type !== MenuType.Directory && !page
      },
      {
        key: 'meta.isHideTab',
        label: $t('admin.menu.hide_tab'),
        type: 'switch',
        hidden: !page && form.type !== MenuType.Iframe
      },
      {
        key: 'meta.fixedTab',
        label: $t('admin.menu.pin'),
        type: 'switch',
        hidden: !page,
        props: { disabled: form.meta.isHideTab }
      },
      { key: 'meta.isFullPage', label: $t('admin.menu.full_page'), type: 'switch', hidden: !page }
    ]
  })

  const { saving, submit: save } = useFormSubmit(formRef, async () => {
    if (form.parent_id === undefined) return
    const input = {
      ...form,
      name: form.name ?? '',
      path: form.path ?? '',
      permission_key: form.permission_key ?? '',
      parent_id: form.parent_id,
      sort: form.sort ?? 0,
      meta: { ...form.meta }
    }
    if (node) await updateMenu(node.id, input)
    else await createMenu(input)
    ElMessage.success($t('admin.common.saved'))
    visible.value = false
    emit('saved')
  })
</script>

<template>
  <ElDrawer
    v-model="visible"
    :title="$t(node ? 'admin.menu.edit' : 'admin.menu.create', { type: typeLabel })"
    size="min(820px, 100vw)"
    append-to-body
    :close-on-click-modal="!saving"
    :close-on-press-escape="!saving"
    :show-close="!saving"
    @closed="emit('closed')"
  >
    <AdminForm
      :key="form.type"
      ref="formRef"
      v-bind="editorFormProps"
      :form-id="formId"
      :model-value="form"
      :items="items"
      :rules="rules"
      :disabled="saving"
      :span="12"
      @keydown.enter="preventImplicitSubmit"
      @submit="save"
    >
      <template #type>
        <ElRadioGroup class="menu-type" v-model="form.type" :disabled="!!node">
          <ElRadioButton v-for="item in menuTypeOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </ElRadioButton>
        </ElRadioGroup>
        <p class="mt-2 w-full text-xs leading-5 text-[var(--el-text-color-secondary)]">
          {{ $t('admin.menu.instructions') }}
        </p>
      </template>
      <template #component>
        <ElAutocomplete
          v-model.trim="form.component"
          :fetch-suggestions="ComponentLoader.suggest"
          :placeholder="$t('admin.menu.component_example')"
          maxlength="255"
          clearable
          @select="formRef?.validateField('component')"
        />
      </template>
      <template #icon>
        <ElAutocomplete
          v-model.trim="form.icon"
          :fetch-suggestions="suggestIcons"
          :placeholder="$t('admin.menu.icon_example')"
          maxlength="128"
          clearable
        >
          <template #prefix><SvgIcon :icon="form.icon || 'ri:apps-line'" /></template>
          <template #default="{ item }"
            ><SvgIcon :icon="item.value" class="mr-2" />{{ item.value }}</template
          >
        </ElAutocomplete>
      </template>
      <template #settings>
        <ElDivider>{{ $t('admin.menu.more') }}</ElDivider>
      </template>
    </AdminForm>
    <template #footer>
      <ElButton :disabled="saving" @click="visible = false">{{
        $t('admin.common.cancel')
      }}</ElButton>
      <ElButton type="primary" :loading="saving" native-type="submit" :form="formId">{{
        $t('admin.common.ok')
      }}</ElButton>
    </template>
  </ElDrawer>
</template>

<style scoped>
  @media (width <= 680px) {
    .menu-type :deep(.el-radio-button__inner) {
      padding-inline: 10px !important;
    }
  }
</style>
