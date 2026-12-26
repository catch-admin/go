# 04 缓存监控

[监控总览](01-overview.md)

缓存监控是只读页面。它从应用当前生效的 `config.From(ctx).Cache` 识别驱动，显示连接状态、采样时间、指标范围和诊断。项目配置样例使用数据库缓存，缓存值表和锁表由宿主迁移创建。Redis 指标取决于部署配置。[配置样例](../../../.env.example) · [宿主缓存迁移](../../../database/migrations/0001_01_01_000002_create_cache_table.go)

## 入口与刷新

- 后台菜单为 `MonitorCache`，路径为 `/monitor/cache`，组件为 `/plugins/monitor/cache`。读接口为 `GET /monitor/cache`，路径相对于后台前缀，默认完整地址为 `/admin/monitor/cache`。
- 路由使用 Admin 的认证和命名权限检查，权限键为 `monitor.cache.show`。接口无请求参数，由 `Cache.Show` 返回快照和 `history` 并设置 `Cache-Control: no-store`。认证失败、权限不足、插件停用分别沿用 401、403、404。
- 页面进入时读取快照，点击刷新重新探测，离开页面时可取消请求。连接或指标故障作为快照中的状态返回，前端用采样时间表示数据的新旧，数据库驱动展示有效键数，Redis 驱动按实际采集能力展示指标，缺失值显示「—」。请求失败时有上次响应则保留旧数据，401、403 和 404 清空快照。
- 后端每次调用 `internal/cache.Read` 都按配置设置探测超时，`probe_timeout_ms` 默认为 1000。数据库或 Redis 探测失败按状态和原因返回 HTTP 200，外层请求取消时读取函数返回上下文错误。页面和总览使用同一读取逻辑，每次独立探测。

[插件清单](../plugin.go) · [后端路由](../routes/admin.go) · [缓存 Handler](../handlers/cache.go) · [Vue 页面](../web/pages/cache/index.vue)

## 数据来源与范围

| 驱动 | 当前实现 | 状态 |
| --- | --- | --- |
| `database` | 按缓存配置选择数据库连接和值表，用只读查询验证表可用性，再计数。条件是 `expiration >` 当前时间。配置前缀时按转义后的前缀匹配，有效键范围为 `prefix`，空前缀为 `table`。空表的计数为 0，锁表独立。 | `connected` 表示查询成功，表可用而计数失败为 `partial`。缺连接配置或表名为 `unconfigured`，表查询失败为 `unavailable`。 |
| `redis` | 使用 `cfg.Cache.RedisConnection` 对应的现有 Redis 连接池，先 `PING`。单机再顺序读取 `INFO stats`、`INFO memory`、`INFO clients` 和 `DBSIZE`。集群只采集连接探测结果。 | 单机为 `connected` 或 `partial`。集群探测成功为 `partial`，并记录 `cluster_scope`。连接失败为 `unavailable`，配置缺失或无效为 `unconfigured`。 |
| `memory` | 报告当前进程使用内存缓存，键数、空间占用和命中率均为空。 | `local` |
| `failover` | 返回配置中的 `failover_stores`，页面展示回退顺序。各后端的运行状态和合并指标暂未采集。 | `partial` |
| `discard` | 报告缓存关闭。 | `disabled` |
| 其他驱动 | 返回配置中的驱动名。 | `unsupported` |

`address_configured` 表示配置中存在数据库连接 URL、写连接 URL、Redis URL 或集群节点配置中的适用项，连通性另看 `status`。配置详情只提供驱动、地址配置标记、缓存前缀 `prefix`、Redis 逻辑库编号 `db`、探测预算和回退顺序。当 Redis URL 提供库编号时使用 URL 的生效值，其余单机场景使用连接配置的 DB。集群或无法解析时 `db` 为空。

[采样实现](../internal/cache/snapshot.go) · [数据库查询](../models/cache.go)

### Redis 字段

| 字段 | 口径 |
| --- | --- |
| `hit_rate` | `100 × keyspace_hits / (keyspace_hits + keyspace_misses)`，分母是 Redis 实例的累计查找量。保留一位小数。缺失任一计数或查找量为 0 时为空。 |
| `key_count` | `DBSIZE` 返回当前逻辑库的键数，`key_scope=db`，包含其他前缀的键。 |
| `used_memory_bytes` | `used_memory`，Redis 实例占用的字节数。 |
| `ops_per_second` | `instantaneous_ops_per_sec`，Redis 实例即时吞吐。 |
| `connected_clients` | `connected_clients`，Redis 实例的客户端连接数。 |

已连接时，单条指标命令失败或读取到无效字段会返回 `partial` 并保留其余可用值。查找次数与命中率阈值可配置。默认累计至少查找 100 次且命中率低于 60% 时提示检查过期策略，查找少于 100 次时提示继续观察。`issues` 中的 `config_missing`、`connection_failed`、`timeout`、`metrics_denied`、`invalid_metric` 和 `cluster_scope` 是受控原因。其中 `metrics_denied` 表示指标命令失败且探测期限尚未耗尽。

## 接口字段

`GET /monitor/cache` 返回 `{code, msg, data}`。成功时 `code=200`、`msg="ok"`。`sampled_at` 为探测结束时的 UTC 时间。指标未知为 JSON `null`，已知没有键则为数字 0。

| 字段组 | 字段 |
| --- | --- |
| 采样与配置 | `sampled_at`、`store`、`status`、`address_configured`、`prefix`、`db`、`probe_timeout_ms`，配置了故障切换时可含 `failover_stores`。 |
| 指标 | `hit_rate`、`key_count`、`key_scope`、`used_memory_bytes`、`ops_per_second`、`connected_clients`。无法确定范围时 `key_scope` 为空字符串。 |
| 诊断 | `issues` 为原因代码数组，`diagnosis` 为主要提示，`diagnostics` 为附加观测。 |

以配置样例中的数据库驱动为例，若表可用并且没有有效键，`status` 为 `connected`、`key_count` 为 `0`。`hit_rate`、`used_memory_bytes`、`ops_per_second`、`connected_clients` 均为 `null`。

## 缓存历史

[定时采样](../schedule.go)每分钟调用一次 `cache.Read`，按 UTC 分钟更新 `monitor_cache_samples`。保存采样时间、驱动、状态、键数、命中率、内存字节数、每秒操作数、连接客户端数。无来源的指标为 `null`。调度锁存储本身不可用时可能缺测，此时按调度日志排查。

接口的 `history` 只返回同一驱动最近 24 小时的记录。总览 `cacheSummary` 返回近一小时历史以及 `sampled_at`、`store`、`status`、`address_configured`、`db`、`hit_rate`、`key_count`、`diagnosis`。同一驱动切换连接或前缀后，历史仍会包含切换前的样本。

页面支持一小时与 24 小时切换，异常记录按状态和连续分钟合并。空数组代表暂无采样，历史读取失败时单独提示并保留实时状态。过期数据按[统一保留规则](../README.md#采集与调度)清理。

## 当前边界

缓存监控只提供读取接口。缓存值、原始键名、连接凭据、热点键、慢查询和集群汇总均未采集。
