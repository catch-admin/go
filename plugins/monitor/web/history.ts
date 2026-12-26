import { computed } from 'vue'
import type { Operations } from './types/api.generated'

export const alerts: Record<string, string> = {
  warning: 'monitor.alert.warning',
  critical: 'monitor.alert.critical',
  partial: 'monitor.alert.partial',
  unavailable: 'monitor.alert.unavailable',
  unconfigured: 'monitor.alert.unconfigured'
}

type Sessions = Operations['monitor.sessions.summary']['response']['data']
type Server = Operations['monitor.server.show']['response']['data']
type Cache = Operations['monitor.cache.show']['response']['data']

export type Sampling = Pick<Sessions, 'sampling_enabled' | 'delay_minutes'> & {
  history: HistorySample[] | null
}

export function isSampleDelayed(asOf: string, lastAt: string | null | undefined, minutes: number) {
  return !!lastAt && Date.parse(asOf) - Date.parse(lastAt) > minutes * 60_000
}

export function useSampleHistory(props: { asOf: string; sampling?: Sampling | null }) {
  const samples = computed(() => props.sampling?.history ?? null)
  const latest = computed(() => samples.value?.at(-1)?.sampled_at)
  const delayed = computed(
    () =>
      props.sampling?.sampling_enabled === true &&
      isSampleDelayed(props.asOf, latest.value, props.sampling.delay_minutes)
  )
  return { samples, latest, delayed }
}

type SessionSample = NonNullable<Sessions['history']>[number]
type ServerSample = NonNullable<Server['history']>[number]
type CacheSample = NonNullable<Cache['history']>[number]

export type HistorySample = Pick<SessionSample, 'sampled_at'> &
  Partial<SessionSample & ServerSample & CacheSample>
