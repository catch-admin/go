# 03 服务器监控

[监控总览](01-overview.md)

服务器监控展示当前服务实例的 CPU、内存、根文件系统和网卡概况，以及实时巡检、运行环境、Go 进程、磁盘挂载与网络收发。Linux 和 macOS 使用各自的本机采集器。

## 入口与授权

| 入口 | 当前实现 |
| --- | --- |
| 菜单 | `MonitorServer`，路径 `/monitor/server`，组件 `/plugins/monitor/server`。 |
| 接口 | `GET /monitor/server` 相对于后台前缀，默认完整地址为 `/admin/monitor/server`。无请求参数。 |
| `monitor.server.show` | 命名路由权限。通过 Admin 认证和授权后，`Server.Show` 返回当前进程所在实例的系统级指标。 |

服务器详情包含主机名、PID、挂载点、设备、网卡名称、MAC 和 IP 等已采集的标识。`identifiers_visible` 为 `true`。详情响应设置 `Cache-Control: no-store`。

[插件清单](../plugin.go) · [后端路由](../routes/admin.go) · [服务器 Handler](../handlers/server.go)

## 快照与实例范围

- `Server.Show` 和 `serverSummary` 调用 `server.Read`，共用进程级采样器。缓存有效期为 5 秒，从快照组装完成计算。缓存命中保留原始采样时间，缓存过期后合并并发请求。
- 单次采集预算为 750 ms，系统、CPU、内存、磁盘、进程和网络组并行。请求取消时只停止本次等待，共享采集继续到完成或截止。每组最多保留一个尚未退出的底层调用，防止阻塞的系统调用跨采样轮累积。
- 截止时，快照保留已完成的组，未完成的组记为 `timeout`。跨轮次迟到的结果丢弃。接口与 HTTP 进程的 Tick 复用采集器，只有 Tick 写入历史。
- `sampled_at` 为组装快照时的 UTC 时间，`instance_id` 为进程初始化生成的随机 UUID，重启后变化。负载均衡下每份快照属于实际处理请求的实例，页面整体替换快照。
- Linux 的 CPU、负载、系统运行时间和内存来自当前 `/proc` 视图，在容器中可能对应宿主内核。磁盘和网卡取当前挂载与网络命名空间，RSS 和 Go 堆仅对应当前进程。

[采样器与快照](../internal/server/snapshot.go) · [通用采集逻辑](../internal/server/collector.go)

## 采集来源

| 指标 | Linux | macOS |
| --- | --- | --- |
| 系统 | `os.Hostname`，读取 `os-release`、`unix.Uname` 和 `/proc/uptime`。 | `os.Hostname`，系统和内核版本、开机时间从 `sysctl` 读取，架构取 `runtime.GOARCH`。 |
| CPU | `/proc/stat` 读取两次累计计数，等待窗口为 150 ms。使用率为 `100 × (总计数差值 − 空闲差值) / 总计数差值`，空闲包含 `iowait`。核数取 `cpuN` 行数，型号取 `/proc/cpuinfo`，1/5/15 分钟负载取 `/proc/loadavg`。 | 核数、型号和负载读 `sysctl`。开启 CGO 时用 Mach 读取两次 CPU 计数，等待窗口为 150 ms。计数相同时，在预算内再等一个窗口重读一次。无 CGO 时从 `top` 的空闲比例计算使用率，命令必须在本轮采集预算内返回。 |
| 内存 | `/proc/meminfo` 的 `MemTotal` 和 `MemAvailable` 从 KiB 转为字节，以总量减可用量计算已用量。 | 总量取 `hw.memsize`，可用量按 `vm_stat` 的空闲与非活跃页估算，再计算已用量。 |
| 磁盘 | 从 `/proc/self/mountinfo` 选择挂载，使用 `unix.Statfs` 读取空间。 | 使用 `unix.Getfsstat` 查询本地挂载。 |
| Go 进程 | RSS 取 `/proc/self/status` 中的 `VmRSS`。将 `/proc/self/stat` 中的启动时钟值按 `/proc/self/auxv` 的 `AT_CLKTCK` 换算为秒，再从 `/proc/uptime` 的系统运行时间中减去。 | `ps` 提供当前进程的 RSS 和运行时间。 |
| 网络 | `net.Interfaces` 提供非回环接口及地址，`/proc/net/dev` 提供各接口收发累计字节。 | `net.Interfaces` 提供非回环接口及地址，`netstat -ibn` 提供各接口收发累计字节。 |

两个平台通过 `os.Getpid` 获取 PID，通过 Go 运行时获取版本、`HeapAlloc` 和 `HeapSys`。Linux 对常规 `/proc` 文件与 `os-release` 设置 1 MiB 读取上限，`cpuinfo` 与 `mountinfo` 为 4 MiB。无效或缺失的数据按字段返回 `null`。Linux CPU 统计倒退、逻辑核数变化或总差值为零时，使用率返回 `null`。

