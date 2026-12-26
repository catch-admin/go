import { adminRequest } from '@/utils/http'
import type { SystemConfig } from '@/types/api/system'

export type { SystemConfig }

export const getSystemConfig = () =>
  adminRequest.get<SystemConfig>({ url: '/config', showErrorMessage: false })
