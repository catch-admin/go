# 安全审计

[插件总览](01-overview.md) · [在线用户](02-online-user.md) · [缓存监控](04-cache.md)

安全审计汇总已有登录日志和操作日志，生成可查询、处置的风险事件。事件和处置历史保存在 Monitor 自己的表中，源日志保持原样。

## 采集方式与故障隔离

Admin 负责写入登录日志和操作日志。Monitor 的自动扫描、手动补算和规则预览通过 Admin 模型的 [LoginLogsInRange](../../admin/models/login_log.go) 和 [OperationLogsInRange](../../admin/models/operation_log.go) 读取已落库的日志。前者按 `login_at`、后者按 `created_at` 查询，都包含起点、排除终点。Monitor 负责确定回看范围、匹配规则、聚合事件和去重。

命令 `monitor:audit:replay <from> <to>` 按指定区间补算。`from` 和 `to` 使用带时区的 RFC 3339，单次区间最多 7 天。命令将起止时间向外对齐到 UTC 五分钟边界，按 ID 分批读取两类日志。重跑时证据按唯一键去重。遇到延迟提交的日志，可扩大区间重跑。命令失败时会返回错误并保留已提交的事件，修复后可重跑。

为避免插件状态查询失败影响 Admin 的日志写入，Monitor 通过[调度任务](../schedule.go)每分钟调用 [Scan](../internal/audit/scan.go)，直接分析已落库的日志。多节点部署需要统一调度和共享锁存储，防重入锁有效期为五分钟。

`monitor.audit.scan` 每轮以启动时最近一个已结束的五分钟区间为截止点。每批最多推进 15 分钟，每轮最多执行 100 批。追平后立即结束，运行满 30 秒后停止启动新批次，整轮超时为 45 秒。首次默认补扫 24 小时，共 96 批，时间充足时一轮即可完成。

[扫描游标](../database/migrations/2026_12_13_000103_create_monitor_audit_cursors.go)用 `logs:pending` 保存首次起点，首批成功后转为 `logs`。每批登录和操作日志均分析成功后，按原游标更新 `processed_until` 和 `updated_at`。失败或暂停后从上次成功的位置继续。后续批次重读游标前五分钟，已追平时每轮也回看一次，重复证据按唯一键去重。更晚落库的日志可扩大范围手动补算。

页面提供手动分析近期日志的操作，默认覆盖 24 小时，调用 `POST /monitor/audit-analyses`，需要 `monitor.audit.analyze`。手动接口与命令共用 `audit.ReplayRange`，手动分析保持自动进度不变。

自动扫描和手动补算在读取源日志前，先校验当前启用的规则。类型、等级或匹配条件无效时，本轮分析停止，不写入事件和证据，自动扫描保留原进度。可按错误中的规则键定位并修复或停用该规则后重试。

## 规则配置与预览

从「安全审计 → 审计规则」进入隐藏页面 `/monitor/audit-rules`。规则名称按字面子串搜索，`%` 和 `_` 只匹配字符本身。内置规则可以调整等级及阈值、停用或恢复默认设置。恢复默认值后需保存。自定义规则可以新增、编辑、启停和删除。菜单和按钮沿用 Admin 角色授权。

| 类型 | 默认条件 | 默认等级 |
| --- | --- | --- |
| `brute_force` 频繁登录失败 | 同一账号和 IP 在固定 5 分钟内失败 5 次，达到所设次数的两倍升级为严重 | 高 |
| `new_ip` 新 IP 登录 | 前 30 天内有过成功登录，本次成功登录的 IP 未出现过。按账号、IP 和业务时区的自然日聚合。回看天数可选 1 至 365 天 | 中 |
| `access_denied` 频繁访问被拒绝 | 同一管理员和 IP 在固定 5 分钟内出现 5 次 HTTP 403 | 中 |
| `operation` 自定义操作 | 指定已启用插件的全部操作或一个命名操作。每次触发，或按管理员、IP、管理员和 IP 累计 | 保存时指定 |

