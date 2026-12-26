import { MenuType } from '@/types/menu'
import { filterTree } from '@/utils/tree'
import type { MenuNode, RoleNode } from '../../api'

export function affectsUserRoles(role: RoleNode, codes: string[] = []): boolean {
  return codes.includes(role.code) || role.children.some((child) => affectsUserRoles(child, codes))
}

export function permissionOptions(
  options: { nodes: MenuNode[]; ids: number[] },
  parentIds?: number[]
) {
  const allowed = parentIds && new Set(parentIds)
  const selectable = new Set<number>()

  const nodes = filterTree(options.nodes, (node) => {
    if (node.type === MenuType.Directory || node.children.length) return false
    if (allowed && !allowed.has(node.id)) return false
    selectable.add(node.id)
    return true
  })
  return { nodes, ids: options.ids.filter((id) => selectable.has(id)) }
}
