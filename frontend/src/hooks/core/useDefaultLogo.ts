import { computed } from 'vue'
import { useSettingStore } from '@/store/modules/setting'
import lightLogo from '@imgs/common/logo.svg'
import darkLogo from '@imgs/common/logo-dark.svg'

export function useDefaultLogo() {
  const settings = useSettingStore()
  return computed(() => (settings.isDark ? darkLogo : lightLogo))
}