固定周期可选 5、10、15、30、60 分钟，按 UTC 整点划分。扫描会补读较长周期的起点，计数跨越每批 500 条的边界。成功要求 HTTP 2xx 且业务码为 200。HTTP 403 单独归为拒绝，其余 HTTP 4xx、5xx 或明确的非 200 业务码归为失败。仅选择全部结果时才会计入无法判断成败的请求。

[操作选项](../handlers/audit_rule_options.go)和[规则校验](../handlers/requests/audit_rule.go)共用 Admin 的 [LogActionsByPlugin](../../admin/middleware/operation_log.go)。普通操作和强制记录的操作都按日志所属插件分组。路由提供方和日志所属插件都需启用。保存和预览使用相同的范围校验。

**规则可选但没有命中时，先检查源日志。** 例如，System 排除了某个普通操作后，该操作仍可用于配置规则，但排除期间没有写入 `admin_operation_logs` 的请求无法补算。匹配使用插件、操作、结果及分组字段，不读取请求参数，也无法判断业务数据是否实际变更。

配置时可按未保存的草稿预览近 1 小时、24 小时或 7 天。预览只读，显示扫描条数、匹配条数、预计事件、涉及的管理员数和最多五组脱敏样例。匹配条数包括尚未达到累计阈值的记录。预览不改变扫描进度或事件。

### 规则变更与补算

[规则表迁移](../database/migrations/2026_12_14_142315_create_monitor_audit_rules.go)创建三条内置规则。每条规则使用唯一的 `rule_key`，编辑和启停直接更新该行。删除自定义规则会保留已有事件、证据和处置记录。

每轮扫描或补算都使用[当前启用的规则](../models/audit_rule.go)，包括分析规则创建或修改前的日志。保存规则不会切断统计窗口，也不会重新扫描全部历史日志。需要按新条件分析更早的日志时，可手动补算对应时段。停用或删除的规则不参与分析。重新启用后，补算范围内的日志也会按当前条件匹配。

不同规则可命中同一条日志。同一规则已记录的证据按来源和来源 ID 去重，补算只追加新证据。按管理员聚合时事件不显示单一 IP，按 IP 聚合时不显示单一管理员，具体请求见关联证据。

登录校验失败、登录限流、内部错误和日志写入失败可能没有源日志。命令行写入、批量 SQL、静默模型写入、数据库外部修改和源日志的更新或删除没有可补算的事实。未知账号按应用密钥 HMAC-SHA256 分组，邮箱转小写；密钥轮换会改变后续分组，当前实现没有历史密钥版本选择。日志中的 IP 来源依赖宿主的可信代理配置。

新规则的低、中、高、严重等级分别记 25、55、80、95 分，事件保留最高分。固定时间桶会拆开跨边界的连续失败。迟到的成功登录也可能改变新 IP 判定；补算不会自动撤销既有事件，可通过忽略及备注记录复核结果。

## 存储与处置

事件、证据和处置记录分别由 [`monitor_audit_events`](../database/migrations/2026_12_13_000100_create_monitor_audit_events.go)、[`monitor_audit_evidence`](../database/migrations/2026_12_13_000101_create_monitor_audit_evidence.go) 和 [`monitor_audit_actions`](../database/migrations/2026_12_13_000102_create_monitor_audit_actions.go) 的独立迁移创建。事件编号为 `SE` 加 UUID；事件按分组摘要合并，证据以来源、来源 ID 和规则去重。事件关闭后释放当前分组键，新触发可创建新事件。当前没有事件硬删除入口，部署时应结合容量制定保留和归档策略。

| 状态 | 可执行动作 |
| --- | --- |
| `pending` 待处理 | 确认、处理、忽略 |
| `acknowledged` 已确认 | 处理、忽略 |
| `resolved` 已处理 / `ignored` 已忽略 | 重新打开 |

处理、忽略及重新打开要求备注，确认可留空；备注最多 500 字符。提交时核对事件版本和允许动作，在事务中更新状态并追加处置记录。版本冲突或相同分组已有未关闭事件时返回 409。风险升级到严重时，已确认事件回到待处理并追加系统动作。

## 页面与权限

