import type { Operations } from '../../types/api.generated'

export type QueueSnapshot = Operations['monitor.queues.show']['response']['data']
export type QueueRow = QueueSnapshot['queues'][number] & {
  status: 'ok' | 'unavailable' | 'unsupported'
}
export type Worker = QueueSnapshot['workers'][number]
export type QueuePoint = QueueSnapshot['history'][number]
type FailedJobs = Operations['monitor.failed-jobs.index']
export type FailedJob = FailedJobs['response']['data'][number]
export type FailedJobQuery = FailedJobs['query']