[Linux 采集器](../internal/server/collector_linux.go) · [macOS 采集器](../internal/server/collector_darwin.go) · [Mach CPU](../internal/server/cpu_darwin_cgo.go) · [无 CGO 的 CPU 采集](../internal/server/cpu_darwin_nocgo.go)

### 文件系统

磁盘卡片、巡检和摘要均取根挂载 `/`。Linux 采集 `ext2`、`ext3`、`ext4`、`xfs`、`btrfs`、`f2fs`、`zfs` 和根挂载的 `overlay`。位置叠挂时按 `statx` 返回的挂载 ID 选择可见项，无法确认时跳过并记录不可用。重复卷按设备号及文件系统类型去重。macOS 从本地挂载中选择，跳过 `devfs` 和 `autofs`。表格最多展示 32 条，超过采集上限时记录 `disk/limit_reached`。

Linux 块大小取 `Frsize`，为零时回退到 `Bsize`。macOS 取 `Bsize`。由文件系统块计数换算总量、已用量、可用量和保留量。使用率按 `100 × 已用量 / (已用量 + 可用量)` 计算，分母为零时返回 `null`。

例如根盘总量 100 GiB，已用 76 GiB，可用 19 GiB，保留 5 GiB。使用率为 `76 / (76 + 19) × 100 = 80%`。单个挂载读取失败时仍可展示其余挂载，磁盘整组超时则卡片数值为 `null`，挂载列表为空并记录 `timeout`。

### 网络

`net.FlagUp` 表示接口已启用。内网地址包含私网、共享地址及链路本地地址。符合分类规则的全局单播地址列为「外部地址候选」，代表本地网卡上的分配地址。单独的接口地址可标记为 `internal`、`external_candidate` 或 `other`，地址汇总仅使用启用网卡。

收发字节按所有非回环接口汇总，使用十进制字符串编码，保留大整数精度。任一接口某方向计数不可用或总数溢出时，该方向汇总为 `null`。网卡重建或系统重启可重置计数。

## 实时巡检

只用本轮 CPU 使用率、内存使用率、根盘使用率判断。每项最多生成一条告警，达到阈值即触发，优先使用严重级别。`alerts` 先按 `critical`、`warning` 排序，再按 CPU、内存、磁盘排序。

阈值可在系统配置中调整。

| 指标 | 默认警告 / 严重 | 告警 `code` | 建议 |
| --- | --- | --- | --- |
| CPU 使用率 | 75% / 90% | `cpu_usage` | 检查高 CPU 进程与近期负载。 |
| 内存使用率 | 80% / 95% | `memory_usage` | 检查高内存进程与可用内存变化。 |
| 根盘使用率 | 80% / 90% | `disk_usage` | 检查占用较大的目录及日志保留策略。 |

评分从 100 起算，每条 `warning` 扣 15 分、每条 `critical` 扣 35 分，下限为 0。任一巡检指标未知时 `score` 为 `null`。`status` 取已知告警的最高级别，无告警且存在未知指标时为 `unknown`，其余为 `healthy`。风险状态、巡检等级共用此字段，告警数取 `alerts.length`，建议取各告警的 `suggestion`。采集问题通过 `issues` 和未知指标展示。CPU 总计数差值 200、空闲差值 129 时使用率为 35.5%。内存总量 8 GiB、可用 3 GiB 时使用率为 62.5%。加上上述 80% 根盘，结果为 `warning`、85 分、1 条告警。

## 接口契约

鉴权成功后，部分指标或全部指标无法采集时仍返回 HTTP 200 和 `{code: 200, msg: "ok", data: ...}`。访客返回 401，缺少基本权限返回 403，插件或依赖停用返回 404，应用或授权查询故障沿用 `core/api` 的 5xx 处理。

缺失的标量字段使用 JSON `null`，列表可为空数组。界面通过 `issues` 展示采集问题，示例中的顶层指标组始终保留对象结构。使用率单位为百分比，持续时间为整数秒，容量为整数字节，累计网络字节为十进制字符串。Go 响应字段按此键名显式标注 `json`，可空数字和字符串保留 `null`。任何非有限值或超出 JavaScript 安全整数范围的容量字段均编码为 `null`。`issues` 是 `{section, code}` 数组，按 `system|cpu|memory|disk|process|network` 顺序输出。`code` 为 `unsupported|unavailable|timeout|limit_reached`。

下面是 Linux 实例的详情响应。

