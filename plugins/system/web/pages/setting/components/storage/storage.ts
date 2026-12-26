import { $t, formatMenuTitle } from '@/locales'
import { adminRequest as request } from '@/utils/http'
import type { Operations } from '../../../../types/api.generated'

type Providers = Operations['permission.file-storage-providers.index']['response']['data']
type Storages = Operations['permission.file-storages.index']['response']['data']
type Check = Operations['permission.file-storage-checks.store']
type Complete = Operations['permission.file-storage-checks.complete']
type Store = Operations['permission.file-storages.store']
type Update = Operations['permission.file-storages.update']
type SetDefault = Operations['permission.file-storages.default']
type SetStatus = Operations['permission.file-storages.status']
export type Provider = Providers[number]

export function providerFields(code: string) {
  switch (code) {
    case 'cos':
      return {
        bucketLabel: $t('system.storage.cos_bucket'),
        example: 'media-assets-1300000002',
        credentials: ['SecretId', 'SecretKey']
      }
    case 'kodo':
      return {
        bucketLabel: $t('system.storage.space'),
        example: 'studio-media-01',
        credentials: ['AccessKey', 'SecretKey']
      }
    default:
      return {
        bucketLabel: $t('system.storage.bucket'),
        example: 'media-assets-01',
        credentials: ['AccessKey ID', 'AccessKey Secret']
      }
  }
}

export type Action = 'create' | 'edit' | 'check' | 'enable' | 'disable'
export type StorageRow = Omit<Storages[number], 'check_result' | 'status' | 'has_credentials'> & {
  bucket: string
  region: string
}

export function providerLabel(code: string, providers: Provider[]) {
  if (code === 'local') return $t('system.navigation.local')
  return formatMenuTitle(providers.find((p) => p.code === code)?.name ?? code)
}

export function regionLabel(row: StorageRow, providers: Provider[]) {
  if (row.provider === 'local') return $t('system.storage.current_server')
  const provider = providers.find((p) => p.code === row.provider)
  return formatMenuTitle(provider?.regions.find((r) => r.code === row.region)?.name ?? row.region)
}

export function bucketError(draft: StorageRow, rows: StorageRow[]) {
  if (draft.provider === 'local') return ''
  if (!/^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/.test(draft.bucket))
    return $t('system.storage.bucket_format')
  if (draft.provider === 'cos' && !/-\d+$/.test(draft.bucket))
    return $t('system.storage.bucket_appid')
  if (
    rows.some(
      (row) =>
        row.id !== draft.id &&
        row.provider === draft.provider &&
        row.bucket === draft.bucket &&
        row.region === draft.region
    )
  )
    return $t('system.storage.bucket_exists')
  return ''
}

export async function getStorageSettings(signal: AbortSignal) {
  const [rows, providers] = await Promise.all([
    request.get<Storages>({ url: '/file-storages', signal }),
    request.get<Providers>({ url: '/file-storage-providers', signal })
  ])
  return {
    rows: rows.map((row) => ({ ...row, bucket: row.bucket ?? '', region: row.region ?? '' })),
    providers: providers.filter((p) => p.code === 'local' || p.regions.length)
  }
}

export function setDefault(row: StorageRow, current: StorageRow) {
  return request.put<SetDefault['response']['data']>({
    url: `/file-storages/${row.id}/default`,
    data: {
      version: row.version,
      default_id: current.id,
      default_version: current.version
    } satisfies SetDefault['body']
  })
}

export function saveStorage(
  action: Exclude<Action, 'check'>,
  row: StorageRow,
  checkId: Check['response']['data']['check_id']
) {
  const data = { version: row.version, check_id: checkId } satisfies Store['body'] & Update['body']
  if (action === 'create')
    return request.post<Store['response']['data']>({ url: '/file-storages', data })
  const url = '/file-storages/' + row.id
  if (action === 'edit') return request.put<Update['response']['data']>({ url, data })
  return request.put<SetStatus['response']['data']>({
    url: url + '/status',
    data: { ...data, enabled: action === 'enable' } satisfies SetStatus['body']
  })
}

export const checkErrors: Record<string, string> = {
  get write_failed() {
    return $t('system.storage.write_error')
  },
  get read_failed() {
    return $t('system.storage.read_error')
  },
  get sign_failed() {
    return $t('system.storage.sign_error')
  },
  get direct_failed() {
    return $t('system.storage.direct_error')
  },
  get copy_failed() {
    return $t('system.storage.copy_error')
  },
  get cleanup_failed() {
    return $t('system.storage.cleanup_error')
  }
}

export async function checkStorage(
  action: Exclude<Action, 'disable'>,
  draft: StorageRow,
  credentials?: Required<Pick<Check['body'], 'access_key' | 'secret'>>
) {
  const { id, version, name, provider, region, bucket, is_public, direct } = draft
  const data = {
    action,
    id,
    version,
    ...(action === 'create' && { provider }),
    ...(action === 'create' && provider !== 'local' && { region, bucket }),
    ...((action === 'create' || action === 'edit') && {
      name,
      ...((action === 'create' || provider !== 'local') && { is_public }),
      ...(provider !== 'local' && { direct, ...credentials })
    })
  } satisfies Check['body']
  const check = await request.post<Check['response']['data']>({
    url: '/file-storage-checks',
    data,
    timeout: 35000
  })
  if (!check.upload) return check
  const { url, headers, sample } = check.upload
  const signed = new Headers()
  for (const [key, values] of Object.entries(headers)) {
    for (const value of values) signed.append(key, value)
  }
  // A signed PUT must never carry admin credentials. Confirm even after a CORS error for cleanup.
  const uploaded = await fetch(url, {
    method: 'PUT',
    body: new TextEncoder().encode(sample),
    headers: signed,
    credentials: 'omit',
    redirect: 'error',
    referrerPolicy: 'no-referrer',
    signal: AbortSignal.timeout(25000)
  }).then(
    (response) => response.ok,
    () => false
  )
  return request.put<Complete['response']['data']>({
    url: `/file-storage-checks/${check.check_id}/completion`,
    data: { uploaded } satisfies Complete['body'],
    timeout: 35000
  })
}
