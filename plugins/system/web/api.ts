import { adminRequest as request } from '@/utils/http'
import type { Operations } from './types/api.generated'

type LogList = Operations['permission.operation-logs.index']
export type OperationLog = LogList['response']['data'][number]
export type OperationLogFilters = LogList['query'] & { scope?: 'self' | 'all' }

type LoginLogs = Operations['permission.login-logs.index']
type LoginLog = LoginLogs['response']['data'][number] & { status: 1 | 2 }
export type LoginLogFilters = LoginLogs['query'] & { status?: LoginLog['status'] }

type Plugin = Operations['permission.plugins.index']['response']['data'][number]
export type PluginInfo = Plugin & {
  restriction?: {
    code: 'setup' | 'permanent' | 'missing_dependencies' | 'active_dependents'
  } | null
}

export const getOperationLogs = (
  params: Api.Common.CommonSearchParams & OperationLogFilters,
  signal?: AbortSignal
) =>
  request.page<OperationLog>({
    url: '/operation-logs',
    params,
    signal
  })
export const getLoginLogs = (
  params: Api.Common.CommonSearchParams & LoginLogFilters,
  signal?: AbortSignal
) => request.page<LoginLog>({ url: '/login-logs', params, signal })

export const getPlugins = (signal?: AbortSignal) =>
  request.get<PluginInfo[]>({ url: '/plugins', signal })
export const setPluginEnabled = (id: string, enabled: boolean) => {
  const url = `/plugins/${encodeURIComponent(id)}/enabled`
  return enabled
    ? request.put<Operations['permission.plugins.enable']['response']['data']>({ url })
    : request.del<Operations['permission.plugins.disable']['response']['data']>({ url })
}

type CaptchaPreview = Operations['admin.captcha-preview']
type CaptchaInput = CaptchaPreview['body'] & {
  type: Api.Auth.CaptchaType
  font: 'sans' | 'hand' | 'bold'
  lines: ('slim' | 'sine' | 'hollow')[] | null
}

type LoginOptions = { login: { captcha_settings: CaptchaInput } }
type SettingUpdate = Operations['permission.settings.update']
type SettingInputs = LoginOptions & { [Op in SettingUpdate as Op['path']['group']]: Op['body'] }
type SettingResults = LoginOptions & {
  [Op in SettingUpdate as Op['path']['group']]: Op['response']['data']
}
export type SettingsResponse = Operations['permission.settings.index']['response']['data'] &
  LoginOptions
export type CaptchaSettings = SettingsResponse['login']['captcha_settings']
export type SystemSettings = Pick<SettingsResponse, keyof SettingInputs>

export const getSettings = (signal?: AbortSignal) =>
  request.get<SettingsResponse>({ url: '/settings', signal })

export const previewCaptcha = (data: CaptchaInput, signal: AbortSignal) =>
  request.post<CaptchaPreview['response']['data']>({
    url: '/settings/captcha/preview',
    data,
    signal,
    showErrorMessage: false
  })

export const updateSettings = <K extends keyof SettingInputs>(group: K, data: SettingInputs[K]) =>
  request.put<SettingResults[K]>({ url: `/settings/${group}`, data })

export type { DictOption, DictTagType } from './components/dictOptions'

type DictOptions = Operations['permission.dicts.options']
export const getDictOptions = (code: string, params?: DictOptions['query'], signal?: AbortSignal) =>
  request.get<DictOptions['response']['data']>({
    url: `/dict-options/${encodeURIComponent(code)}`,
    params,
    signal
  })

type DictStatus = 1 | 2
export type DictInput = Operations['permission.dicts.store']['body']
export type Dict = Operations['permission.dicts.index']['response']['data'][number] & {
  status: DictStatus
}
export type DictItemInput = Operations['permission.dict-items.store']['body'] & {
  dict_id?: never
}
export type DictItem = Operations['permission.dict-items.index']['response']['data'][number] & {
  status: DictStatus
}
export type DictFilters = Omit<Operations['permission.dicts.index']['query'], 'status'> & {
  status?: DictStatus
}
export type DictItemFilters = Omit<Operations['permission.dict-items.index']['query'], 'status'> & {
  status?: DictStatus
}

type UpdateDictInput = Operations['permission.dicts.update']['body'] & {
  code?: never
}
type UpdateDictItemInput = Operations['permission.dict-items.update']['body'] & {
  dict_id?: never
  value?: never
}

