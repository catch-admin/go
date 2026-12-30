# Monitor 系统监控

[插件入口](plugin.go) 通过 `operations()` 注册[接口契约](operations.go)，依赖已启用的 `admin ^1.0.0` 和 [`system ^1.0.0`](../system/README.md)。后台菜单、权限、[路由](routes/admin.go)、查询、监控页面和审计表都在插件目录内。项目已在 [插件清单](../plugins.go) 注册入口。前端沿用已有登录态、布局、路由发现和 HTTP 客户端。

## 页面

| 技术实现文档 | 后台路径 | 数据及限制 |
| --- | --- | --- |
| [监控总览](docs/01-overview.md) | `/monitor/overview` | 展示即时状态、近一小时采样、审计进度和登录趋势 |
| [在线用户](docs/02-online-user.md) | `/monitor/online-user` | 根据有效凭证、登录和已记录的操作估算最近活动。会话统计包含人数历史 |
| [服务器监控](docs/03-server.md) | `/monitor/server` | 当前 HTTP 进程的实例快照、分钟趋势和告警时段。macOS 可用内存为估算值 |
| [缓存监控](docs/04-cache.md) | `/monitor/cache` | 按驱动展示连接、指标趋势和异常时段。数据库缓存仅统计有效键 |
| [队列监控](docs/07-queue.md) | `/monitor/queue` | 展示数据库和 Redis 队列的积压、执行趋势、自动重试统计、Worker 心跳和失败详情。使用 `memory` 或 `discard` 缓存时，只能查看默认队列的实时数据和已保留的失败记录 |
| [安全审计](docs/05-security-audit.md) | `/monitor/security-audit` | 保留事件、证据和处置记录。[自动扫描](internal/audit/scan.go)按批次保存进度，失败后从已保存的进度继续。[手动分析](handlers/audit.go)每次按当前时间和配置的分析时长重新计算区间 |
| [审计规则](docs/05-security-audit.md#规则配置与预览) | `/monitor/audit-rules` | 从安全审计中心进入，管理内置规则、添加操作规则、预览历史命中 |

## 监控配置

登录趋势、审计自然日、页面显示与每日清理时间使用 [Core 的业务时区](https://github.com/catch-admin/go-core/blob/main/docs/01-architecture.md)，由 `APP_TIMEZONE` 配置，默认 `Asia/Shanghai`。前端从 `GET /admin/config` 读取 `timezone`。使用夏令时的地区宜避开跳过或重复的时段设置清理时间。

启用插件后，拥有系统配置查看权限的管理员可在「系统管理 → 系统配置 → 监控配置」打开[插件配置页](web/pages/setting/index.vue)。插件清单注册 `/plugins/monitor/setting` 组件，停用后隐藏入口。读取与保存使用 `GET /admin/monitor/settings` 和 `PUT /admin/monitor/settings`，分别需要 `monitor.settings.show` 和 `monitor.settings.update`。在角色授权树的「系统管理 → 系统配置」下勾选「查看监控配置」和「更新监控配置」。保存时提交完整配置，校验失败返回 422。设置保存在 Admin 的 `monitor` 组。即使关闭普通操作日志，配置变更也会记录操作和结果，省略请求参数。

手动分析、处理审计事件以及新增、编辑、删除、启停规则使用 Admin 的操作日志策略，遵守记录开关、请求方法和排除动作等设置。查询和规则预览不写入操作日志。

| 设置 | 默认行为 |
| --- | --- |
| 在线判定及趋势 | 最近 5 分钟登录或有已记录操作视为活跃。按账号去重，显示最近一次有效登录。在线、服务器、缓存分钟采样分别开启，超过 3 分钟提示延迟。关闭采样仍可查询实时数据。 |
| 服务器告警 | CPU 使用率 75% 警告、90% 严重，内存 80% 和 95%，根磁盘 80% 和 90%。每项严重阈值须高于警告阈值。 |
| 缓存诊断 | 缓存探测超时 1000 毫秒。Redis 累计查找至少 100 次后，命中率低于 60% 时提示。 |
| 安全审计 | 自动扫描开启，落后超过 10 分钟提示积压。首次扫描与手动分析默认均覆盖最近 24 小时，可分别设为 1 至 168 小时。暂停自动扫描保留进度，仍可手动分析。 |
| 数据保留 | 默认每天 03:00 清理超过 30 天的采样记录，可关闭。已关闭事件和证据明细均为 0，默认永久保留。 |

[审计清理](models/audit_retention.go)只处理已解决或已忽略的事件，以最后更新和最后触发时间中较晚者为准。待处理、已确认、仍在补扫范围内的事件和扫描进度始终保留。

- `event_days` 设为 0 时永久保留事件。设为 8 至 3650 天时，到期删除事件及其全部证据和处置记录。
- `evidence_days` 可设为 0 至 3650 天。0 表示不单独清理证据明细。设为正数时，到期清空证据的 `payload` 和 `ip`，保留去重键、事件摘要及处置记录。启用事件清理时，证据明细保留天数[不能超过事件保留天数](handlers/requests/setting.go)。超出时页面会阻止提交，直接调用保存接口会返回 422。

启用或缩短保留期前，页面会提示确认清理范围。已删除的数据无法恢复。

Monitor 启用期间，[System 的 `system.logs.prune`](../system/commands/prune_logs.go) 会通过 [`PruningLogs` 事件](models/audit_retention.go)保护在线活跃判定、七天登录趋势、自动补扫、手动分析以及已启用新 IP 规则所需的历史。积压时实际保留期可能超过日志配置值。停用 Monitor 后，此保护随插件停用。再次启用时只能补扫仍保留的日志。

## 列表分页

[审计事件](handlers/audit.go)、[审计规则](handlers/audit_rule.go)、[失败任务](handlers/queue.go)和[在线用户](handlers/session.go)共用 [PageQuery](handlers/requests/page.go)。Handler 用 `r.Query[T]()` 读取参数，调用 `Check` 校验。页码和条数按字符串接收，校验后通过 `api.PageParams` 生成 `f.Page`。

审计事件和规则用 `Scope(f.Apply)` 筛选。[在线用户](models/session.go)先按关键词筛选账号，汇总最近活动时间后再按状态筛选。失败任务只需要分页。各列表都在数据库中分页，总数取筛选后的记录数。

`current` 和 `size` 省略或为 0 时分别取第 1 页和每页 20 条。`current` 范围为 0 至 `math.MaxInt32`，`size` 范围为 0 至 100。同一参数重复传值时，校验与分页均使用框架绑定的最后一个值。

[monitorerr](monitorerr/) 定义业务错误和校验键，[语言文件](lang/) 提供中英文提示。字数和天数限制由校验规则填入 `:max` 和 `:min`。

[请求校验](handlers/requests)失败时返回 HTTP 422。`msg` 展示第一条提示，`data` 按字段列出错误。页码和每页数量的格式错误、超出范围、无效的启用状态都会返回对应字段的提示。

## 安装与启用

首次执行 `laravel catch:install` 自动启用系统监控。已有项目手动接入时按以下步骤操作。

1. 使用带有 [Ticks 和 ScheduledCalls](https://github.com/catch-admin/go-core/blob/main/docs/02-plugins.md#定时任务) 的 Core。在项目根目录查看 `go run . migrate:status`，确认待执行项后用 `go run . migrate` 应用迁移。[迁移清单](database/migrations/migrations.go)包含规则、事件、证据、处置、扫描进度及三张采样表。
2. 在「系统管理 → 插件管理」启用「系统监控」，或执行 `go run . catch:plugin:enable monitor`。已有安装可用 `go run . permission:sync:menus` 补齐新增菜单。角色授权后，刷新登录用户信息。队列监控复用框架已有队列和缓存，升级时需重启旧 Worker。
3. [前端加载器](../../frontend/src/router/core/ComponentLoader.ts) 扫描 `plugins/*/web/pages`。已运行的 Vite 若仍显示「组件未找到」，在开发终端按 `r` 和回车重新扫描。部署时将插件页面随前端资源一起发布。
4. 发布后重启运行旧代码的 HTTP 服务并接通下方调度。进入「安全审计」查看自动扫描进度。需要立即分析时，可手动分析近期日志。补算可用 `go run . monitor:audit:replay <from> <to>`，时间使用带时区的 RFC 3339，单次最多 7 天。

## 暂停扫描、停用或移除

| 目的 | 操作 | 影响 |
| --- | --- | --- |
| 暂停自动审计 | 在「监控配置」中关闭自动扫描 | 保留扫描进度，仍可手动分析。Monitor 继续保护补扫所需的源日志 |
| 停用整个插件 | 在项目根目录执行 `go run . catch:plugin:disable monitor` | 监控接口返回 404，采样和自动扫描停止。System 按配置清理源日志。插件表、规则和历史处置记录保留 |
| 构建不含 Monitor 的应用 | 停用后按下方步骤移除源码并重新构建 | Admin 和 System 可继续运行，工作台省略系统状态和安全提醒 |

如果之后还要补扫，停用前先核对 System 的登录日志和操作日志保留天数。重新启用只能分析仍保留的日志。

从已有项目移除 Monitor 时，在应用根目录操作。

1. 检查其他插件的 `Manifest.Requires`、`Manifest.Dependencies.Plugins` 和自定义代码对 Monitor 的引用。处理依赖后，在原应用中停用 Monitor。
2. 从[插件清单](../plugins.go)移除 `"plugins/monitor"` 导入和 `monitor.Entry()`，将 `plugins/monitor/` 移出项目。移除源码会保留数据库中的历史数据。
3. 运行 `go -C plugins build ./...` 检查剩余插件。用 `go build -o app .` 构建应用，用 `pnpm --dir frontend run build` 构建后台。部署新二进制和前端资源，重启使用旧代码的常驻进程。
4. 重新登录后台，确认[工作台](../admin/README.md#工作台的可选组件)正常显示待办和消息，浏览器未请求监控接口（默认前缀 `/admin/monitor/`）。

## 工作台组件

[工作台清单](web/dashboard.ts)向 Admin 注册两个独立组件。当前账号有对应权限时才加载组件并请求数据。

| 组件 | 所需权限 | 用途 |
| --- | --- | --- |
| `system-status.vue` | `monitor.overview.show` | 展示系统状态和资源趋势 |
| `audit-events.vue` | `monitor.audit.index` | 展示安全提醒。查看详情还需 `monitor.audit.show`，补查风险分布还需 `monitor.audit.summary` |

[安全提醒](web/dashboard/audit-events.vue)负责查询事件和打开详情，通过 `summary` 事件向工作台上报加载状态、事件总数、是否有严重事件和风险提示。

## 采集与调度

[任务声明](plugin.go)和[调度实现](schedule.go)均在本插件内。服务进程自行运行 Tick。计划任务由宿主已有的 Laravel 调度器统一驱动，本地开发可在项目根目录运行 `go run . schedule:work`，生产环境每分钟调用一次已构建应用的 `schedule:run`。已有统一调度时复用该入口。多节点需共享同一数据库或 Redis 锁存储和前缀。

| 任务 | 执行时间 | 写入范围 |
| --- | --- | --- |
| `monitor.server.sample` | HTTP 进程启动时、每轮结束一分钟后 | `monitor_server_samples`，按进程实例和分钟去重 |
| `monitor.cache.sample` | 每分钟 | `monitor_cache_samples`，保存驱动、状态和可用指标 |
| `monitor.queue.worker` | Worker 启动、每 15 秒和正常退出时 | 共享缓存中的心跳、队列名和按分钟汇总的执行数据 |
| `monitor.queue.sample` | 每分钟 | 将等待任务总数写入共享缓存。队列进入空闲时记录零值并设置 24 小时[空闲标记](internal/queue/snapshot.go)。持续空闲时跳过重复零值，标记过期后再次记录 |
| `monitor.online.sample` | 每分钟 | `monitor_online_samples`，只保存人数 |
| `monitor.audit.scan` | 每分钟 | `monitor_audit_cursors` 及已有审计表，首次默认从近 24 小时起点分批追赶 |
| `monitor.history.prune` | 每分钟核对清理时间，默认每日 03:00 | 按配置分批处理过期采样和已关闭事件，每批最多 500 条采样或 100 个事件 |

队列趋势和 Worker 心跳依赖共享缓存。HTTP 服务、Worker 和调度器需使用相同的缓存存储和 `CACHE_PREFIX`，可选择 `CACHE_STORE=database` 或 `redis`。

每轮业务执行使用 45 秒超时。五项计划任务启用单节点执行和五分钟防重入锁。停用时跳过后续业务回调，重新启用后自动扫描从原进度继续，采样空档保留。调度器或锁存储故障时应查看调度日志。

刷新服务器、缓存或队列监控页面时，接口会读取实时快照和已有历史，不会补写历史采样。所选时段内没有历史数据时，趋势区域显示空态，仍可查看实时数据。队列缺少积压采样时，只要 Worker 上报了执行数据，页面仍会显示执行趋势。

## 数据边界

Admin 的账号、凭证、登录日志和操作日志均用作只读数据源。在线、服务器、缓存采样和审计记录写入 Monitor 自有表，配置复用 Admin 设置存储。队列趋势从共享缓存读取近 24 小时的数据，失败任务页面只读框架保留的失败记录。总览提供六个模块的摘要。在线用户接口按账号统计有效登录，依赖 Admin 的 `admin_sessions` 表。服务器详情和 Worker 列表包含主机标识。启用时请核对这些页面及接口的角色授权。会话撤销、设备心跳、精确权限变更、业务缓存失效和全局任务计数仍需对应模块提供接口。
