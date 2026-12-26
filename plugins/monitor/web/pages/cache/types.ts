import { $t } from '@/locales'
import type { Operations } from '../../types/api.generated'

export const cacheStates: Record<string, string> = {
  get connected() {
    return $t('monitor.cache.connected')
  },
  get partial() {
    return $t('monitor.cache.partial')
  },
  get unavailable() {
    return $t('monitor.cache.unavailable')
  },
  get unconfigured() {
    return $t('monitor.cache.unconfigured')
  },
  get local() {
    return $t('monitor.cache.local')
  },
  get disabled() {
    return $t('monitor.cache.disabled')
  },
  get unsupported() {
    return $t('monitor.cache.unsupported')
  }
}

export type CacheSummary = NonNullable<
  Operations['monitor.overview.show']['response']['data']['cache']
>
export type CacheSnapshot = Operations['monitor.cache.show']['response']['data']
