/** 与 Admin 的 enums.PermissionType 一致。 */
export enum MenuType {
  Directory = 1,
  Page = 2,
  Action = 3,
  Iframe = 4,
  External = 5
}

export interface MenuMeta {
  activePath?: string
  fixedTab?: boolean
  isFullPage?: boolean
  isHideTab?: boolean
  keepAlive?: boolean
  link?: string
  openNewTab?: boolean
  showBadge?: boolean
  showTextBadge?: string
}

export interface NavigationMeta extends MenuMeta {
  title: string
  icon?: string
  isHide?: boolean
}

/** 导航树只包含可导航项，按钮由 actions 提供。 */
export interface NavigationMenu {
  id: number
  name: string
  path: string
  component?: string
  meta: NavigationMeta
  type: Exclude<MenuType, MenuType.Action>
  children?: NavigationMenu[]
}
