type TreeNode<T> = { id: number | string; children: T[] }

export function treeBranches<T extends Record<string, any>>(
  nodes: T[],
  children = 'children'
): T[] {
  return nodes.flatMap((node) => {
    const nested: T[] = node[children]
    return nested?.length ? [node, ...treeBranches(nested, children)] : []
  })
}

export function branchIds<T extends TreeNode<T>>(nodes: T[]): T['id'][] {
  return treeBranches(nodes).map((node) => node.id)
}

export function excludeSubtree<T extends TreeNode<T>>(nodes: T[], id?: T['id']): T[] {
  if (id === undefined) return nodes
  return nodes
    .filter((node) => node.id !== id)
    .map((node) => ({ ...node, children: excludeSubtree(node.children, id) }))
}

/** 保留匹配节点的祖先，可选择一并展示匹配节点的全部下级。 */
export function filterTree<T extends TreeNode<T>>(
  nodes: T[],
  matches: (node: T) => boolean,
  { keepDescendants = false } = {}
): T[] {
  function filter(items: T[]): T[] {
    return items.flatMap((node) => {
      const match = matches(node)
      if (match && keepDescendants) return [node]
      const children = filter(node.children)
      return match || children.length ? [{ ...node, children }] : []
    })
  }
  return filter(nodes)
}
