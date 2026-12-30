# System 系统管理

[插件入口](plugin.go) 依赖 `admin ^1.0.0`。宿主先注册 Admin，再注册 System 和 Monitor。Admin 和 System 启用后常驻，Monitor 依赖两者，可单独停用。

[systemerr](systemerr/errors.go) 集中定义业务错误和字段错误。[语言文件](lang/) 中的键以功能分组。修改登录方式时，`systemerr.AccountsWithoutLogin(count)` 会按受影响的账号数选择英文单复数。上传和下载失败时仅返回预设的公开提示，底层错误单独上报。

## 安装

按[后台安装步骤](../../README.md#catchadmin-后台管理)执行 `laravel catch:install`，首次安装自动启用 `admin`、`system` 和 `monitor`。

启用插件时自动导入菜单和权限。新增菜单后，在宿主根目录执行 `go run . permission:sync:menus` 补齐缺失节点，保留已编辑的菜单。

## 功能归属

| 功能 | 入口 |
| --- | --- |
| 系统配置、验证码预览、存储管理 | [设置页](web/pages/setting/index.vue) · [配置接口](handlers/setting.go) |
| 插件管理、字典 | [插件页](web/pages/plugins/index.vue) · [字典页](web/pages/dict/index.vue) |
| 定时任务、执行记录 | [任务页](web/pages/schedule/index.vue) · [任务接口](handlers/schedule.go) · [执行接口](handlers/schedule_run.go) |
| 文件中心、上传下载 | [文件中心](web/pages/file-center/index.vue) · [路由](routes/admin.go) |
| 登录日志、操作日志 | [登录日志](handlers/login_log.go) · [操作日志](handlers/operation_log.go) |
| 站内通知、Excel 任务 | [通知监听器](listeners/notify.go) · [任务存储](internal/tasks/store.go) · [清理任务](commands/) |

登录、登录后读取 `GET /admin/config`、个人中心和岗位导入导出动作由 Admin 注册。System 提供全局唯一的 Excel 任务存储。文件读写使用 [plugins/system/files](files/)，磁盘解析与连接配置只在 System 内部使用。Admin 的头像和岗位导入与 System 共用 [上传校验](../internal/uploads/)。

[共享配置](../internal/settings/) 独立于插件入口。Admin 注册配置表迁移，保证单独启用时可以登录。System 校验并保存设置，Monitor 使用独立配置组。文件和定时任务的表由 System 注册。

系统接口沿用后台前缀与认证中间件。新业务插件使用 System 提供的权限或字典时，在清单中声明对 `system` 的直接依赖。

`GET /admin/plugins` 的 `dependencies` 是插件 ID 数组。列表和详情按数组顺序展示依赖，反向依赖也按此数组判断。详情页从 `dependency_details.plugins` 按 ID 读取版本约束，缺少约束时只显示 ID。`backend` 和 `frontend` 有数据时分别展示 Go 模块和 npm 包，两者不参与启停。

## 定时任务

### 后台计划

按需给角色分配查看、新增、编辑、启停、删除、立即执行和查看记录权限。请将配置权限授予可信管理员。编辑计划并保存后，「立即执行」使用新配置，自动调度在[重新加载计划](tests/schedule_test.go)后生效。

1. 在「系统管理 → 定时任务」点击「新增任务」。选择「检查默认存储配置」，填写名称，将周期从「每天」切换到「按分钟」，确认间隔为「每 5 分钟」（`*/5 * * * *`）。此处理器只验证默认存储能否加载，参数留空。保存后新任务默认停用。
2. 点击「立即执行」并确认。该操作同步执行一次，保留原周期和启停状态。打开行内「执行记录」查看结果。工具栏「全部执行记录」汇总所有任务，选「失败记录」后点击「失败详情」查看原因。删除计划保留历史。
3. 启用计划后，用 `go run . schedule:list` 检查是否出现 `system.schedule.<ID>`。生产环境在应用目录每分钟运行一次 `./app schedule:run`。每次启动会重新读取启用的计划。使用常驻 `schedule:work` 时，新增、修改、停用或删除计划后需要重启该进程。

Cron 使用五段 UTC 时间。例如北京时间每天 09:00 对应 `0 1 * * *`。执行记录按浏览器本地时间显示。手动请求超时后先核对记录。手动与自动执行共用按计划 ID 设置的防重叠锁，默认有效期 24 小时，可按任务调整或关闭。多个进程应使用同一数据库或 Redis 缓存。处理器需要控制执行时间，锁到期后可能发生重叠。

开发插件时，在 `plugin.Definition.ScheduleHandlers` 声明允许管理员调用的函数，参考 [System 的注册](plugin.go) 和 [处理器](internal/schedules/schedule.go)。插件启用后，后台以「插件 ID.本地键」识别处理器。同一处理器可以配置多个周期。处理器自行校验参数的业务含义，参数以 JSON 文本保存，避免填写凭证。System 提供的检查处理器全名为 `system.storage.check`。

[定时任务接口](operations.go)的创建与编辑共用 `ScheduleForm`，必填 `name`、`handler`、`cron`。编辑时省略 `params` 保留原参数，传空字符串可清空，前端完整表单始终提交 JSON 文本或空串。新任务默认停用。创建和编辑时省略 `status`，启停使用 `PUT /admin/schedules/{id}/status`。省略 `options` 或提交 `null` 保留原配置，提交对象则整体替换，未提供的 `blocking` 默认为 `false`。执行记录不返回任务参数和配置。

### 固定清理任务

[System](plugin.go) 通过 `ScheduledCalls` 注册以下任务，[Core](https://github.com/catch-admin/go-core/blob/main/register.go) 用插件 ID 和任务名组成调度全名。用 `go run . schedule:list --json` 核对注册结果。生产环境沿用上面的 `schedule:run` 或 `schedule:work`，无需在后台重复建计划。

| 调度全名 | 周期（UTC） | 处理内容 |
| --- | --- | --- |
| [`system.files.prune`](commands/prune_files.go) | 每 5 分钟 | 每批 100 条，重试清理已标记删除的文件 |
| [`system.excel.prune`](commands/prune_excel.go) | 每天 00:00 | 按已完成、已失败任务的 `updated_at` 清理到期文件，保留任务记录 |
| [`system.logs.prune`](commands/prune_logs.go) | 每天 19:30 | 分别按保留期清理登录日志和操作日志，Monitor 可延长保留期 |

三项任务均启用单节点执行和 10 分钟防重叠锁。后台「立即执行」和「执行记录」只针对数据库计划 `system.schedule.<ID>`，不包含这些固定任务。

## 存储管理

存储管理位于「系统配置 → 上传配置」。菜单路径以后台配置为准。普通管理员获得系统配置页面授权后可见该菜单，另需 `permission.file-storages.index` 才能查看存储。系统配置的读取和保存分别需要 `permission.settings.index` 和 `permission.settings.update`。

[存储管理](web/pages/setting/components/storage/index.vue)使用 `admin_file_storages`。迁移 `2026_12_16_000002_create_admin_file_storages` 预置私有 `local` 盘。新文件和新提交的异步 Excel 任务使用当前默认盘。已登记的文件和已提交的任务继续使用原盘，停用后仍能访问历史对象。本地盘在 `local` 或 `public` 根目录下按磁盘编码分目录存储。云盘通过 `storage.Build` 构建，支持 `oss`、`cos` 和 `kodo`。旧的 `provider=custom` 配置不会按盘编码回退到宿主磁盘。切换只影响使用该入口的业务。框架的 `FILESYSTEM_DISK` 和头像的 `public` 盘保持独立。

`GET /admin/file-storage-providers` 复用 `permission.file-storages.index`，返回支持的云厂商、地域与 S3 地址。配置表单和实际磁盘共用[厂商清单](internal/disks/provider.go)。当前文件上传走后端中转，直传开关仅用于连接检测。

[存储契约](operations.go)按实际写入动作区分输入。创建提交 `check_id`，`version` 可省略或传 0。编辑提交 `check_id` 和当前 `version`。切换默认盘提交目标盘的 `version` 和原默认盘的 `default_id` 和 `default_version`，无需检测凭据。启停提交 `version` 和布尔值 `enabled`，启用还要传 `check_id`。启用成功返回 `{ id, code, is_public }`，停用成功返回 `null`。连接检测按动作和厂商校验条件字段，见[检测逻辑](internal/storageconfig/candidate.go)。

云盘凭据以明文存入 `access_key` 和 `secret_key`，请限制数据库及备份的访问权限。编辑时两项留空沿用原凭据，更换时需成对提交。已保存的云盘读写不依赖 `APP_KEY`。

新增、编辑和重新启用时，先检测连接，再于 5 分钟内保存。各接口独立鉴权。检测使用 `permission.file-storage-checks.store`，确认直传使用 `permission.file-storage-checks.complete`，保存按新增、编辑或启用动作授权。停用无需检测。各实例需共享 `APP_KEY` 和缓存，用于加密和读取临时检测草稿。草稿改变或过期需重测。检测使用 `storage-checks/` 前缀的小样本，需有写入、读取和清理权限。直传检测还需允许后台来源跨域 PUT、允许桶内复制。建议为检测前缀配置过期规则，处理浏览器中途关闭等异常。

## 站内通知

[站内通知使用指南](https://github.com/catch-admin/go-core/blob/main/docs/10-notifications.md)包含完整引入示例、多人通知、去重键、Excel 通知类型和收件箱接口用法。

异步 Excel 任务首次完成或失败时，由[任务存储](internal/tasks/store.go)通知提交人。提交人登录后即可下载自己的导出结果和导入纠错文件。

其他插件直接派发 [events.Notify](https://github.com/catch-admin/go-core/blob/main/events/notify.go)。`Type` 使用小写分段名称，`To` 填后台账号 ID。仅启用的收件人会收到通知。每个账号的非空 `Key` 只写入一次，普通提醒可省略。[写入通知](models/notification.go)时会去除 `Type` 和 `Title` 首尾的空白。收件人可以看到标题、正文和 `Data`，请只传可展示的内容，派发后保持数据不变。

```go
if err := event.Dispatch(ctx, events.Notify{
    Type:  "approval.approved",
    To:    []int64{request.CreatorID},
    Title: "采购申请已通过",
    Data:  map[string]any{"request_id": request.ID},
}); err != nil {
    laravel.Report(ctx, err)
}
```

[统一监听器](listeners/notify.go)在事务提交后启动后台写入。失败只上报，进程中断可能丢失提醒。业务状态以各自的业务记录为准。

[通知列表和单条已读](operations.go)均返回通知模型。通知中的 `data` 是原始 JSON，使用时先检查具体事件和所需字段，见 [Excel 通知动作](../../frontend/src/utils/notification.ts)。

## 文件和图片上传

管理员登录后即可上传文件和图片。两个接口都使用 `multipart/form-data`，每次提交一个 `file`。文件中心的查看、移动和删除仍需单独授权。

| 接口 | 上传规则 |
|---|---|
| `POST /admin/upload/file` | 文件上限和扩展名白名单。图片还需满足图片上限和允许格式 |
| `POST /admin/upload/image` | 只接受符合上传规则的图片 |

服务端选择默认盘并生成随机文件名。上传成功后，`data` 包含文件中心 `id`、`disk`、`path`、`original_name`、`mime_type`、实际保存的字节数 `size`、`is_public` 和 `url`。没有可用的公开地址时 `url` 为 `null`。业务端保存 `id`，切换默认盘后仍按原盘读取。

按应用时区 `APP_TIMEZONE` 分日存储。上传接口决定目录。文件接口接收的所有文件（包括图片和 Excel 文件）写入当前默认盘的 `files/YYYY/MM/DD/`。图片接口写入当前默认盘的 `images/YYYY/MM/DD/`，个人头像写入公开盘的 `images/YYYY/MM/DD/`。Excel 任务原件、导出及纠错文件按任务创建日写入任务提交时所选磁盘的 `excel/YYYY/MM/DD/`。

上传可附带 `folder_id`，省略或传 `0` 时归入根目录。指定的目录不存在时返回 422。目录只用于归类，不参与生成存储路径。

文件名含扩展名最多 255 个字符。上传期间目录被删除时，文件归入根目录并上报。两个接口均同步登记。登记成功后派发 [events.FileUploaded](events/file_uploaded.go)，监听器通过 `e.File` 读取文件信息。监听器失败只上报。登记失败返回 503，确认对象没有登记后尝试删除。若删除失败则写入待清理记录，交给 `system.files.prune` 重试。数据库不可用时需根据错误日志核对原盘对象。

两个接口中的图片与头像共用处理规则。JPEG 可压缩，JPG 和 PNG 可加水印，其他允许的格式保留原图。需要处理的图片宽高均不得超过 4096 像素，处理后的图片仍受图片和文件大小上限约束。

### 业务插件接入

在插件清单中声明对 `system` 的依赖，导入 [`plugins/system/files`](files/)。调用方负责业务动作授权。上传使用当前管理员身份并自动校验后台上传规则并登记。建议先完成上传，再在业务事务中保存返回的 `file.ID`。

```go
file, err := files.UploadImage(r, form.File, files.Options{FolderID: form.FolderID})
if err != nil {
    return api.Fail(err)
}
return api.OK(map[string]int64{"id": file.ID})
```

普通文件使用 `files.Upload`。读取附件时，先检查当前管理员对业务记录的访问权限，并确认文件与该记录关联。下载路由挂载 `middleware.Permission{}`，用 `plugins/admin/auth` 取得该动作的上传人数据范围。`files.Find` 只在范围内查找未删除的文件。文件操作接收已授权的 `models.File`，按记录中的原盘读取。

[`files.Download` 和 `files.Preview`](files/download.go) 都会处理 `share_minutes`。下面的业务接口只允许下载，因此在调用前拒绝分享参数，包括空值。示例中的 `http` 来自 `net/http`。

```go
if r.URL.Query().Has("share_minutes") {
    return api.Fail(api.NewError(http.StatusForbidden, "core.http.403"))
}
scope, err := auth.VisibleAdmins(r, r.Route().Name)
if err != nil {
    return api.Fail(err)
}
file, err := files.Find(r, scope, id)
if err != nil {
    return api.Fail(err)
}
return files.Download(r, file)
```

允许分享时，先按业务规则校验分享权限和有效期。本地私有盘可返回包含限时链接的 JSON。上述检查只约束当前业务接口，若文件本身禁止分享，还需对[文件中心](#文件中心)等其他入口施加相同限制。

- `files.Preview(r, file)` 未传分享参数时仅对支持的图片内联预览，其余按附件下载。
- `files.Get(ctx, file)` 读取最多 8 MiB 的内容。大文件用 `stream, err := files.Open(ctx, file)`，成功后由调用方 `defer stream.Close()`。
- 独立管理的报表、临时文件用 `disk, err := files.Default(ctx)`，调用 `disk.WriteStream(ctx, key, reader)` 后保存 `disk.Code` 和 `key`。再次操作用 `files.ByCode(ctx, code)`，空编码会报错。参考 [Excel 任务存储](internal/tasks/store.go)。

## 文件中心

已有环境先执行 `go run . migrate` 和 `go run . permission:sync:menus`，再为角色授予页面、动作和数据范围。默认 `scope=self` 只看本人，`scope=all` 查看当前动作授权范围内的文件。未获动作授权返回 403，详情和内容超出数据范围返回 404。

菜单同步会保留已有动作的标题。如果 `permission.files.download` 仍显示旧标题“预览和下载”，可在菜单管理中改为“预览、下载和分享”。自定义标题可继续保留。

| 接口 | 权限 | 行为 |
|---|---|---|
| `GET /admin/files` | `permission.files.index` | 按原名或显示名 `keyword`、`kind`、`provider` 和 `folder_id` 筛选。省略目录查全部，传 0 查根目录，正数只查直属文件。按 ID 降序，`current` 和 `size` 默认 1 和 20，每页最多 100 条 |
| `GET /admin/files/summary` | `permission.files.summary` | 按汇总动作自己的数据范围统计。沿用列表筛选，忽略目录，返回总数、字节数、各目录直属数量、存储厂商和当前写入目标 |
| `GET /admin/files/{id}` | `permission.files.show` | 在列表字段基础上返回永久盘编码和相对路径 |
| `GET /admin/files/{id}/content` | `permission.files.download` | 使用原盘流式下载，`disposition=inline` 可预览支持的图片。其他文件以附件返回。仅本地私有盘支持 `share_minutes`，传正数时返回临时链接，详见[下载实现](files/download.go) |
| `PUT /admin/files/{id}` | `permission.files.update` | 提交含原扩展名的 `display_name`。仅修改显示名，保留原名和对象路径 |
| `POST /admin/file-moves` | `permission.files.move` | 提交 `ids` 和 `folder_id`，移动到根目录传 0。只更新目录归属 |
| `POST /admin/file-deletions` | `permission.files.destroy` | 提交 `ids`，按登记的磁盘编码和相对路径清理对象 |
| `POST /admin/file-folders`、`PUT /admin/file-folders/{id}`、`DELETE /admin/file-folders/{id}` | `permission.file-folders` 下的 `store`、`update`、`destroy` | 目录全局共享。通过 `name` 和 `parent_id` 新建、改名或调整层级。同级名称唯一。有子目录或任意未删除文件时删除返回 409 |

[文件中心](web/pages/file-center/files.ts)使用[宿主手写类型](../../frontend/src/types/api/file.ts)中的 `FileRow`、`Folder` 和 `FileDetail` 表示列表行、目录树和详情。统计和写操作使用生成的 `Operations` 类型。列表不含 `disk` 和 `object_key`，需要路径时查询详情。列表的 `folder_id` 是查询字符串，移动时的同名字段是必填整数。

[下载契约](operations.go)为同一路由声明了两个分支。默认分支 `FileContent` 返回文件流，前端通过 `content` 读取。传入 `share_minutes` 时匹配 `FileShare`（`When: "share_minutes"`），前端通过 `shareFile` 获取 JSON 响应中的限时链接。

移动和删除共用单条与批量入口，`ids` 传 1 至 100 个互异正整数。服务端按当前动作的数据范围校验整批文件。任一文件不存在、已删除或超出范围，整批返回 404，不修改任何记录。成功返回 `data.count`。

删除事务提交后，文件立即从列表、统计和内容接口移除。随后按原盘删除存储对象，成功或对象已不存在时清除数据库记录。存储异常时保留已标记删除的记录并上报，宿主调度器运行时由 `system.files.prune` 每 5 分钟重试。操作响应表示逻辑删除成功。

## 数据字典

已有环境先检查 `go run . migrate:status`，再执行 `go run . migrate` 和 `go run . permission:sync:menus`。重新载入后台后，在「系统管理 → 数据字典」维护共享选项。管理员登录后即可按编码读取所有共享字典的展示字段，敏感数据应由业务插件独立授权。

| 接口（默认前缀） | 用途 |
|---|---|
| `/admin/dicts` | GET 按 `keyword`、`status` 分页搜索。POST 创建类型，提供 `name` 和 `code`，可选 `description` |
| `/admin/dicts/{dict}/items` | GET 按 `label`、`value`、`status` 分页，按 `sort` 和 `id` 升序。POST 创建项，提供 `label` 和字符串 `value`，可选 `tag_type`、`sort`、`description`。所属字典由路径指定，请求体包含 `dict_id` 时返回 422 |
| `GET /admin/dict-options/{code}` | 返回 `label`、`value`、`tag_type`、`disabled`。未知或已删除的类型返回 404。类型停用时默认返回空数组，指定当前值后仍返回匹配的现存项并标记 `disabled=true`。单值回显传 `current_value=01`，批量传 `current_values[]=01&current_values[]=02`，每批最多 50 个 |

类型和字典项列表沿用 Core 分页，默认从第 1 页开始，每页 20 条。管理页两栏均显式请求每页 10 条。非法页码回到第 1 页，`size` 缺省、为 0 或无法解析时使用默认值，负数或超过 100 返回 422。

编码格式、标签样式选项和非负排序由管理页限制。直接调用接口时，`code` 最长 64 个字符，`tag_type` 最长 12 个字符，`sort` 接收有符号 32 位整数。

两个管理资源均可在路径后加 `/{id}` 进行 PUT 编辑或 DELETE 删除。PUT `/{id}/status` 提交目标状态 `1` 启用或 `2` 停用。新建的字典和字典项默认启用。创建和编辑只修改业务字段。启停字典类型需要 `permission.dicts.enable`，字典项需要 `permission.dict-items.enable`，缺少权限返回 HTTP 403。

编码和键值创建后固定，删除后可复用。编辑时提交不可变字段会返回 422，包括回传原值。[前端更新函数](web/api.ts)排除 `code`、`value` 和所属字典 `dict_id`。可空的备注与标签样式省略时保留，传 `null` 时清空。

启用和停用的记录都可以直接删除。删除非空字典返回 409。先用 `permission.dict-items.destroy` 逐项删除，再用 `permission.dicts.destroy` 删除空字典。复用键值会改变历史记录显示的标签。需要保留原标签时请用停用。

业务字段按编码关联字典，只存字符串键值，例如 `member_level` 下的 `"01"`。其他 Go 插件声明对 System 的依赖后，从 `plugins/system/models` 导入并调用 [models.DictOptions](models/dict.go) 读取选项、[models.FindDictItem](models/dict_item.go) 查询展示信息。新增记录使用 `models.ValidDictValue(ctx, "member_level", input.Level)`，编辑时使用 `models.ValidDictChange(ctx, "member_level", member.Level, input.Level)`。旧值必须来自服务端已保存的记录。两个校验函数均返回 `(bool, error)`，只有无错误且结果为真时才写入。

校验新值时，通过一次关联查询确认字典和字典项都已启用。事务内外都使用普通查询，结果只反映查询时可见的状态。

业务路由只检查自身动作，按该动作的数据范围读取记录。业务表单通过 `GET /admin/dict-options/{code}` 读取共享选项。例如会员编辑页取得会员详情后，用已保存的等级回显停用项。

```ts
import { getDictOptions } from '@plugins/system/web/api'

const levels = await getDictOptions('member_level', { current_value: member.level })
```

Vue 页面将返回的有序数组传给 [System 字典组件](web/components/) 的 `options`。组件只展示传入的数据，不发请求或管理缓存。`DictSelect` 和 `DictRadio` 单选绑定字符串，`DictSelect` 多选使用 `multiple` 并绑定字符串数组。停用项仅对持有该值的字段回显，找不到对应项时显示原值和「已失效」。

```vue
<DictSelect v-model="form.level" :options="levels" />
<DictTag :value="row.level" :options="levels" />
```

## 系统配置

有配置查看权限的管理员可以用 `?tab=<名称>` 直接打开已启用的页签，例如 `?tab=monitor`。未指定页签或指定的页签不可用时，默认显示服务端排序后的第一个页签。

从「系统管理 → 系统配置」进入。授予查看权限后可浏览配置，另有保存权限时可编辑并提交。

`GET /admin/settings` 返回启用插件的 `tabs`、可过滤的路由动作 `log_actions` 和以下五组表单数据。`PUT /admin/settings/{group}` 保存单组，成功仅返回该组的值。配置变更始终记录操作并省略请求参数。Monitor 启用后通过[插件清单](https://github.com/catch-admin/go-core/blob/main/docs/02-plugins.md#系统配置入口)加入监控配置，使用自己的 `GET /admin/monitor/settings` 和 `PUT /admin/monitor/settings`。

[接口声明](operations.go)按路径参数 `group` 关联真实表单。[前端](web/api.ts)按组名取生成的请求和响应类型。除 `upload.watermark` 可省略外，各组字段必须提交，缺失返回 422。省略水印或传 `null` 会清空水印。基础配置中除名称外的文案和图片地址传 `null` 会转为空串。验证码的 `lines` 必须提交，传 `null` 返回空数组。清空日志排除列表时传空数组。

| 分组 | 设置 | 生效范围 |
| --- | --- | --- |
| `basic` | 名称、Logo、浏览器图标、默认头像、登录背景、副标题、版权、找回密码提示、公告 | 登录页和后台共用。图片填站内路径或 HTTPS 地址，留空恢复默认。公告等文案对登录前的访客公开。 |
| `login` | 登录方式、验证码配置、登录限流、会话有效期、单设备登录 | 默认允许用户名、邮箱或手机号登录，普通登录有效期 `expire` 默认 28800 秒。保持登录有效期 `remember_expire` 默认 0 秒，登录页隐藏该选项。启用时须大于普通登录有效期，最长 30 天。关闭用户名登录前，每个启用账号都必须至少有一种可用的登录方式。会话策略在下次登录时应用。 |
| `security` | 密码最小长度和字符要求、失败次数和锁定时长、IP 白名单 | 密码强度约束新密码。`ip_allowlist` 接受 IP 或 CIDR 数组。`[]` 允许所有来源，非空时必须覆盖当前来源地址，传 `null` 返回 422。 |
| `operation_log` | 记录开关、参数开关、参数上限、字段过滤、请求方法、排除操作、慢请求阈值、两类日志保留期 | 慢请求阈值为 0 时不标记。保留天数为 0 时永久保留，系统每天定时清理过期日志，Monitor 可延长审计所需记录的保留时间。 |
| `upload` | 文件上限、扩展名白名单、Excel 文件保留天数、图片配置（图片和头像上限、图片允许格式、JPEG 质量、PNG 水印） | `excel_retention_days` 取 0–3650。头像沿用 `image_extensions` 中的图片格式，`avatar_kb` 仅用于前端选择文件时的大小检查。 |

验证码配置位于登录配置的 `login.captcha_settings`，随 `PUT /admin/settings/login` 一次保存。[登录配置读取逻辑](../internal/settings/login.go)在缺少该对象时使用默认值。升级时请核对验证码设置，旧的 `captcha`、`captcha_digits`、`captcha_expire`、`captcha_limit` 不会自动转换。

拥有 `permission.settings.index` 的管理员可向 `POST /admin/settings/captcha/preview` 提交验证码草稿，返回 `data.image`。预览不保存配置，也不修改验证码 Cookie。

| 字段 | 取值 |
|---|---|
| `enabled`、`type` | 布尔开关，类型为 `digits`、`letters` 或 `mixed` |
| `length`、`expire` | 4～6 个字符，30～600 秒 |
| `font`、`background` | `sans`、`hand`、`bold`，背景为 `#RRGGBB` 或 `random` |
| `lines`、`noise` | 干扰线数组可选 `slim`、`sine`、`hollow`，空数组表示无线条。干扰字符数量为 0～20 |

[plugins/internal/settings](../internal/settings/) 按分组缓存，批量写入 `admin_settings` 后清除对应缓存。表内每个 `group` 和 `key` 组合唯一，`value` 保存 JSON。业务代码可独立读写其他组，管理接口仅开放已定义的表单。

```go
limit, err := settings.Get(ctx, "upload.file_kb", 10240)
fields, err := settings.Group(ctx, "upload")
err = settings.Set(ctx, "upload", map[string]any{"file_kb": 12288})
```

## 测试

[集成测试](tests/)覆盖文件、存储、配置、字典、日志、通知、Excel 任务、定时任务和菜单授权。执行 `go -C plugins test ./system/tests/...` 可单独验证。
