import { $t } from '@/locales'
import { adminRequest as request } from '@/utils/http'
import { MenuType, type MenuMeta } from '@/types/menu'
import type { Operations } from './types/api.generated'

export const menuTypes = {
  get [MenuType.Directory]() {
    return $t('admin.menu.directory')
  },
  get [MenuType.Page]() {
    return $t('admin.menu.page')
  },
  get [MenuType.Action]() {
    return $t('admin.menu.action')
  },
  get [MenuType.Iframe]() {
    return $t('admin.menu.iframe')
  },
  get [MenuType.External]() {
    return $t('admin.menu.external')
  }
} as const satisfies Record<MenuType, string>

export const menuTypeOptions = Object.keys(menuTypes).map((key) => {
  const value = Number(key) as MenuType
  return {
    value,
    get label() {
      return menuTypes[value]
    }
  }
})

type MenuList = Operations['permission.menus.index']['response']['data']
export type MenuInput = Required<Operations['permission.menus.store']['body']> & {
  type: MenuType
  status: 1 | 2
  meta: MenuMeta
}

// tree.Build 只将已创建的节点加入根和子节点数组。
export interface MenuNode extends NonNullable<MenuList['menus'][number]> {
  type: MenuType
  status: 1 | 2
  children: MenuNode[]
}

export enum DataRange {
  Unset = 0,
  All = 1,
  Custom = 2,
  Self = 3,
  Department = 4,
  DepartmentAndDescendants = 5
}

export type RoleInput = Operations['permission.roles.store']['body'] & {
  parent_id: number
}
export type RoleDataRangeInput = Operations['permission.roles.data-range']['body'] & {
  data_range: DataRange
}
type Roles = Operations['permission.roles.index']['response']['data']
export interface RoleNode extends NonNullable<Roles[number]> {
  data_range?: DataRange
  children: RoleNode[]
}
type RoleDetail = Operations['permission.roles.show']['response']['data']

type Departments = Operations['permission.departments.index']
export type DepartmentFilters = Departments['query'] & { status?: 1 | 2 }
// 编辑提交完整表单，省略联系方式会清空，省略排序会重置为 0。
export type DepartmentInput = Required<Operations['permission.departments.store']['body']> & {
  parent_id: number
}
export interface DepartmentNode extends NonNullable<Departments['response']['data'][number]> {
  status: 1 | 2
  children: DepartmentNode[]
}

declare module '@/types/api/excel' {
  interface ExcelExportFilters {
    positions: Operations['permission.positions.export']['body']
  }
}

type PositionStatus = 1 | 2
export type CreatePositionInput = Operations['permission.positions.store']['body'] & {
  status?: PositionStatus
}
export type UpdatePositionInput = Operations['permission.positions.update']['body']
export type PositionInput = Required<CreatePositionInput>
export type Position = Operations['permission.positions.show']['response']['data'] & {
  status: PositionStatus
}
export type PositionFilters = Operations['permission.positions.options']['query'] & {
  status?: PositionStatus
}
export type PositionOptions = Operations['permission.positions.options']['response']['data']

type AdminStatus = 1 | 2
export type CreateAdminInput = Operations['permission.admins.store']['body'] & {
  status: AdminStatus
}
export type UpdateAdminInput = Operations['permission.admins.update']['body'] & {
  status: AdminStatus
}
export type AdminInput = UpdateAdminInput & { email: string; mobile: string }
export type Admin = Operations['permission.admins.index']['response']['data'][number] & {
  status: AdminStatus
}
export type AdminFilters = Operations['permission.admins.index']['query'] & { status?: AdminStatus }

export type UserProfile = Operations['admin.profile.show']['response']['data']
type ProfileBody = Operations['admin.profile.update']['body']
// 保存资料会清空省略的联系方式，调用方须显式提供当前值或 null。
export type UpdateProfileInput = ProfileBody & Required<Pick<ProfileBody, 'email' | 'mobile'>>
type MyLoginLogs = Operations['admin.login-logs.index']
type LoginLog = MyLoginLogs['response']['data'][number] & { status: 1 | 2 }

export const getMenus = (signal?: AbortSignal) =>
  request.get<Omit<MenuList, 'menus'> & { menus: MenuNode[] }>({ url: '/menus', signal })
export const createMenu = (data: MenuInput) =>
  request.post<Operations['permission.menus.store']['response']['data']>({ url: '/menus', data })
