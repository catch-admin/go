import { defineStore } from 'pinia'
import { computed, shallowRef } from 'vue'
import AppConfig from '@/config'
import { getSystemConfig, type SystemConfig } from '@/api/system'
import { useUserStore } from './user'

export const useSystemConfigStore = defineStore('systemConfig', () => {
  const config = shallowRef<SystemConfig>()
  const { name, logo, favicon, default_avatar } = AppConfig.systemInfo
  let version = 0

  async function refresh() {
    const user = useUserStore()
    const token = user.accessToken
    if (!user.isLogin || !token) return

    const request = ++version
    const result = await getSystemConfig()
    if (request !== version || !user.isLogin || user.accessToken !== token) return
    config.value = result
    Object.assign(AppConfig.systemInfo, result.basic)
  }

  function reset() {
    version++
    config.value = undefined
    Object.assign(AppConfig.systemInfo, { name, logo, favicon, default_avatar })
  }

  return {
    config,
    basic: computed(() => config.value?.basic),
    login: computed(() => config.value?.login),
    security: computed(() => config.value?.security),
    upload: computed(() => config.value?.upload),
    refresh,
    reset
  }
})