export const getDicts = (
  params: Api.Common.CommonSearchParams & DictFilters,
  signal?: AbortSignal
) => request.page<Dict>({ url: '/dicts', params, signal })
export const createDict = (data: DictInput) => request.post<Dict>({ url: '/dicts', data })
export const updateDict = (id: number, data: UpdateDictInput) =>
  request.put<Dict>({ url: `/dicts/${id}`, data })
export const setDictStatus = (id: number, status: DictStatus) =>
  request.put<void>({ url: `/dicts/${id}/status`, data: { status } })
export const deleteDict = (id: number) => request.del<void>({ url: `/dicts/${id}` })

export const getDictItems = (
  dictId: number,
  params: Api.Common.CommonSearchParams & DictItemFilters,
  signal?: AbortSignal
) =>
  request.page<DictItem>({
    url: `/dicts/${dictId}/items`,
    params,
    signal
  })
export const createDictItem = (dictId: number, data: DictItemInput) =>
  request.post<DictItem>({ url: `/dicts/${dictId}/items`, data })
export const updateDictItem = (dictId: number, id: number, data: UpdateDictItemInput) =>
  request.put<DictItem>({ url: `/dicts/${dictId}/items/${id}`, data })
export const setDictItemStatus = (dictId: number, id: number, status: DictStatus) =>
  request.put<void>({ url: `/dicts/${dictId}/items/${id}/status`, data: { status } })
export const deleteDictItem = (dictId: number, id: number) =>
  request.del<void>({ url: `/dicts/${dictId}/items/${id}` })

type Schedules = Operations['permission.schedules.index']
type ScheduleRuns = Operations['permission.schedule-runs.index']
type ScheduleState = { status: 1 | 2 }
type ScheduleBody = Operations['permission.schedules.store']['body']
export type ScheduleHandlers = Operations['permission.schedule-handlers.index']['response']['data']
export type Schedule = Schedules['response']['data'][number] & ScheduleState
// 编辑时省略 params 会清空已有参数，表单须显式提交。
export type ScheduleInput = ScheduleBody & Required<Pick<ScheduleBody, 'params'>>
export type ScheduleOptions = NonNullable<ScheduleInput['options']>
export type ScheduleFilters = Omit<Schedules['query'], 'status'> & Partial<ScheduleState>

export type ScheduleRun = ScheduleRuns['response']['data'][number] & {
  trigger: 'auto' | 'manual'
  status: 'running' | 'success' | 'failed'
}
export type ScheduleRunFilters = ScheduleRuns['query'] &
  Partial<Pick<ScheduleRun, 'trigger' | 'status'>>

export const getScheduleHandlers = (signal?: AbortSignal) =>
  request.get<ScheduleHandlers>({ url: '/schedule-handlers', signal })
export const getSchedules = (
  { status, ...filters }: Api.Common.CommonSearchParams & ScheduleFilters,
  signal?: AbortSignal
) => {
  const params = {
    ...filters,
    ...(status != null && { status: String(status) })
  } satisfies Schedules['query']
  return request.page<Schedule>({ url: '/schedules', params, signal })
}
export const createSchedule = (data: ScheduleBody) =>
  request.post<Operations['permission.schedules.store']['response']['data'] & ScheduleState>({
    url: '/schedules',
    data
  })
export const updateSchedule = (id: number, data: ScheduleInput) =>
  request.put<Operations['permission.schedules.update']['response']['data'] & ScheduleState>({
    url: `/schedules/${id}`,
    data: data satisfies Operations['permission.schedules.update']['body']
  })
export const setScheduleStatus = (id: number, status: Schedule['status']) =>
  request.put<Operations['permission.schedules.enable']['response']['data']>({
    url: `/schedules/${id}/status`,
    data: { status } satisfies Operations['permission.schedules.enable']['body']
  })
export const deleteSchedule = (id: number) =>
  request.del<Operations['permission.schedules.destroy']['response']['data']>({
    url: `/schedules/${id}`
  })
export const runSchedule = (id: number) =>
  request.post<Operations['permission.schedule-runs.store']['response']['data']>({
    url: `/schedules/${id}/runs`,
    showErrorMessage: false
  })
export const getScheduleRuns = (
  params: Api.Common.CommonSearchParams & ScheduleRunFilters,
  signal?: AbortSignal
) => request.page<ScheduleRun>({ url: '/schedule-runs', params, signal })
