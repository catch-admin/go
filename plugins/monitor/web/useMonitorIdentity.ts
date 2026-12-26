import { onScopeDispose, watch } from 'vue'
import { useUserStore } from '@/store/modules/user'

// 首屏由宿主的 useTable / useAsyncList 加载，身份变化时再统一清空和重载。
export function useMonitorIdentity(...reset: Array<() => void>) {
  const user = useUserStore()
  let version = 0
  watch(
    [() => user.accessToken, () => user.info.actions],
    () => {
      version++
      for (const invalidate of reset) invalidate()
    },
    { deep: true }
  )
  onScopeDispose(() => version++)
  return () => version
}
