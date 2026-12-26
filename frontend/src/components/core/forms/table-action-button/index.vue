<!-- 表格按钮 -->
<template>
  <button
    type="button"
    :disabled="disabled || loading"
    :aria-busy="loading"
    :aria-label="title || type || icon"
    :title="title"
    :class="[
      'inline-flex items-center justify-center min-w-8 h-8 px-2.5 text-sm c-p rounded-md align-middle',
      'disabled:cursor-not-allowed! disabled:opacity-50 focus-visible:outline-2',
      compact ? 'mr-0! enabled:hover:brightness-95' : 'mr-2.5',
      buttonClass
    ]"
    :style="{ backgroundColor: buttonBgColor, color: iconColor }"
    @click="handleClick"
  >
    <SvgIcon v-if="loading" icon="ri:loader-4-line" class="animate-spin" aria-hidden="true" />
    <SvgIcon v-else :icon="iconContent" aria-hidden="true" />
  </button>
</template>

<script setup lang="ts">
  defineOptions({ name: 'TableActionButton' })

  interface Props {
    title?: string
    compact?: boolean
    disabled?: boolean
    loading?: boolean
    /** 按钮类型 */
    type?: 'add' | 'edit' | 'delete' | 'more' | 'view'
    /** 按钮图标 */
    icon?: string
    /** 按钮样式类 */
    iconClass?: string
    /** icon 颜色 */
    iconColor?: string
    /** 按钮背景色 */
    buttonBgColor?: string
  }

  const props = withDefaults(defineProps<Props>(), {})

  const emit = defineEmits<{
    (e: 'click'): void
  }>()

  // 默认按钮配置
  const defaultButtons = {
    add: { icon: 'ri:add-fill', class: 'bg-theme/12 text-theme' },
    edit: { icon: 'ri:pencil-line', class: 'bg-secondary/12 text-secondary' },
    delete: { icon: 'ri:delete-bin-5-line', class: 'bg-error/12 text-error' },
    view: { icon: 'ri:eye-line', class: 'bg-info/12 text-info' },
    more: { icon: 'ri:more-2-fill', class: '' }
  } as const

  // 获取图标内容
  const iconContent = computed(() => {
    return props.icon || (props.type ? defaultButtons[props.type]?.icon : '') || ''
  })

  // 获取按钮样式类
  const buttonClass = computed(() => {
    return props.iconClass || (props.type ? defaultButtons[props.type]?.class : '') || ''
  })

  const handleClick = () => {
    if (!props.disabled && !props.loading) emit('click')
  }
</script>

<style scoped>
  /* 仅调整内置按钮，保留调用方传入的图标和背景色。 */
  button:is(.bg-theme\/12, .bg-secondary\/12, .bg-info\/12, .bg-error\/12) {
    background-color: transparent;
    transition:
      background-color 0.14s ease,
      color 0.14s ease;

    &:not(.text-error) {
      color: var(--admin-gray-600);
    }

    &:enabled:is(:hover, :focus-visible) {
      background-color: color-mix(in srgb, currentcolor 11%, transparent);

      &:not(.text-error) {
        color: var(--admin-accent);
      }
    }
  }
</style>
