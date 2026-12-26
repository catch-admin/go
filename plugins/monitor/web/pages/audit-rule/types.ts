import { $t } from '@/locales'
import type { Operations } from '../../types/api.generated'
import { levels, type AuditType, type Level } from '../security-audit/types'

export const url = '/monitor/audit-rules'
export const allActions = {
  value: '*',
  get label() {
    return $t('monitor.rules.allActions')
  }
}
export const results = {
  get all() {
    return $t('monitor.rules.allResults')
  },
  get success() {
    return $t('monitor.rules.success')
  },
  get failure() {
    return $t('monitor.rules.failure')
  },
  get denied() {
    return $t('monitor.rules.denied')
  }
}
export const groups = {
  get admin() {
    return $t('monitor.rules.admin')
  },
  get ip() {
    return $t('monitor.rules.ip')
  },
  get admin_ip() {
    return $t('monitor.rules.adminIp')
  }
}

type Rules = Operations['monitor.audit-rules.index']
export type RuleFilters = Rules['query'] & { source: string; enabled?: '0' | '1' }
type RuleChoices = {
  type: AuditType
  level: Level
  result: keyof typeof results | ''
  group_by: keyof typeof groups | ''
}
export type Rule = Rules['response']['data'][number] & RuleChoices
export type RuleEditor = Operations['monitor.audit-rules.show']['response']['data'] & RuleChoices
export type RuleMetadata = RuleEditor['policy']
export type RuleDraft = Omit<RuleEditor, 'policy' | 'id' | 'enabled' | 'critical_multiplier'>

type Options = Operations['monitor.audit-rules.options']['response']['data']
export type Option = Options['plugins'][number]
export type RuleOptions = Options & { template: RuleEditor }

export function operationScope(row: RuleDraft, plugins: Option[]) {
  const plugin = plugins.find((item) => item.value === row.plugin_id)
  if (!plugin) return
  const prefix = plugin.label + ' / '
  if (!row.action) return prefix + allActions.label
  for (const item of plugin.children || []) {
    if (item.value === row.action) return prefix + item.label
    const child = item.children?.find((c) => c.value === row.action)
    if (child) return prefix + item.label + ' / ' + child.label
  }
}

export function conditions(row: RuleDraft, plugins: Option[], multiplier?: number) {
  const level = levels[row.level]?.label
  if (row.type === 'new_ip') return $t('monitor.rules.newIp', { days: row.history_days, level })
  let group = groups.admin_ip
  let action = results.denied
  if (row.type === 'brute_force') {
    group = $t('monitor.rules.accountIp')
    action = $t('monitor.audit.loginFailed')
  } else if (row.type === 'operation') {
    const target =
      operationScope(row, plugins) ||
      row.action ||
      (row.plugin_id
        ? $t('monitor.rules.pluginActions', { plugin: row.plugin_id })
        : $t('monitor.rule.scope_required'))
    action = target + ' · ' + (row.result && results[row.result])
    if (row.threshold === 1) return $t('monitor.rules.single', { action, level })
    group = row.group_by && groups[row.group_by]
  }
  const upgrade =
    multiplier && row.level !== 'critical'
      ? $t('monitor.rules.upgrade', { value: row.threshold * multiplier })
      : ''
  return $t('monitor.rules.repeated', {
    group,
    minutes: row.window_minutes,
    action,
    threshold: row.threshold,
    level,
    upgrade
  }).trim()
}
