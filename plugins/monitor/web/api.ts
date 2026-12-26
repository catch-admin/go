import { adminRequest } from '@/utils/http'
import { ApiStatus } from '@/utils/http/status'
import { isHttpError } from '@/utils/http/error'
import type { Operations } from './types/api.generated'
import type { SessionRow } from './pages/online-user/types'
import type { AuditOverview } from './pages/security-audit/types'
import type { ServerSummary } from './pages/server/types'

export type Overview = Operations['monitor.overview.show']['response']['data'] & {
  security?: AuditOverview | null
  server?: ServerSummary | null
  sessions?: { recent?: Array<{ state: SessionRow['state'] }> } | null
}

export function isAccessError(error: unknown) {
  return (
    isHttpError(error) &&
    [ApiStatus.unauthorized, ApiStatus.forbidden, ApiStatus.notFound].includes(error.code)
  )
}

export const defaultPageSize = 20

export function pageLoader<Row, Filters extends object>(url: string, onAccessError: () => void) {
  type Query = Filters & Api.Common.CommonSearchParams

  return async function fetchPage(
    params: Query,
    signal?: AbortSignal
  ): Promise<Api.Common.Page<Row>> {
    const page = await adminRequest.page<Row>({ url, params, signal }).catch((error) => {
      if (!signal?.aborted && isAccessError(error)) onAccessError()
      throw error
    })
    // 会话过期或事件处置可能使当前页消失，沿用同一请求的取消信号。
    const last = Math.ceil(page.total / page.size)
    if (!signal?.aborted && !page.data.length && last > 0 && last < params.current) {
      return fetchPage({ ...params, current: last }, signal)
    }
    return page
  }
}
