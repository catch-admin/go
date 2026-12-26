import { useUserStore } from '@/store/modules/user'

export function useAction() {
  const user = useUserStore()

  function hasAction(permission: string): boolean {
    const actions = user.info.actions
    return Array.isArray(actions) && actions.includes(permission)
  }

  return { hasAction }
}