页面位于 `/monitor/security-audit`。列表按最近触发时间倒序，支持关键词、等级、状态、类型、范围和时间筛选，关键词匹配事件编号及标题。列表与汇总展示脱敏用户名和 IP。审计列表、汇总与规则预览对 IPv4 隐去最后一段，对 IPv6 展示 `/48` 前缀。汇总包括未关闭事件、严重未关闭、今日新增、今日已处置、风险分布、近 24 小时高风险来源和最近高风险事件。自然日使用 `APP_TIMEZONE` 指定的业务时区。

监控总览和审计汇总共用[风险统计查询](../models/audit_summary.go)。一次查询按等级统计未关闭事件，按各组的最高分倒序排列。未关闭总数、严重未关闭数和最高风险等级均取自这组结果。没有未关闭事件时，最高等级为 `null`，各等级计数为 0。

汇总的 `scan` 包含 `status`（`pending` 待首轮、`paused` 已暂停、`ok` 已有进度、`unavailable` 进度暂不可用）、`processed_until` 和 `updated_at`（时间或 null）、`lag_seconds`（整数或 null）、`backlog`（布尔值，自动扫描开启且进度落后超过配置阈值时为 true，默认十分钟）。游标表缺失或查询失败时仅返回 `unavailable`，其余事件查询照常使用；进度时间表示成功处理的边界及最近成功更新时间，不表示任务一定仍在运行。

| 接口 | 权限 |
| --- | --- |
| `GET /monitor/audit-events` | `monitor.audit.index` |
| `GET /monitor/audit-events/summary` | `monitor.audit.summary` |
| `GET /monitor/audit-events/{no}` | `monitor.audit.show` |
| `POST /monitor/audit-events/{no}/actions` | `monitor.audit.handle` |
| `POST /monitor/audit-analyses` | `monitor.audit.analyze` |
| `GET /monitor/audit-rules` | `monitor.audit-rules.index` |
| `GET /monitor/audit-rules/options` | `monitor.audit-rules.options` |
| `GET /monitor/audit-rules/{id}` | `monitor.audit-rules.show` |
| `POST /monitor/audit-rules` | `monitor.audit-rules.store` |
| `PUT /monitor/audit-rules/{id}` | `monitor.audit-rules.update` |
| `DELETE /monitor/audit-rules/{id}` | `monitor.audit-rules.destroy` |
| `PUT /monitor/audit-rules/{id}/enabled` | `monitor.audit-rules.enable` |
| `POST /monitor/audit-rule-previews?hours=24` | `monitor.audit-rules.preview` |

`GET /monitor/audit-rules/options` 返回操作选项树 `data.plugins` 和操作日志开关 `data.operation_log_enabled`。

详情返回最近 20 条证据及处置历史，历史可用 `before_action_id` 续取。关联操作日志摘要随事件详情返回。关联登录日志限本人或超级管理员查看。越出范围时显示受限提示，源记录缺失时显示不可用提示。

`monitor.audit.index` 授予全系统事件摘要，建议仅分配给安全值班角色。事件详情包含 IP、内部账号及受限证据，应按同等敏感程度授权。审计查询和处置接口返回 `Cache-Control: no-store`。

## 分析与处置交互

[页面](../web/pages/security-audit/index.vue) 将读取、分析、处置分开。刷新拉取列表与摘要，点击分析按钮后，由服务端按监控配置确定时间范围，接口每分钟限两次。时间筛选按左闭右开区间查询。列表的 `from` 和 `to` 支持带时区的 RFC 3339 时间，也接受页面提交的 `YYYY-MM-DDTHH:mm`。服务端按业务时区解释页面时间，遇到夏令时跳过的分钟返回 422。分析按日志批量统计失败分组，重复分析按证据唯一键去重。

[处理器](../handlers/audit.go) 校验请求并获取当前管理员。[审计模型](../models/audit.go) 查询事件、证据和处置历史，按权限批量匹配关联日志，排除原始操作参数。提交处置时发送 `action`、`remark` 和 `version`。服务端校验状态转换后，按事件 ID 和提交的版本号更新状态。更新成功后，在同一事务内追加处置记录。前端遇到冲突后重新获取详情。登录与操作匹配见 [rules.go](../internal/audit/rules.go) 和 [operation.go](../internal/audit/operation.go)，持久化见 [ingest.go](../internal/audit/ingest.go)。
