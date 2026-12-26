import { $t } from '@/locales'
import type { ExcelTask } from '@/api/excel'
import type { AppRouteRecord } from '@/types/router'
import { MenuType } from '@/types/menu'

export const maxShortcuts = 6

export function shortcutMenus(items: AppRouteRecord[], registered: (name: string) => boolean) {
  const pages: AppRouteRecord[] = []
  function collect(item: AppRouteRecord) {
    if (item.meta.isHide) return
    if (item.children?.length) {
      item.children.forEach(collect)
      return
    }
    if (
      item.type === MenuType.Page &&
      typeof item.name === 'string' &&
      !item.meta.link &&
      !item.meta.isIframe &&
      item.path &&
      !item.path.includes(':') &&
      registered(item.name)
    ) {
      pages.push(item)
    }
  }
  items.forEach(collect)
  return pages
}

export function selectedMenus(pages: AppRouteRecord[], saved: string[]) {
  const byName = new Map(pages.map((page) => [page.name, page]))
  const selected = (Array.isArray(saved) ? [...new Set(saved)] : [])
    .map((name) => byName.get(name))
    .filter((page): page is AppRouteRecord => !!page)
  if (selected.length) return selected.slice(0, maxShortcuts)
  const preferred = ['Admins', 'Role', 'FileCenter', 'Position', 'SystemSetting', 'MonitorOverview']
  const defaults = preferred
    .map((name) => byName.get(name))
    .filter((page): page is AppRouteRecord => !!page)
  return [...new Set([...defaults, ...pages])].slice(0, maxShortcuts)
}

export function pendingTasks(rows: ExcelTask[]) {
  const followUp = rows.filter(
    (t) => t.status === 4 || (t.status === 3 && t.type === 'import' && t.failed > 0)
  )
  const active = rows.filter((t) => t.status === 1 || t.status === 2)
  return {
    recent: rows.slice(0, 3),
    tasks: [...followUp, ...active],
    followUp: followUp.length,
    running: active.length > 0
  }
}

export function initialSection(input: {
  urgent: boolean
  followUp: number
  unread: number
  running: boolean
  events: number
}) {
  if (input.urgent) return 'events'
  if (input.followUp) return 'tasks'
  if (input.unread) return 'messages'
  if (input.running) return 'tasks'
  return input.events ? 'events' : 'tasks'
}

export function maskAddress(address: string) {
  if (!address) return '—'
  if (address.includes(':')) {
    const prefix = address.split('::')[0].split(':').slice(0, 3).join(':')
    return prefix ? prefix + ':…' : '::…'
  }
  return address.replace(/\.[^.]+$/, '.*')
}

const resourceLabels: Record<string, string> = {
  admins: 'admin.activity.admins',
  roles: 'admin.activity.roles',
  positions: 'admin.activity.positions',
  departments: 'admin.activity.departments',
  menus: 'admin.activity.menus',
  files: 'admin.activity.files',
  'file-folders': 'admin.activity.folders',
  dicts: 'admin.activity.dicts',
  'dict-items': 'admin.activity.dict_items',
  settings: 'admin.activity.settings',
  'file-storages': 'admin.activity.storage',
  plugins: 'admin.activity.plugins'
}

const verbs: Record<string, string> = {
  index: 'admin.activity.index',
  show: 'admin.activity.show',
  move: 'admin.activity.move',
  download: 'admin.activity.download',
  store: 'admin.activity.store',
  update: 'admin.activity.update',
  destroy: 'admin.activity.destroy',
  enable: 'admin.activity.enable',
  import: 'admin.activity.import',
  export: 'admin.activity.export'
}

const actionNames: Record<string, string> = {
  'permission.files.update': 'admin.activity.rename',
  'permission.files.summary': 'admin.activity.summary',
  'permission.upload.file': 'admin.activity.upload',
  'permission.upload.image': 'admin.activity.upload_image',
  'permission.plugins.disable': 'admin.activity.disable_plugin',
  'permission.plugins.enable': 'admin.activity.enable_plugin',
  'permission.dicts.options': 'admin.activity.options',
  'permission.file-storages.default': 'admin.activity.default_storage',
  'permission.file-storages.status': 'admin.activity.toggle_storage',
  'permission.file-storage-checks.store': 'admin.activity.check_storage',
  'permission.file-storage-checks.complete': 'admin.activity.confirm_upload',
  'monitor.settings.update': 'admin.activity.monitor_settings',
  'monitor.audit.analyze': 'admin.activity.analyze',
  'monitor.audit.handle': 'admin.activity.handle'
}

export function operationTitle(action: string) {
  if (Object.hasOwn(actionNames, action)) return $t(actionNames[action])
  const [prefix, resource, verb] = action.split('.')
  if (
    prefix !== 'permission' ||
    !Object.hasOwn(resourceLabels, resource) ||
    !Object.hasOwn(verbs, verb)
  )
    return action
  const key =
    verb === 'index' && ['settings', 'file-storages'].includes(resource)
      ? 'admin.activity.view'
      : verbs[verb]
  return $t(key, { resource: $t(resourceLabels[resource]) })
}
