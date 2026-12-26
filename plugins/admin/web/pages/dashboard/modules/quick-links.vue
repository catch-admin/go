<script setup lang="ts">
  import { computed, ref, shallowRef } from 'vue'
  import { ElButton, ElCheckboxGroup, ElCheckbox, ElDialog } from 'element-plus'
  import { useStorage } from '@vueuse/core'
  import { useRouter } from 'vue-router'
  import { useMenuStore } from '@/store/modules/menu'
  import { handleMenuJump } from '@/utils/navigation/jump'
  import { formatMenuTitle } from '@/locales'
  import { StorageConfig } from '@/utils/storage'
  import { maxShortcuts, shortcutMenus, selectedMenus } from './workbench'

  const props = defineProps<{ userId: number }>()
  const menus = useMenuStore()
  const router = useRouter()
  const pages = computed(() => shortcutMenus(menus.menuList, (name) => router.hasRoute(name)))
  const saved = useStorage<string[]>(
    StorageConfig.generateStorageKey('shortcuts-' + props.userId),
    []
  )
  const selected = computed(() => selectedMenus(pages.value, saved.value))
  const visible = shallowRef(false)
  const draft = ref<string[]>([])
  const icons: Record<string, string> = {
    Admins: 'ri:group-line',
    Role: 'ri:shield-user-line',
    Menus: 'ri:layout-grid-line',
    Department: 'ri:organization-chart',
    Position: 'ri:briefcase-line',
    FileCenter: 'ri:folder-open-line',
    Dict: 'ri:book-open-line',
    SystemSetting: 'ri:settings-3-line',
    PluginManager: 'ri:puzzle-line',
    LoginLog: 'ri:login-circle-line',
    MonitorOverview: 'ri:dashboard-line',
    MonitorSecurityAudit: 'ri:shield-check-line',
    OperationLog: 'ri:file-list-3-line'
  }

  function edit() {
    draft.value = selected.value.map((page) => String(page.name))
    visible.value = true
  }

  function save() {
    saved.value = selectedMenus(pages.value, draft.value).map((page) => String(page.name))
    visible.value = false
  }
</script>

<template>
  <section v-if="pages.length" class="admin-card">
    <div class="links-body">
      <div class="section-head">
        <h2 class="text-base font-semibold text-g-900">{{ $t('admin.dashboard.shortcuts') }}</h2>
        <button type="button" class="more" @click="edit">
          <SvgIcon icon="ri:edit-2-line" /> {{ $t('admin.dashboard.customize') }}
        </button>
      </div>
      <div class="shortcuts">
        <button
          v-for="page in selected"
          :key="page.name"
          class="shortcut"
          :class="String(page.name)"
          type="button"
          @click="handleMenuJump(page)"
        >
          <span class="tile">
            <SvgIcon :icon="page.meta.icon || icons[String(page.name)] || 'ri:apps-line'" />
          </span>
          <span class="truncate" :title="formatMenuTitle(page.meta.title)">{{
            formatMenuTitle(page.meta.title)
          }}</span>
        </button>
      </div>
    </div>
    <ElDialog
      v-model="visible"
      :title="$t('admin.dashboard.customize_title')"
      append-to-body
      width="min(500px, 94vw)"
    >
      <p class="mb-4 text-sm text-g-600">{{
        $t('admin.dashboard.customize_hint', { max: maxShortcuts })
      }}</p>
      <ElCheckboxGroup
        v-model="draft"
        :max="maxShortcuts"
        class="!grid max-h-[50vh] grid-cols-2 gap-2 overflow-auto"
      >
        <ElCheckbox
          v-for="page in pages"
          :key="page.name"
          :value="String(page.name)"
          border
          class="!mr-0"
        >
          {{ formatMenuTitle(page.meta.title) }}
          <small v-if="draft.includes(String(page.name))">{{
            draft.indexOf(String(page.name)) + 1
          }}</small>
        </ElCheckbox>
      </ElCheckboxGroup>
      <template #footer>
        <ElButton @click="visible = false">{{ $t('admin.common.cancel') }}</ElButton>
        <ElButton type="primary" :disabled="!draft.length" @click="save">{{
          $t('admin.common.save')
        }}</ElButton>
      </template>
    </ElDialog>
  </section>
</template>

<style scoped>
  .shortcuts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px 14px;
    padding: 0 var(--gutter) 20px;
  }

  .shortcut {
    display: flex;
    gap: 11px;
    align-items: center;
    min-width: 0;
    padding: 9px 10px;
    font-size: 14px;
    font-weight: 500;
    color: var(--admin-gray-800);
    background: var(--admin-gray-100);
    border-radius: 10px;
    transition:
      background-color 0.18s,
      color 0.18s;
  }

  .tile {
    display: grid;
    flex: none;
    place-items: center;
    width: 32px;
    height: 32px;
    font-size: 19px;
    color: var(--admin-accent);
    background-color: color-mix(in srgb, currentcolor 10%, var(--default-box-color));
    border-radius: 9px;
    transition: transform 0.2s;
  }

  :global(.dark .quick .tile) {
    color-scheme: dark;
  }

  .Role .tile,
  .PluginManager .tile {
    color: light-dark(#8652d7, #bb9aff);
  }

  .Position .tile,
  .OperationLog .tile {
    color: var(--admin-success);
  }

  .FileCenter .tile {
    color: light-dark(#c8810c, #ffc166);
  }

  .SystemSetting .tile {
    color: light-dark(#4277ca, #80b4ff);
  }

  .MonitorOverview .tile {
    color: light-dark(#0b939e, #65dae1);
  }

  .shortcut:hover {
    color: var(--admin-accent);
    background: var(--admin-accent-soft);
  }

  .shortcut:hover .tile {
    transform: translateY(-2px);
  }

  @container (min-width: 540px) {
    .shortcuts {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  @container (min-width: 880px) {
    .links-body {
      display: flex;
      gap: 22px;
      align-items: center;
      padding: 16px var(--gutter);
    }

    .links-body .section-head {
      display: contents;
    }

    .links-body .more {
      order: 1;
      margin-left: auto;
    }

    .shortcuts {
      display: flex;
      flex: 1;
      gap: 8px;
      min-width: 0;
      padding: 0;
    }

    .shortcut {
      flex: 1;
      gap: 7px;
      justify-content: center;
      max-width: 170px;
      padding: 6px;
      font-size: 13px;
    }
  }

  @container (max-width: 380px) {
    .shortcuts {
      gap: 8px;
    }

    .shortcut {
      gap: 7px;
      padding: 7px;
      font-size: 13px;
    }

    .tile {
      width: 28px;
      height: 28px;
    }
  }
</style>
