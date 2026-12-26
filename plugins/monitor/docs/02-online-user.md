# 02 在线用户

[监控总览](01-overview.md) · [安全审计](05-security-audit.md)

页面展示当前有效的后台会话、最近观测和分钟趋势。启用账号在 `admin_sessions` 中至少有一条未过期的会话时，计为一个在线账号。多端登录按账号去重，展示最新的有效会话。该会话退出或过期后，仍有其他有效会话的账号继续计为在线。启用前须完成 Admin 的 `admin_sessions` 建表迁移。退出、改密、禁用和删除由 Admin 处理。

## 观测与统计

- 账号资料取自 `admin`，登录时间和登录 IP 取自该账号最新的有效会话。已记录的操作只在当前登录之后开始、且记录时间未超过统计时间时参与计算。请求开始时间用记录时间减去耗时和一秒安全边界估算。
- 最近观测取当前登录时间或符合条件的最新操作时间。相应的 `activity_source` 为 `login`、`operation` 或 `unknown`。距统计时刻不超过配置的活跃判定时间（默认 5 分钟）为 `active`，更早为 `idle`，缺少可靠登录时刻为 `unknown`。空闲率以全部有效会话为分母。
- 独立统计接口在数据库汇总有效会话和登录时间。操作日志只查询活跃判定时间内可能将较早登录账号转为 `active` 的记录。列表和总览最近项按账号取最新的有效操作。PostgreSQL 和 MySQL 在 SQL 内归约，详情只查询指定账号。
- 未筛选会话状态时，按关键词统计有效账号总数，计数跳过操作日志。按状态筛选时，计数和列表都按最近观测时间过滤。列表按最近观测时间倒序，同一时间按账号 ID 倒序，未知状态排在最后。部门搜索使用子查询。列表只为当前页加载部门、岗位和角色，总览只查询最近 8 条会话及其部门，人数统计覆盖全部有效会话。[会话查询](../models/session.go) · [在线用户 Handler](../handlers/session.go)

日志中间件覆盖部分后台路由，缺少请求令牌和精确开始时间。跨登录请求的归属依赖上述时间边界，未记录的请求无法被观测。设备、浏览器与监控页面访问时间暂无会话级来源。较久未观测的账号仍可能持有有效令牌。

## 分钟历史

`models.SampleOnline(ctx)` 在执行时读取全局有效会话，沿用当前统计的状态规则。采样时间统一使用 UTC，按分钟归槽，以 `sampled_at` 唯一键 upsert 到 `monitor_online_samples`。同一分钟重跑更新该行。表仅保存 `sampled_at`、`total`、`active`、`idle` 和 `unknown` 汇总，采样对 Admin 数据只读。[采样实现](../models/online_sample.go) · [采样表迁移](../database/migrations/2026_12_13_000106_create_monitor_online_samples.go)

独立统计返回最近 24 小时的 `history`，总览的在线用户摘要返回最近 1 小时。每条记录含 `sampled_at`、`total`、`active`、`idle` 和 `unknown`，按采样时间升序。空范围返回 `[]`，查询异常返回 `null`。缺失分钟保持空缺。

## 接口与权限

后台路径相对可配置的前缀，默认前缀为 `/admin`。三个接口均为只读，响应设置 `Cache-Control: no-store`。

| 路径 | 权限 | 行为 |
| --- | --- | --- |
| `GET /monitor/sessions` | `monitor.sessions.index` | 按用户名、部门或完整 IP 搜索，按观测状态筛选、分页。 |
| `GET /monitor/sessions/summary` | `monitor.sessions.summary` | 返回全部有效会话统计和 24 小时历史。 |
| `GET /monitor/sessions/{id}` | `monitor.sessions.show` | 按管理员 ID 读取当前有效会话。 |

统计接口的 `data` 和总览的 `data.sessions` 均以 `total` 表示去重后的在线账号数，以 `enabled_users` 表示全部启用账号数。

会话列表、统计和详情分别按路由授权，覆盖全部有效会话。列表支持按完整 IP 精确搜索。列表和总览只显示脱敏 IP，详情显示完整 IP。失效会话返回 404。筛选只影响列表。

列表接收 `keyword`、`state`、`current` 和 `size`。关键词最多 100 字，默认每页 20 条，最多 100 条。[在线用户页](../web/pages/online-user/index.vue)

跨账号强制下线、批量下线与会话续签暂未接入。