```json
{
  "code": 200,
  "msg": "ok",
  "data": {
    "sampled_at": "2026-12-12T04:30:00Z",
    "instance_id": "a4707868-3576-4b8c-9d5f-764da876741f",
    "identifiers_visible": true,
    "system": {
      "hostname": "catchadmin-1", "platform": "linux", "os_name": "Ubuntu",
      "os_version": "24.04", "kernel_version": "6.8.0", "architecture": "x86_64",
      "uptime_seconds": 93000
    },
    "health": {
      "status": "warning", "score": 85,
      "alerts": [{
        "code": "disk_usage", "severity": "warning", "message": "根文件系统使用率达到警告阈值",
        "suggestion": "检查占用较大的目录及日志保留策略。"
      }]
    },
    "cpu": {
      "usage_percent": 35.5, "logical_cores": 8, "model": "AMD EPYC",
      "load_1": 1.2, "load_5": 0.9, "load_15": 0.7
    },
    "memory": {
      "total_bytes": 8589934592, "used_bytes": 5368709120,
      "available_bytes": 3221225472, "usage_percent": 62.5
    },
    "disk": {
      "total_bytes": 107374182400, "available_bytes": 20401094656, "usage_percent": 80,
      "mounts": [{
        "is_root": true, "mount_point": "/", "device": "/dev/vda1", "filesystem": "ext4",
        "total_bytes": 107374182400, "used_bytes": 81604378624, "available_bytes": 20401094656,
        "reserved_bytes": 5368709120, "usage_percent": 80
      }]
    },
    "process": {
      "pid": 417, "go_version": "go1.27.3", "uptime_seconds": 4800,
      "rss_bytes": 100663296, "heap_alloc_bytes": 33554432, "heap_sys_bytes": 67108864
    },
    "network": {
      "interface_count": 1, "up_count": 1, "rx_bytes": "41943040", "tx_bytes": "20971520",
      "internal_addresses": ["10.20.1.9"], "external_addresses": [],
      "interfaces": [{
        "name": "eth0", "up": true, "mac": "02:00:00:00:00:09",
        "addresses": [{"family": "ipv4", "address": "10.20.1.9", "scope": "internal"}],
        "rx_bytes": "41943040", "tx_bytes": "20971520"
      }]
    },
    "issues": []
  }
}
```

总览通过 `serverSummary` 读取以下指标摘要，主机标识仅随服务器详情返回。

| 对象 | 摘要字段 |
| --- | --- |
| 顶层 | `sampled_at`、`instance_id`、`health`、`cpu`、`memory`、`disk`、`process`、`network` |
| `health` | `status`、`score`、`alerts`，告警元素为 `code`、`severity`、`message`、`suggestion` |
| `cpu` | `usage_percent`、`logical_cores`、`load_1`、`load_5`、`load_15` |
| `memory` | `total_bytes`、`available_bytes`、`usage_percent` |
| `disk` | `total_bytes`、`available_bytes`、`usage_percent` |
| `process` | `uptime_seconds`、`rss_bytes`、`heap_alloc_bytes` |
| `network` | `interface_count`、`up_count`、`rx_bytes`、`tx_bytes` |

## 实例历史

`monitor.server.sample` 在 HTTP 服务启动时执行，之后每轮结束一分钟再执行。采样时间取快照 UTC 时间所在分钟。[模型](../models/history.go)按 `instance_id, sampled_at` 唯一键更新 `monitor_server_samples`。进程重启后使用新实例 ID，详情页只读当前实例的历史。不同副本分别采样。

详情 `history` 为最近 24 小时升序数组，总览取一小时。每项包含 `sampled_at`、`status`、`cpu_percent`、`memory_percent`、`disk_percent`、`rss_bytes`、`heap_bytes`、`rx_bytes`、`tx_bytes`。只保存指标摘要，主机名、地址、PID 和挂载路径沿用实时详情权限。采集失败的指标为 `null`。

[趋势组件](../web/components/SampleHistory.vue)可切换一小时与 24 小时。收发累计字节以十进制字符串传输，相邻分钟差值换算为估算速率。首点、计数回退或采样中断时对应速率留空。告警按连续且同等级的分钟合并。历史查询故障显示独立提示，过期采样由[清理任务](../schedule.go)处理。

## 页面与当前边界

页面进入时读取一次，手动刷新重新发起 GET，采样器可能返回 5 秒内的原快照。刷新开始先清除页面中的敏感标识，暂时性失败时保留上次可公开的快照及原采样时间。401、403 和 404 清空整份数据。页面卸载时取消请求。[Vue 页面](../web/pages/server/index.vue) · [前端字段](../web/pages/server/types.ts)

当前采集范围为处理请求的本机实例。远程主机、跨实例聚合、容器 cgroup 配额以及 NAT 公网出口探测均未接入。Linux 和 macOS 之外的平台只提供 Go 版本、平台、架构、Go 堆、可读取的标识和基础网卡信息，系统使用率及网络累计等指标暂无平台采集。
