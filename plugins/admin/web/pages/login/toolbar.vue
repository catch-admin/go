<script lang="ts">
  export type LoginPosition = 'right' | 'center'
</script>

<script setup lang="ts">
  import { computed } from 'vue'
  import { useI18n } from 'vue-i18n'
  import { ElDropdown, ElDropdownItem, ElDropdownMenu, ElIcon, ElPopover } from 'element-plus'
  import { ArrowDown, Brush, Check, Moon, Sunny } from '@element-plus/icons-vue'
  import AppConfig from '@/config'
  import { useHeaderBar } from '@/hooks/core/useHeaderBar'
  import { languageOptions } from '@/locales'
  import type { LanguageEnum } from '@/enums/appEnum'
  import { useSettingStore } from '@/store/modules/setting'
  import { useUserStore } from '@/store/modules/user'
  import { themeAnimation } from '@/utils/ui/animation'

  defineProps<{ layout: LoginPosition }>()
  const emit = defineEmits<{ select: [position: LoginPosition] }>()

  const { t, locale } = useI18n({ useScope: 'global' })
  const language = computed(() => languageOptions.find((item) => item.value === locale.value))
  const settings = useSettingStore()
  const user = useUserStore()
  const { shouldShowLanguage, shouldShowThemeToggle } = useHeaderBar()

  function changeLanguage(value: LanguageEnum) {
    locale.value = value
    user.setLanguage(value)
  }
</script>

<template>
  <div class="tools flex items-center gap-1">
    <div class="layouts" role="group" :aria-label="t('admin.login.layout')">
      <button
        v-for="position in ['center', 'right'] as const"
        :key="position"
        type="button"
        class="tool"
        :aria-label="t(`admin.login.${position}`)"
        :title="t(`admin.login.${position}`)"
        :aria-pressed="layout === position"
        @click="emit('select', position)"
      >
        <svg
          width="20"
          height="20"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.65"
          aria-hidden="true"
        >
          <rect x="2" y="4" width="20" height="16" rx="2.5" />
          <rect
            :x="position === 'center' ? 8 : 12"
            y="7"
            :width="position === 'center' ? 8 : 7"
            height="10"
            rx="1"
            fill="currentColor"
            stroke="none"
          />
        </svg>
      </button>
    </div>
    <ElDropdown v-if="shouldShowLanguage" trigger="click" @command="changeLanguage">
      <button type="button" class="tool language" :aria-label="language?.label">
        <svg
          width="19"
          height="19"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.7"
          aria-hidden="true"
        >
          <circle cx="12" cy="12" r="9.5" />
          <ellipse cx="12" cy="12" rx="4.3" ry="9.5" />
          <path d="M2.5 12h19" />
        </svg>
        <span class="max-sm:hidden">{{ language?.label }}</span>
        <ElIcon :size="12" class="max-sm:!hidden"><ArrowDown /></ElIcon>
      </button>
      <template #dropdown>
        <ElDropdownMenu>
          <ElDropdownItem v-for="item in languageOptions" :key="item.value" :command="item.value">
            {{ item.label }}
            <ElIcon v-if="locale === item.value" class="ml-2"><Check /></ElIcon>
          </ElDropdownItem>
        </ElDropdownMenu>
      </template>
    </ElDropdown>
    <span v-if="shouldShowLanguage" class="mx-2 h-4 w-px bg-g-300 max-sm:hidden"></span>
    <ElPopover trigger="click" placement="bottom-end" width="192">
      <template #reference>
        <button
          type="button"
          class="tool max-sm:!hidden"
          :aria-label="t('admin.login.color')"
          :title="t('admin.login.color')"
        >
          <ElIcon><Brush /></ElIcon>
        </button>
      </template>
      <div class="flex flex-wrap justify-center gap-2">
        <button
          v-for="color in AppConfig.systemMainColor"
          :key="color"
          type="button"
          :aria-label="color"
          :aria-pressed="settings.systemThemeColor === color"
          class="flex size-6 cursor-pointer items-center justify-center rounded-full text-white"
          :style="{ backgroundColor: color }"
          @click="settings.setElementTheme(color)"
        >
          <ElIcon v-if="settings.systemThemeColor === color"><Check /></ElIcon>
        </button>
      </div>
    </ElPopover>
    <button
      v-if="shouldShowThemeToggle"
      type="button"
      class="tool"
      :aria-label="t('admin.login.theme')"
      :title="t('admin.login.theme')"
      @click="themeAnimation"
    >
      <ElIcon><Sunny v-if="settings.isDark" /><Moon v-else /></ElIcon>
    </button>
  </div>
</template>

<style scoped>
  .tools {
    flex: none;
    color: var(--admin-gray-700);
  }

  .layouts {
    display: flex;
    padding: 3px;
    margin-right: 12px;
    border-radius: 8px;
    background: var(--admin-gray-100);
  }

  .layouts .tool {
    min-width: 34px;
    min-height: 30px;
    border-radius: 5px;
    transition: none;
  }

  .layouts .tool[aria-pressed='true'] {
    background: var(--default-box-color);
    color: var(--admin-accent);
    box-shadow: 0 1px 4px rgb(0 18 64 / 15%);
  }

  .tool {
    display: flex;
    align-items: center;
    justify-content: center;
    min-width: 38px;
    min-height: 38px;
    font-size: 20px;
    color: inherit;
    cursor: pointer;
    border-radius: 9px;
    transition: background-color 0.2s;
  }

  .language {
    color: var(--admin-gray-700);
    gap: 8px;
    padding: 0 8px;
    font-size: 14px;
  }

  .tool:hover,
  .tool:focus-visible {
    background: var(--admin-gray-200);
  }

  @media (width < 640px) {
    .layouts {
      margin-right: 0;
    }

    .tool,
    .layouts .tool {
      min-width: 30px;
    }

    .language {
      padding: 0;
    }
  }
</style>
