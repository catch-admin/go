<!-- 更多按钮 -->
<template>
  <div>
    <ElDropdown v-if="visibleItems.length">
      <IconButton icon="ri:more-2-fill" class="!size-8 bg-g-200 dark:bg-g-300/45 text-sm" />
      <template #dropdown>
        <ElDropdownMenu>
          <ElDropdownItem
            v-for="item in visibleItems"
            :key="item.key"
            :disabled="item.disabled"
            @click="handleClick(item)"
          >
            <div class="flex-c gap-2" :style="{ color: item.color }">
              <SvgIcon v-if="item.icon" :icon="item.icon" />
              <span>{{ item.label }}</span>
            </div>
          </ElDropdownItem>
        </ElDropdownMenu>
      </template>
    </ElDropdown>
  </div>
</template>

<script setup lang="ts">
  import { useAction } from '@/hooks/core/useAction'

  defineOptions({ name: 'MoreActionsMenu' })

  const { hasAction } = useAction()

  export interface ButtonMoreItem {
    /** 按钮标识，可用于点击事件 */
    key: string | number
    /** 按钮文本 */
    label: string
    /** 是否禁用 */
    disabled?: boolean
    /** 权限标识 */
    action?: string
    /** 图标组件 */
    icon?: string
    /** 文本颜色 */
    color?: string
    /** 图标颜色（优先级高于 color） */
    iconColor?: string
  }

  interface Props {
    /** 下拉项列表 */
    list: ButtonMoreItem[]
    /** 整体权限控制 */
    action?: string
  }

  const props = defineProps<Props>()
  const visibleItems = computed(() => {
    if (props.action && !hasAction(props.action)) return []
    return props.list.filter((item) => !item.action || hasAction(item.action))
  })

  const emit = defineEmits<{
    (e: 'click', item: ButtonMoreItem): void
  }>()

  const handleClick = (item: ButtonMoreItem) => {
    emit('click', item)
  }
</script>
