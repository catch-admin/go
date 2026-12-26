# 07 队列监控

「系统监控 → 队列监控」位于 [`/monitor/queue`](../web/pages/queue/index.vue)。进入或刷新页面会读取当前队列、最近的 Worker 心跳和近 24 小时的分钟数据。进入「失败任务」时才加载失败记录。

## 运行条件

项目使用 `go.laravel.com v0.5.0`。复用宿主已有的[队列表](../../../database/migrations/0001_01_01_000003_create_jobs_table.go)与[缓存](../../../database/migrations/0001_01_01_000002_create_cache_table.go)，无需新增监控表或修改业务 Job。

1. 按[安装说明](../README.md#安装与启用)启用 Monitor。已启用的项目运行 `go run . permission:sync:menus`，按角色授予下表权限并刷新后台。发布前端资源，重启 HTTP 和已有 Worker。
2. 确认 Web、Worker、调度器使用相同的数据库、缓存存储和 `CACHE_PREFIX`。推荐 `CACHE_STORE=database` 或 `redis`。使用 `memory` 或 `discard` 时，页面仍可读取默认队列和失败表。跨进程心跳和趋势不可用。
3. 现有 `queue:work` 进程自动上报心跳和执行统计。运行 `go run . schedule:list` 确认已注册 `monitor.queue.sample`。每分钟由现有调度器采样积压，本地可用 `go run . schedule:work`。调度器会运行所有到期的任务。

| [接口](../routes/admin.go)（默认后台前缀） | 权限 | 用途 |
| --- | --- | --- |
| `GET /admin/monitor/queues` | `monitor.queues.show` | 读取队列、Worker 和趋势 |
| `GET /admin/monitor/failed-jobs?current=1&size=20` | `monitor.failed-jobs.index` | 失败记录分页，包含脱敏后的详情 |

## 队列和缓存独立配置

[配置样例](../../../.env.example)使用数据库队列和数据库缓存。将 `CACHE_STORE` 改为 `redis` 只改变缓存后端，`QUEUE_CONNECTION` 决定默认队列连接。`QUEUE_CONNECTION=redis` 可配合数据库缓存使用。两种队列的最终失败记录默认都保存在 SQL 数据库的 `failed_jobs` 表。

[Redis 队列](https://laravel.com/go/docs/queues#redis)默认使用 `default` 连接，[Redis 缓存](https://laravel.com/go/docs/cache#the-redis-store)默认使用 `cache` 连接。单机 Redis 可分别设 `REDIS_DB=0` 和 `REDIS_CACHE_DB=1`。此时 [`REDIS_URL`](https://laravel.com/go/docs/redis#configuration) 需省略库号，避免清理缓存时同时清掉队列。

## 指标口径

[实时快照](../internal/queue/snapshot.go)按连接和队列名调用框架的 [`Sizes`](https://laravel.com/go/docs/queues#counting-jobs)。始终检查默认队列，并保留最近 24 小时内 Worker 监听过的队列名。自定义队列首次上报前无法自动发现。由框架的 Sizer 接口判断驱动是否支持计数。SQS 和 Laravel Cloud 返回近似数量，驱动未提供最早等待时间时该字段为空。读取失败的队列单独标记，实时合计只包括可用队列，分钟积压采样需所有目标可读。

| 指标 | 来源和含义 |
| --- | --- |
| 等待中、积压 | `Pending`，当前可领取的任务数，含租约已过期的任务。最早任务的创建时间来自 `OldestPending`，包含延迟阶段 |
| 运行中 | `Reserved`，已被领取且租约有效。Worker 意外退出后可能会短暂保留 |
| 延迟中 | `Delayed`，尚未到执行时间，含重试退避 |
| Worker 在线数 | 最近 60 秒内上报过心跳的进程数。心跳显示主机、PID、监听连接和队列 |
| 成功、失败、自动重试 | 近 24 小时收到的 `Succeeded`、`Failed`、`Retrying` 次数。失败只计最终失败，自动重试按 Worker 决定再次尝试的次数统计 |
| 每分钟执行次数、平均和最长耗时 | 近 1 或 24 小时内所有尝试，包含成功、失败、重试、释放。平均耗时按所选时间段总耗时除以总尝试次数 |
| 失败任务列表 | 当前仍保留的全部失败记录。列表数量随框架中的记录变化，已统计的历史失败次数保持不变 |

## 采集与保留

[Worker Tick](../plugin.go) 启动时、每 15 秒和正常退出时写入心跳，并将 [`queue.JobProcessed`](https://laravel.com/go/docs/queues#events) 的进程内计数合并到共享缓存。[调度器](../schedule.go)每分钟独立读取一次等待总数，即使 Worker 停止也能发现积压。进入空闲时记录一次零，持续空闲时跳过后续写入。页面刷新不会触发采样。

[分钟汇总](../internal/queue/metrics.go)按 UTC 小时分组，同一小时最多 60 个点。Worker 心跳和分钟汇总使用缓存的 `CompareAndSwap` 更新。遇到并发写入时，重新读取并合并，最多重试 3 次。仍未写入的执行计数留在进程内，等下次 Tick 再提交。重复采样只更新该分钟的积压。

页面只展示最近 24 小时，缺失分钟保留空档。使用数据库缓存时会更新已有缓存表，过期键由缓存策略管理。缓存清空、Worker 被强制终止或采集中断可能造成缺口，适用于运行监控。

## 失败任务查看

[失败查询](../models/queue.go)按 `DB_QUEUE_FAILED_CONNECTION` 和 `DB_QUEUE_FAILED_TABLE` 读取，按失败时间和记录 ID 倒序分页。接口不返回原始任务载荷、异常文本或堆栈。排查时可用作业 ID 对照 Worker 日志。

切回「失败任务」时保留当前页，30 秒内复用已加载的分页结果。点击「刷新」可立即重新读取当前页。切换账号或权限变化时清空列表缓存并重置页码。

队列监控只提供查询。任务的自动重试次数与退避间隔由 [Laravel Go 队列](https://laravel.com/go/docs/queues#job-options)和业务 Job 配置决定。

## 验证与参考

运行 `go -C plugins test -race ./monitor/...` 检查[队列集成测试](../internal/queue/queue_test.go)。设置指向隔离 Redis 实例的 `LARAVEL_TEST_REDIS_URL` 可覆盖 Redis 队列、缓存和并发汇总。

本版本未内置自托管的 Horizon 面板，Laravel Go 仓库有[同类需求 #64](https://github.com/laravel/go/issues/64)。[PHP Horizon](https://laravel.com/php/docs/13.x/horizon#installation) 和社区移植版 [laravel-go-horizon](https://github.com/reusserdesign/laravel-go-horizon) 都面向 Redis 队列。后者还提供 Worker 调度和负载均衡，项目改用 Redis 且需要这些功能时可再验证兼容性。[Laravel Cloud 托管队列](https://laravel.com/go/docs/queues#laravel-cloud)另有云端面板。