export const updateMenu = (id: number, data: MenuInput) =>
  request.put<Operations['permission.menus.update']['response']['data']>({
    url: `/menus/${id}`,
    data: data satisfies Operations['permission.menus.update']['body']
  })
export const deleteMenu = (id: number) =>
  request.del<Operations['permission.menus.destroy']['response']['data']>({ url: `/menus/${id}` })

export const getRoles = (signal?: AbortSignal) => request.get<RoleNode[]>({ url: '/roles', signal })
export const getRole = (id: number) => request.get<RoleDetail>({ url: `/roles/${id}` })
export const updateRoleDataRange = (id: number, data: RoleDataRangeInput) =>
  request.put<Operations['permission.roles.data-range']['response']['data']>({
    url: `/roles/${id}/data-range`,
    data
  })
export const createRole = (data: RoleInput) =>
  request.post<Operations['permission.roles.store']['response']['data']>({ url: '/roles', data })
export const updateRole = (id: number, data: RoleInput) =>
  request.put<Operations['permission.roles.update']['response']['data']>({
    url: `/roles/${id}`,
    data: data satisfies Operations['permission.roles.update']['body']
  })
export const deleteRole = (id: number) =>
  request.del<Operations['permission.roles.destroy']['response']['data']>({ url: `/roles/${id}` })

export const getDepartments = (signal?: AbortSignal) =>
  request.get<DepartmentNode[]>({ url: '/departments', signal })
export const createDepartment = (data: DepartmentInput) =>
  request.post<Operations['permission.departments.store']['response']['data']>({
    url: '/departments',
    data
  })
export const updateDepartment = (id: number, data: DepartmentInput) =>
  request.put<Operations['permission.departments.update']['response']['data']>({
    url: `/departments/${id}`,
    data: data satisfies Operations['permission.departments.update']['body']
  })
export const deleteDepartment = (id: number) =>
  request.del<Operations['permission.departments.destroy']['response']['data']>({
    url: `/departments/${id}`
  })
export const toggleDepartment = (id: number) =>
  request.put<Operations['permission.departments.enable']['response']['data']>({
    url: `/departments/enable/${id}`
  })

export const getPositions = (
  params: Operations['permission.positions.index']['query'] & PositionFilters,
  signal?: AbortSignal
) => request.page<Position>({ url: '/positions', params, signal })
export const getPositionOptions = (params?: PositionFilters) =>
  request.get<PositionOptions>({ url: '/positions/options', params })
export const createPosition = (data: CreatePositionInput) =>
  request.post<Position>({ url: '/positions', data })
export const updatePosition = (id: number, data: UpdatePositionInput & { status?: never }) =>
  request.put<Position>({ url: `/positions/${id}`, data })
export const deletePosition = (id: number) => request.del<void>({ url: `/positions/${id}` })
export const togglePosition = (id: number) => request.put<void>({ url: `/positions/enable/${id}` })

export const getAdmins = (
  params: Api.Common.CommonSearchParams & AdminFilters,
  signal?: AbortSignal
) => request.page<Admin>({ url: '/admins', params, signal })
export const createAdmin = (data: CreateAdminInput) => request.post<Admin>({ url: '/admins', data })
export const updateAdmin = (id: number, data: UpdateAdminInput) =>
  request.put<Admin>({ url: `/admins/${id}`, data })
export const deleteAdmin = (id: number) => request.del<void>({ url: `/admins/${id}` })

export const getProfile = (signal?: AbortSignal) =>
  request.get<UserProfile>({ url: '/user/profile', signal })
export function updateProfile(input: UpdateProfileInput) {
  const data = new FormData()
  data.set('username', input.username)
  if (input.email) data.set('email', input.email)
  if (input.mobile) data.set('mobile', input.mobile)
  if (input.avatar) data.set('avatar', input.avatar)
  if (input.remove_avatar) data.set('remove_avatar', 'true')
  return request.put<Operations['admin.profile.update']['response']['data']>({
    url: '/user/profile',
    data
  })
}
export const changePassword = (data: Operations['admin.password.update']['body']) =>
  request.put<Operations['admin.password.update']['response']['data']>({
    url: '/user/password',
    data
  })
export const getMyLoginLogs = (
  params: Api.Common.CommonSearchParams & MyLoginLogs['query'],
  signal?: AbortSignal
) => request.page<LoginLog>({ url: '/user/login-logs', params, signal })
