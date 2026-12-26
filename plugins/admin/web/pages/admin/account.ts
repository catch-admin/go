import type { Admin, AdminInput, DepartmentNode } from '../../api'

export function accountFields(account: Admin | null): AdminInput & { password: string } {
  return {
    username: account?.username ?? '',
    department_id: account?.department_id || undefined,
    email: account?.email ?? '',
    mobile: account?.mobile ?? '',
    status: account?.status ?? 1,
    password: ''
  }
}

export function accountInput(
  fields: AdminInput,
  original: Admin | null,
  departments?: DepartmentNode[],
  roleIds?: number[]
): AdminInput {
  const { department_id, position_ids, ...account } = fields
  const input: AdminInput = {
    ...account,
    email: account.email ?? '',
    mobile: account.mobile ?? '',
    password: account.password || undefined
  }
  const departmentId = department_id ?? 0
  if (departments && departmentId !== original?.department_id) input.department_id = departmentId
  if (position_ids) {
    const before = new Set(original?.position_ids)
    const changed =
      position_ids.length !== before.size || position_ids.some((id) => !before.has(id))
    if (!original || changed) input.position_ids = position_ids
  }
  if (roleIds) input.role_ids = roleIds
  return input
}
