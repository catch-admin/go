# 后台管理插件

[插件清单](../plugins.go)通过 `admin.Entry()` 注册后台管理插件。完整后台还需要 [System](../system/README.md)，它负责系统配置、插件管理、字典、文件中心、日志查询、通知与 Excel 任务。

```go
Packages: []laravel.Package{
	catchadmin.ServiceProvider(plugins.All()...),
},
```

Admin 在 [插件入口](plugin.go) 设置 `Routes: routes.Admin`，通过 [Laravel Go 原生路由](routes/admin.go) 分组。验证码和登录接口均检查 IP 白名单，只有提交登录时才限流，资料和退出使用 [Authenticate](middleware/authenticate.go) 识别账号。

管理接口通常在认证后依次进入[操作日志](middleware/operation_log.go)和[权限校验](middleware/permission.go)中间件。权限键默认取 `r.Route().Name`，例如 `GET /admin/roles/{id}` 校验 `permission.roles.show`。若指定了 `Permission.Action`，则优先使用该权限键。[岗位选项](routes/admin.go)复用 `permission.positions.index`，[岗位模板下载](routes/excel.go)复用 `permission.positions.import`，两者均不经过操作日志中间件。

插件共用的业务错误定义在 [adminerr/errors.go](adminerr/errors.go)，由 `api.Fail` 在请求中按 `Accept-Language` 选择[中英文提示](lang/)。错误响应遵循 [Core HTTP 契约](https://github.com/catch-admin/go-core/blob/main/docs/04-http-access.md)。字段校验失败返回 HTTP 422，`data` 按字段列出错误。角色层级、权限范围等校验失败也返回 HTTP 422，`data` 为 `null`。有下级节点时禁止删除等业务限制使用 `api.Fail(adminerr.RoleHasChildren)`，返回 HTTP 200 和 `code: 400`。数据库和系统错误交给 `api.Fail(err)` 处理。

Admin 的 [枚举](enums/) 通过 `"plugins/admin/enums"` 导入。管理员、部门、岗位和菜单共用 `enums.Status`，登录结果使用 `enums.LoginStatus`，菜单节点类型使用 `enums.PermissionType`。角色的 `enums.DataRange` 沿用原有编码，`0` 表示未设置。数据库和 JSON 接口均使用数字。

## 首次安装

在宿主根目录执行 `laravel catch:install` 创建首个超级管理员。[安装命令](commands/install.go)从进程环境读取 `CATCHADMIN_ADMIN_PASSWORD`。

- 交互安装时，按回车使用默认账号 `admin`，也可以输入其他账号。若环境变量非空，命令直接使用该密码。否则输入一次密码，通过校验后立即创建超级管理员。
- 非交互安装使用账号 `admin`，必须通过该环境变量提供密码。

运行 `laravel admin:create` 创建普通管理员，可加 `--email` 和 `--mobile`。该命令始终要求交互输入账号和密码。

[交互输入密码](commands/create.go)时终端会显示明文。仅在使用 `admin:create` 创建普通管理员时需要确认密码，选择“是”确认，直接回车可重新输入。密码至少 8 个字符，最多 72 字节。系统设置了更严格的密码规则时，以命令提示为准。

新账号默认没有角色。已有超级管理员时，请在后台为新账号分配角色。`laravel catch:install` 会直接创建首个超级管理员。已有管理员但没有超级管理员时，安装会停止并要求清理数据库后重试。

`admin` 和 `system` 启用后受停用保护。插件启用和停用分别需要 `permission.plugins.enable` 和 `permission.plugins.disable`。

[建表迁移](database/migrations/migrations.go) 包含后台管理所需的表和升级时新增的字段。

## 登录与认证

[登录处理](handlers/auth.go)先调用 [`auth.Validate`](auth/credentials.go) 校验账号和密码。同一管理员的用户名、邮箱和手机号共用[失败计数和锁定时间](auth/attempts.go)。验证成功后，[`auth.CreateToken`](auth/tokens.go) 在事务内复核账号状态和原密码哈希，再更新登录信息、清理旧会话并签发令牌。若验证后账号已停用或密码已变更，本次登录失败。

退出时用 `auth.CurrentToken(r)` 获取当前令牌，再调用 `token.Revoke(r)`。改密、重置密码或停用账号时，在更新账号的同一事务内调用 `auth.RevokeAllTokens(ctx, id)`。

后台中间件用 Laravel Go 的 `auth.Via` 校验 Bearer 令牌，认证类型为 [`models.Admin`](models/admin.go)。在受保护的路由里用 `r.User[models.Admin]()`，业务函数用 `models.CurrentAdmin(ctx)`。两者读取同一次认证的结果。令牌查询省略了密码和令牌哈希等敏感字段。原来调用 `auth.User[access.Subject](ctx)` 的插件应改用 `access.Current(ctx)` 获取 Core 主体。

`models.CurrentAdmin(ctx)` 要求上下文带有 Admin 认证。宿主用户、访客路由和队列任务默认没有这个认证。Excel 任务通过 `access.Subject` 恢复提交人，执行前重新检查账号状态和权限。[任务存储](../system/internal/tasks/store.go)

[路由声明](web/route.ts)统一导出登录页、工作台和个人中心。只有 [登录页](web/pages/login/index.vue)标记了 `meta.isPublic: true`，允许游客访问。默认路径为 `/auth/login`，可通过 [`VITE_ADMIN_LOGIN_PATH`](../../frontend/src/router/routesAlias.ts) 修改。[插件路由约定](../README.md#前端页面与路由)

登录页右上角可在「表单居右」（默认）和「表单居中」之间切换。浏览器按前端版本保存布局偏好。切换时保留当前表单和验证码，窄屏下居右布局收为顶部品牌栏和单列表单。居右布局默认展示双人协作插画。修改系统名称或设置 Logo 后，插画下方的框架介绍自动隐藏。两种布局都支持在系统设置中替换登录背景。

[页面入口](web/pages/login/index.vue) 负责组装和登录跳转，[表单](web/pages/login/form.vue) 处理验证码、校验和提交，[工具栏](web/pages/login/toolbar.vue) 提供布局、语言与主题选择。[居中卡片](web/pages/login/center.vue)与[居右插画区](web/pages/login/right.vue)共用同一份表单。

运行 Go 服务后，在 `frontend/` 中运行 `pnpm dev`，在 Vite 打印的地址后加上 `/#/auth/login` 即可登录。端口配置见[前端本地启动](../../frontend/README.md#本地启动)。开发代理默认连接 `http://127.0.0.1:8000`，可通过 `VITE_ADMIN_PROXY_TARGET` 指定 Go 服务地址。自定义后台前缀时，前端的 `VITE_ADMIN_ROUTE_PREFIX` 与宿主的 `CATCHADMIN_ROUTE_PREFIX` 应取相同的值。生产环境将后台前缀下的 API 从前端同源转发到 Go 服务。

| 方法与默认路径 | 用途 |
| --- | --- |
| `GET /admin/auth/captcha` | 返回 `data.branding`、`data.methods`、保持登录有效期 `data.remember_expire`（秒）、验证码开关 `data.captcha`、类型 `data.captcha_type` 和图片 `data.image`。启用时图片为 PNG Data URL，并通过加密的 HttpOnly Cookie 下发验证码标识。关闭时图片为空字符串。获取或刷新验证码不占用登录次数。 |
| `POST /admin/auth/login` | 提交 JSON 字段 `account` 和 `password`，可选布尔字段 `remember` 表示是否保持登录。启用验证码时还需提交字符串 `captcha`（保留前导零，字母不区分大小写），并携带上一步的 Cookie。默认每分钟最多 10 次。IPv4 按单个地址计数，同一 IPv6 `/64` 网段共享限额。成功时返回 `data.token`。 |
| `GET /admin/config` | 登录后读取界面所需配置，无需系统设置权限。`data.timezone` 为业务时区。其余[配置](handlers/config.go)包括 `basic` 的名称、Logo、浏览器图标和默认头像，`login.methods`、`security` 的五项密码要求，以及 `upload` 的文件、图片和头像上限与两组扩展名。`upload.extensions` 会排除已关闭的图片格式。`GET /admin/settings` 保留完整文件白名单。 |
| `GET /admin/user/info` | 通过 `Authorization: Bearer <token>` 获取当前管理员资料。`data.role_codes` 为实际分配的角色编码，`data.menus` 为可用导航，`data.actions` 为已启用插件中获准的操作键。 |
| `GET /admin/user/profile` | 读取本人资料、部门、岗位和角色名称（`data.role_names`）。 |
| `PUT /admin/user/profile` | 用 `multipart/form-data` 保存 `username`、`email`、`mobile`。可上传 `avatar` 图片（前端选择文件时检查 `upload.avatar_kb`，接口按普通图片的大小和格式规则校验）或传 `remove_avatar=true` 恢复默认头像。 |
| `PUT /admin/user/password` | 提交 `current_password`、`password` 和 `password_confirmation`，成功后需重新登录。 |
| `GET /admin/user/login-logs` | 按 `current`、`size` 分页获取本人的登录记录，超级管理员也遵循此范围。 |
| `GET /admin/user/notifications` | 本人通知按 ID 倒序分页，默认 20 条，最多 50 条。支持 `current`、`size`、`unread=1`、`category=excel` 和 `through_id`。 |
| `GET /admin/user/notifications/summary` | 返回 `unread_count` 和 `latest_id`。加 `by_category=1` 返回各分类未读数，分类取类型的第一段。 |
| `PUT /admin/user/notifications/{id}/read` | 返回本人的通知，重复操作保留首次 `read_at`。他人的 ID 返回 404。 |
| `PUT /admin/user/notifications/read` | 请求体必填正整数 `through_id`，可选 `category`。只标记本人在此 ID 及以前的未读通知，返回 `data.updated`。 |
| `POST /admin/auth/logout` | 使用同一请求头撤销当前令牌。 |

登录和个人中心通过[接口声明](operations.go)关联业务类型。登录是否需要传 `captcha` 取决于登录页配置，改密须提交 `password_confirmation`，由原生 `rule.Confirmed` 校验。

验证码、登录、用户信息和退出请求由[宿主认证模块](../../frontend/src/api/auth.ts)发起，使用[手写的认证类型](../../frontend/src/types/api/auth.ts)。[个人中心请求](web/api.ts)使用生成的 `Operations` 类型。

个人资料保存时，省略 `email` 或 `mobile` 会清空相应值，省略头像文件及移除标记则保留原头像。前端 `updateProfile` 接收 `UpdateProfileInput`，在请求函数内构造 `FormData`。调用时传入当前邮箱和手机号，清空某一项时传 `null`。这与管理员管理的局部更新语义不同。

用户信息、个人资料和管理员列表及写入响应统一返回 `id`、`username`、`is_super_admin`、`email`、`avatar`。未设置的邮箱和头像返回 `null`。角色判断使用 `role_codes`，个人中心展示 `role_names`。

两个接口使用 Laravel 的 Cookie 加密中间件，各实例共享 `APP_KEY` 和缓存。Cookie 路径跟随后台路由前缀，有效期与验证码一致。同一浏览器的多个标签页共用最近一次获取的验证码 Cookie。非浏览器客户端也需在两次请求之间保留 Cookie。升级时请同步更新前端和后端。

登录页使用 [base64Captcha](https://pkg.go.dev/github.com/mojocn/base64Captcha) 生成验证码图片，答案保存在 Laravel Go 默认缓存中，默认 4 位数字、2 分钟过期。通过表单格式校验后，每个验证码仅可尝试一次，输错验证码或密码均需换图。验证码错误或过期返回 HTTP 422 和 `data.captcha` 字段错误，账号或密码无效返回 401，触发限流返回 429。详见[验证码实现](auth/captcha.go)和[登录测试](tests/captcha_test.go)。

启用登录失败锁定后，系统按账号在 24 小时内累计密码校验失败次数，登录成功后清零。达到上限时开始计算锁定时长。IP 白名单同时约束登录、验证码和已登录的后台请求。白名单为空数组时允许所有来源，非空时须覆盖当前来源地址。

升级时需同步更新前端和其他登录调用方。多实例部署使用共享的 `CACHE_STORE=database` 或 `redis`。默认数据库缓存使用宿主已有的 `cache`、`cache_locks` 表。

[工作台](web/pages/dashboard/index.vue) `/dashboard/console` 是登录后的默认首页，显示在左侧菜单并固定标签。[个人中心](web/pages/user-center/index.vue) `/system/user-center` 隐藏菜单和标签。两个页面均无需额外的菜单授权。

头像文件存入 `public` 磁盘，`admin.avatar` 保存以 `images/` 开头的相对路径。[用户信息](handlers/admin.go)和[个人资料](handlers/profile.go)接口通过 `public` 磁盘将该路径转换为访问 URL，管理员列表、新增和编辑接口直接返回相对路径。使用默认本地磁盘时，需确保浏览器能访问 `APP_URL` 下的 `/storage/images/`。

后台前缀由 `CATCHADMIN_ROUTE_PREFIX` 配置。每次登录成功都会在 `admin_sessions` 写入一条会话，保存令牌的 SHA-256 摘要、过期时间、登录 IP 和登录时间。普通令牌默认有效期为 8 小时。保持登录默认关闭。启用后，只有勾选保持登录的用户使用更长的有效期。两种有效期均从登录时起算，关闭浏览器不会撤销令牌。默认开启单设备登录，再次登录会撤销该账号的旧会话。关闭单设备登录后，其他未过期的会话继续有效。登出仅撤销当前会话，改密或停用账号会撤销该账号的全部会话。

账号表 `admin` 的状态 `1` 表示启用，`2` 表示禁用。`login_ip` 和 `login_at` 记录最近一次成功登录，退出时保留原值。登录历史由 `admin_login_logs` 单独记录。时间字段按 UTC 读写。[迁移](database/migrations/migrations.go) · [登录测试](tests/auth_test.go) · [权限测试](tests/access_test.go)

### 工作台的可选组件

[工作台](web/pages/dashboard/modules/widgets.ts)只收集 `plugins/*/web/dashboard.ts` 声明的组件。右栏展示所有有权限的卡片，安全提醒使用第一个有权限的提醒组件。接入方式见[工作台组件](../README.md#工作台组件)。

[待办列表](web/pages/dashboard/modules/work-items.vue)根据提醒摘要、任务状态和未读消息选择初始标签。[组件加载](web/pages/dashboard/modules/dashboard-widget.vue)失败或超过 15 秒时，对应位置显示加载失败，其他组件可继续使用。点击工作台刷新按钮可重试。

### 订阅认证事件

依赖 Admin 的插件可在自己的 `plugin.Definition.Listeners` 中用 `plugin.Listen` 注册监听器。事件类型见 [events/auth.go](events/auth.go)。例如，统计登录次数时订阅 `LoggedIn`，每次登录只计一次。后台页面发出的后续请求会触发 `UserAuthenticated`。

```go
import (
    "context"
    "log/slog"

    "go.catchadmin.com/catchadmin/plugin"
    "plugins/admin/events"
)

func recordSignIn(ctx context.Context, e events.LoggedIn) error {
    slog.InfoContext(ctx, "管理员登录", "admin_id", e.AdminID)
    return nil
}

var listeners = []plugin.Listener{
    plugin.Listen(recordSignIn),
}
```

| 事件 | 触发条件 |
| --- | --- |
| `AttemptingLogin` | 表单和启用的验证码通过后，准备校验账号密码。 |
| `LoginThrottled` | IP 限流在解析表单前拦截，`Account` 为空。已锁定的账号再次尝试时，`Account` 为本次登录标识。 |
| `CredentialsValidated` | 账号和密码通过校验，此后仍可能因账号停用或改密而无法签发令牌。 |
| `LoginFailed` | 凭据被拒绝，包括签发前复核失败。账号不存在或匹配不唯一时 `AdminID` 为 `nil`。表单错误、验证码错误、限流及系统异常不触发此事件。 |
| `LoggedIn` | 登录接口成功创建会话。`Remember` 表示用户是否勾选保持登录。 |
| `UserAuthenticated` | 每次受保护的请求通过身份认证并设置权限主体后触发，后续仍须校验权限。`Route` 为命名路由。 |
| `LoggedOut` | 管理员主动退出请求成功。令牌自然过期或被其他请求撤销时不触发。 |
| `PasswordChanged` | 本人修改密码或管理员重置密码。`AdminID` 是目标账号，`ActorID` 是操作者。登录时自动升级密码哈希不触发。 |
| `OtherDevicesLoggedOut` | 单设备登录、改密、重置密码或停用账号实际撤销了其他有效会话。每次操作发送一次，`Count` 为撤销的有效会话数，排除当前请求的会话和已过期记录。 |

[登录日志监听器](listeners/login_log.go)只订阅 `LoggedIn` 和 `LoginFailed`。事件不携带密码、令牌或完整账号模型。处理登录标识、IP 和 User-Agent 时，仅保留业务所需的数据。

监听器同步运行。事务内产生的事件等待最外层事务提交，回滚时丢弃。监听器报错或 panic 会上报框架，认证结果保持不变，但同一事件的后续监听器可能不会执行。耗时工作应由订阅插件提交到队列。测试示例见[认证事件测试](tests/auth_events_test.go)。

## 菜单同步与授权

启用业务插件时，只补齐该插件声明的菜单和权限。手动执行 `go run . permission:sync:menus` 会补齐所有已注册插件的缺失节点。已启用的插件升级后，执行该命令导入新增项。权限键发布后保持稳定。目录和页面按插件 ID 与路由名查找，按钮按插件 ID、父节点、类型和权限键查找。每个插件单独补齐自己声明的权限键，其他插件引用同一个键时也保留原插件的授权入口。已有节点保留管理员改过的标题、位置和排序。删除节点时直接删除数据库记录，同时清除角色授权。同步会重新创建插件声明中缺失的节点，新节点需要重新授权。

菜单同步只补齐缺失节点。导航按角色已获授权的目录和菜单 ID 生成，空目录不显示。按钮权限由各自的 ID 决定，读取列表需单独授予「查看列表」。直接调用角色接口时，`permission_ids` 需要包含希望显示的目录和菜单 ID，单独提交按钮 ID 只授予操作权限。

角色用 `parent_id` 记录上级，`0` 表示顶级。创建时省略上级会建立顶级角色，编辑时省略则保留原上级。角色自身及其后代不能成为新的上级。有直属子角色时，须先移动或删除子角色，才能删除父角色。

勾选父节点会全选下级，选中部分下级时父节点半选。保存权限时一并提交全选和半选节点的 ID，回显时只勾选末级节点。顶级角色可从完整权限树勾选权限。子角色只能勾选直属上级已有的权限，初始勾选为空。后端校验提交的权限是否在上级的授权范围内。切换上级时，表单按新上级的权限范围更新选项。账号的实际权限取自直接分配的角色。仅调整上级时保留原授权。提交 `permission_ids` 时按所选列表替换，本次移除的权限会从所有下级角色中一并收回。新增权限不会自动授予下级角色。

角色编码、非空路由名和非空路径分别唯一。管理员与角色的关联表 `admin_has_roles`、角色与权限的关联表 `admin_role_has_permissions` 均使用联合主键。删除管理员、角色或菜单时，应用在同一事务内先解除相关授权，再删除记录。角色表、管理员表和菜单节点表均将 `deleted_at` 用作保留列。

菜单树与角色树都把节点字段和 `children` 放在同一层，叶节点的 `children` 为 `[]`。

## 菜单配置

`admin_permissions` 的 `status` 默认为 `1`（启用），JSON 列 `meta` 默认为 `{}`。编辑时省略这两个字段会保留各自原值，传入 `meta` 会整体替换配置。插件清单的默认值仅在首次导入节点时写入。[Go 示例](https://github.com/catch-admin/go-core/blob/main/docs/02-plugins.md#菜单声明)

| `type` | 配置 |
|---|---|
| 1 目录 | 可填路由名称和路径，可包含目录、菜单、内嵌和外链 |
| 2 菜单 | 填写路由名称、站内绝对路径和本地组件路径，可挂按钮 |
| 3 按钮 | 选择已声明的权限键，独立授权。插件也可声明顶级操作 |
| 4 内嵌 | `path` 使用 `/outside/iframe/<标识>`，`meta.link` 填完整 HTTP(S) 地址。目标站点须允许嵌入 |
| 5 外链 | `meta.link` 填完整 HTTP(S) 地址，宿主在新窗口打开 |

`status` 取 1 启用、2 禁用。切换节点状态时，所有后代菜单和按钮同步启用或禁用，保留角色勾选。重新启用会覆盖后代原有的禁用状态。仅修改标题、图标或排序时，后代状态保持原样。超级管理员仍拥有全部已启用插件的权限。`hidden` 只控制菜单显隐。

`GET /admin/user/info` 的 `data.menus` 使用 [NavigationMenu](../../frontend/src/types/menu/index.ts) 结构。每个节点返回权限表的 `id` 和 `type`，包括目录（1）、页面（2）、内嵌（4）和外链（5）。按钮（3）的授权键单独放在 `data.actions`。无授权时返回空数组。

导航接口原样返回 `name` 和 `path`。目录、外链和内嵌页未配置名称时，前端使用 `Menu:<id>`。目录和外链的路径为空时，前端使用 `/_menu-<id>` 作为菜单标识。内嵌页保留配置的路径。

导航接口把 `title`、`icon`、`hidden` 映射到 `meta.title`、`meta.icon`、`meta.isHide`。内嵌页面由 `type = 4` 标识。扩展字段包括 `link`、`keepAlive`、`isHideTab`、`fixedTab`、`isFullPage`、`showBadge`、`showTextBadge`、`activePath` 和 `openNewTab`。目录的新窗口设置会传给下级站内页面。新增、编辑或删除菜单后，当前页面会自动更新侧栏和动态路由。

## 管理页面

管理页面由 [Admin 清单](plugin.go) 和 [System 清单](../system/plugin.go) 注册，通过各自的 `web/api.ts` 使用宿主配置的后台前缀和当前管理员的访问令牌。宿主需要把 `/admin/user/info` 返回的 `menus` 加入登录后的动态路由，并将下列接口转发至同一个 Go 服务。页面动作按 `actions` 展示，接口由权限中间件校验。

| 页面 | 路由 | 权限 |
|---|---|---|
| [管理员管理](web/pages/admin/index.vue) | `/system/admins` | `permission.admins.index`。加载角色选项需要 `permission.roles.index` |
| [部门管理](web/pages/department/index.vue) | `/system/department` | 列表用 `permission.departments.index`，详情用 `permission.departments.show`。新增、编辑、删除和启停分别使用同一前缀下的 `store`、`update`、`destroy` 和 `enable` |
| [岗位管理](web/pages/position/index.vue) | `/system/position` | `permission.positions.index`。详情、新增、编辑、删除和启停分别使用同一前缀下的 `show`、`store`、`update`、`destroy` 和 `enable` |
| [数据字典](../system/web/pages/dict/index.vue) | `/system/dict` | 左栏需要 `permission.dicts.index`，右栏需要 `permission.dict-items.index`。两组分别授予 `store`、`update`、`enable`、`destroy`。业务表单登录后即可读取字典选项 |
| [文件中心](../system/web/pages/file-center/index.vue) | `/system/file-center` | 列表与目录统计可分别授予 `permission.files.index` 和 `permission.files.summary`，使用各自的数据范围。详情、预览与下载分别授予同一前缀下的 `show`、`download`。登录后即可上传文件和图片 |
| [操作日志](../system/web/pages/operation-log/index.vue) | `/system/operation-log` | `permission.operation-logs.index`。默认查看本人，可切换到全部 |
| [登录日志](../system/web/pages/login-log/index.vue) | `/system/login-log` | `permission.login-logs.index`。超级管理员查看全部，普通管理员查看本人记录 |
| [角色管理](web/pages/role/index.vue) | `/system/role` | `permission.roles.index`。加载权限树需要 `permission.menus.index`。编辑角色或给子角色分配权限时，读取原授权或上级权限还需要 `permission.roles.show` |
| [菜单管理](web/pages/menu/index.vue) | `/system/menu` | 列表用 `permission.menus.index`，详情用 `permission.menus.show`。权限标识配置在按钮上 |
| [插件管理](../system/web/pages/plugins/index.vue) | `/system/plugins` | `permission.plugins.index`。启用和停用按各自动作授权 |
| [上传配置 · 存储管理](../system/web/pages/setting/components/storage/index.vue) | `/system/setting?tab=upload#storage` | 查看用 `permission.file-storages.index`。创建、编辑、切换默认和启停分别使用同一前缀下的 `store`、`update`、`default`、`status`。检测用 `permission.file-storage-checks.store`，直传检测还需 `permission.file-storage-checks.complete` |

[存储管理](../system/README.md#存储管理)位于「系统配置 → 上传配置」。

组件路径支持搜索和手动输入，例如 `/plugins/admin/menu`。表单按当前前端构建中的组件清单检查路径，目录入口统一省略末尾的 `/index`。

## 接口

### 站内通知

[System · 站内通知](../system/README.md#站内通知)

### Excel 导入导出

已有安装执行 `go run . migrate` 和 `go run . permission:sync:menus`，按需给角色分配岗位导入、导出权限。使用 `QUEUE_CONNECTION=database`，运行 `go run . queue:work`。Web 与 Worker 需使用相同的数据库、存储配置和私有文件。启用本地存储时需共享目录。升级后重启 Worker。

| 接口 | 行为 |
| --- | --- |
| `GET /admin/positions/template` | 用 `permission.positions.import` 下载模板，编码列为文本 |
| `POST /admin/positions/import` | 用同一权限上传单个 `file`，须为上传配置允许的 XLSX。仅新增岗位，状态留空默认启用 |
| `POST /admin/positions/export` | 用 `permission.positions.export` 提交 `name`、`status`，按列表顺序导出全部匹配岗位 |
| `GET /admin/excel-tasks` | 分页返回当前账号的任务，最新在前。状态 1 等待、2 执行中、3 已完成、4 执行失败。总数是已处理行数。`can_download` 表示本人的结果文件可下载 |
| `GET /admin/excel-tasks/{id}/download` | 仅允许已登录的任务提交人下载导出结果或导入纠错文件 |

提交返回 `data.task_id`。点击表格工具栏的「导入导出记录」，在弹窗中查看当前账号的全部业务记录。关闭弹窗后，记录表停止轮询，业务列表保留原有筛选和分页。关闭页面后 Worker 继续执行。行错误计入 `failed`，即使全部行被拒绝也属于已完成。修正纠错文件后可直接重传。导入中途失败时，已写入的行会保留。请先核对已保存的行，再用剩余数据提交新任务。已失败的任务无法通过 `queue:retry` 重新领取。

在「系统配置 → 上传配置」设置 Excel 文件保留天数，默认 7 天，0 表示永久保留。[System 清理任务](../system/README.md#固定清理任务) `system.excel.prune` 每天 00:00 UTC 按已完成、已失败任务的 `updated_at` 清理原存储盘上的导入原文件、导出文件和纠错文件。新期限同样适用于历史任务。清理后保留任务记录和处理统计。原本有导出结果或纠错文件的记录会返回 `file_expired: true`，页面显示「文件已过期」。全部成功的导入没有纠错文件，操作栏显示「—」。

新业务参考[岗位管理](handlers/position.go)，实现 `Name`、`Query` 和 `Map`。岗位导出复用列表的筛选和排序，忽略分页。列表与导出的授权范围可能不同。业务有行级权限时，在 `Query` 中按任务执行时恢复的提交人身份和导出权限键[计算数据范围](auth/data_scope.go)。在 `Map` 中只返回允许导出的字段。

需要导入时，增加接收同一行类型的 `Import`，按提交人的导入权限校验写入范围，复用新增表单和创建逻辑。

在 [Excel 资源列表](routes/excel.go) 中添加一项。将 `menu` 设为已有菜单的 `Name`，资源名与前端 `core.excel.resource` 保持一致。

```go
{
    menu: "Position",
    sheet: exceltask.Resource("positions", handlers.Position{}).
        Import(requests.ExcelFile).
        Export().
        Async(),
},
```

该声明同时生成 HTTP 路由、菜单动作、权限键和异步任务。只导出时省略 `Import`，相应的模板、导入路由和导入按钮也会省略。模板沿用导入权限，上传限一个文件。

在 [operations.go](operations.go) 中为实际注册的路由逐一声明接口契约。模板下载声明 `Download: exceltask.XLSXContentType`，异步导入和导出分别声明上传表单和筛选条件作为 `Body`，响应均为 `exceltask.Submission{}`。遗漏声明时，`catch:inspect` 会提示 `unknown_operation`。

在宿主根目录运行 `go run . catch:gen:types --plugin=admin --json` 更新类型。`catch:inspect` 和 `catch:gen:types` 仅在 `APP_ENV=local` 或 `APP_ENV=testing` 时可用。前端在 `useTable` 的 `core.excel` 中开启对应按钮，由[表格工具栏](web/pages/position/index.vue)接收异步任务 ID。

### 文件和图片上传

[System · 文件和图片上传](../system/README.md#文件和图片上传) · [业务插件接入](../system/README.md#业务插件接入) · [文件中心](../system/README.md#文件中心)

### 管理接口

| 管理入口（默认前缀） | 用途 |
|---|---|
| `/admin/admins` | GET 可按 `keyword`、`status`、`department_id`、`current`、`size` 筛选分页。每行返回 `role_ids` 和 `position_ids`。POST 新建管理员，PUT `/admin/admins/{id}` 更新账号。编辑时留空密码会保留旧密码，改密和禁用会使现有令牌失效 |
| `DELETE /admin/admins/{id}` | 需要 `permission.admins.destroy`。[删除时](handlers/admin.go)按 ID 查找目标，目标不存在时返回 404，目标是超级管理员时返回 403。拥有删除权限的普通管理员可以删除自己的账号 |
| `/admin/departments` | GET 返回部门树，同级按 `sort`、`id` 升序排列。按 `name`、`status` 筛选时保留匹配项的上级。POST 新增部门，GET、PUT、DELETE `/admin/departments/{id}` 分别查看、编辑和删除部门 |
| `PUT /admin/departments/enable/{id}` | 切换部门状态，并将所有下级部门设为相同状态 |
| `/admin/positions` | GET 按 `name`、`status` 筛选，按 `sort`、`id` 升序分页。POST 新增岗位，GET、PUT、DELETE `/admin/positions/{id}` 分别查看、编辑和删除岗位 |
| `PUT /admin/positions/enable/{id}` | 切换岗位状态。创建时可选初始状态，后续启停统一使用此接口 |
| `GET /admin/operation-logs` | 按 `username`、`action`、`method`、`ip` 筛选，默认 `scope=self`，传 `scope=all` 可查看数据范围内的操作日志，默认的本人筛选也受该范围限制 |
| `GET /admin/login-logs` | 按 `account`、`ip`、`status` 筛选，状态 `1` 为成功、`2` 为失败 |
| `/admin/menus` | GET 返回完整菜单树 `data.menus` 和已注册插件声明的权限键 `data.keys`（按名称排序）。POST 创建节点。`/admin/menus/{id}` 支持 GET 查看详情、PUT 编辑或移动、DELETE 删除 |
| `/admin/roles` | GET 返回角色树，同级按 ID 排序，子角色放在 `children`。POST 创建角色，PUT 或 DELETE `/admin/roles/{id}` 编辑或删除角色。新角色记录 `created_at` 和 `updated_at` |
| `GET /admin/roles/{id}` | 需要 `permission.roles.show`。读取角色详情、已授权节点 `permission_ids` 和自定义部门 `department_ids` |
| `PUT /admin/roles/{id}/data-range` | 需要 `permission.roles.data-range`。提交 `data_range`，自定义范围还要提交 `department_ids`。仅更新数据范围和部门关联 |
| `GET /admin/plugins` | 获取所有已注册插件的标识、标题（`title`）、描述（`description`）、版本、依赖关系、运行状态、菜单和操作权限。未填写的标题或描述返回空字符串。`dependencies` 保持插件 ID 数组，可选的 `dependency_details` 按 `plugins`、`backend`、`frontend` 分组返回插件约束、Go 模块版本和 npm 包版本 |
| `/admin/plugins/{id}/enabled` | PUT 启用，DELETE 停用。声明了 `BeforeEnable` 的插件无法通过 PUT 从停用状态切换为启用。安装流程可自动启用这类插件，手动启用或重新启用时使用 `go run . catch:plugin:enable <id> [setup]`。后台拒绝停用受保护插件和仍被依赖的插件 |

部门的 `parent_id` 为 `0` 时表示顶级部门。同一上级下的部门名称须唯一。删除前须先移走下级部门，并解除管理员和角色关联。

[管理员请求](handlers/requests/admin.go)共用账号字段和关联校验。`StoreAdmin` 要求密码，`UpdateAdmin` 省略密码或传空字符串时保留原密码。前端分别使用 `CreateAdminInput` 和 `UpdateAdminInput`。

编辑管理员时，`email` 和 `mobile` 分别处理。省略字段保留原值，传 `null` 或空字符串清空，传有效值则更新。启用中的账号必须保留至少一种系统允许的登录方式，否则接口返回 HTTP 422，整次更新不生效。

管理员列表支持按 `department_id` 筛选。加载部门选项需要 `permission.departments.index`。筛选范围包含所选部门及其所有下级。编辑时省略该字段保留原部门，传 `0` 清空归属。

加载岗位选项需要 `permission.positions.index`。使用 `GET /positions/options`（相对后台前缀），按 name、status 筛选，返回 id、name、status 数组，默认包含停用项。路由 `permission.positions.options` 复用列表权限，不新增按钮。

[岗位请求](handlers/requests/position.go)中，创建类型嵌入更新字段，创建时省略 status 默认启用。PUT 只写 name、code、description、sort。请求体中的 status 会被忽略。启停走独立路由。Excel 导入复用创建校验与保存。

[接口声明](operations.go)直接使用请求、模型和选项投影。在本地或测试环境中，从宿主根目录执行 `go run . catch:gen:types --plugin=admin --json`，再到 Vue 宿主运行类型检查和构建。[请求函数](web/api.ts)从 `Operations` 提取创建、更新、详情和选项类型。

新增或编辑管理员时传岗位 ID 数组可替换关联，省略字段保留原值，传 `[]` 清空。删除岗位或管理员时同步解除双方关联。

管理员新增和编辑权限包含写入 `role_ids`，角色新增和编辑权限包含写入 `permission_ids`。省略字段保留原关联，传 ID 数组替换全部关联，传 `[]` 清空。提交 `null`、无效 ID 或超出直属上级范围的权限返回 422。

角色接口在写入前校验编码唯一性和权限 ID。编辑时会排除当前角色。编码重复返回 HTTP 422，`data.code` 中包含字段错误。新增或编辑角色时，角色资料和权限关联在同一事务内保存，权限同步失败时一并回滚。管理员资料和角色关联也在同一事务内保存。

登录后，前端并行请求 `GET /admin/config` 和 `GET /admin/user/info`。[系统配置 Store](../../frontend/src/store/modules/systemConfig.ts) 在内存中保存运行配置，基础、登录、安全或上传配置保存后重新获取，退出时清空。

旧客户端需同步更新。`/user/info` 的 `branding` 和 `password_policy` 分别改读 `/config` 的 `basic` 和 `security`。`/user/profile` 的 `avatar_policy` 和 `/files/summary` 的 `upload` 统一改读 `/config` 的 `upload`。

`GET /admin/user/info` 返回当前账号的 `is_super_admin`、`role_codes`、`menus` 和 `actions`。`role_codes` 只包含实际分配的角色编码，超级管理员的角色列表可以为空。[入口](plugin.go) · [接口授权](auth/access.go) · [用户导航](auth/navigation.go)

## 数据字典

[System · 数据字典](../system/README.md#数据字典)

## 数据权限

[管理员管理](handlers/admin.go)的列表、新增、编辑、删除分别检查对应的动作权限，不按角色的 `data_range` 限制账号或目标部门。列表中的 `department_id` 是可选筛选条件。普通管理员不能修改自己的所属部门或编辑超级管理员，任何账号都不能停用自己。

操作日志和文件读取按各自的动作计算数据范围。超级管理员拥有全部数据。普通账号只合并直接授予当前动作的角色范围，筛选条件在此基础上继续收窄。**升级时先给需要查看这些记录的角色配置数据范围**，默认值 `0` 不提供可见记录。个人资料和个人登录记录仍走原有接口。

在「角色管理」中点击角色行的「数据权限」设置范围。新角色默认为 0 未设置，其他选项为 1 全部、2 自定义部门（只含选中项）、3 本人、4 本部门、5 本部门及下级。未分配部门时，4 和 5 均不授予数据。自定义范围至少选一个部门，改为其他范围时清空部门关联。角色新增和编辑只保存基本信息与菜单授权。

弹窗直接使用角色列表中的 `data_range` 和已选部门 `department_ids`。选择自定义部门时加载部门树（`permission.departments.index`）。

已有安装在应用目录执行 `go run . permission:sync:menus`，再按需授予「数据权限」动作。该动作允许设置超出操作者本人可见范围的数据权限。管理员新增、编辑权限允许分配带数据范围的角色。子角色的动作仍须在直属上级授权范围内。

业务插件按需接入数据权限。路由名与权限键相同、归属列存放管理员 ID 时，可直接用 `auth.ScopedQuery` 初始化查询。例如[操作日志](../system/handlers/operation_log.go)按操作人筛选记录。

```go
q, err := auth.ScopedQuery[models.OperationLog](r, "admin_id")
if err != nil {
    return api.Fail(err)
}
q = q.WhereEqIf(f.Scope != "all", "admin_id", models.CurrentAdmin(r).ID).
    Scope(f.Apply).
    OrderByDesc("id")
```

复用其他权限键或已有查询时，先用 `auth.VisibleAdmins(r, actionKey)` 获取实际授权动作的数据范围，再调用 `q = scope.Apply(q, "creator_id")`。已有的 `OR` 分支会一起受限。两种写法都应将后续业务筛选放在 `Scope` 中，避免追加顶层 `OrWhere` 扩大结果集。全部范围保留系统创建和已删除账号的历史记录。`scope.ActorID` 是当前账号 ID，`scope.IsSuperAdmin` 表示超管身份，普通角色的全部数据权限仅影响 `scope.All`。

## 系统配置

[System · 系统配置](../system/README.md#系统配置)

## 日志记录

普通操作使用 `middleware.OperationLog{}`，可在系统配置中排除。需要始终记录且省略请求参数的路由使用 `middleware.RequiredOperationLog{}`，原先传入 `OperationLog{Always: true}` 的插件需同步替换。Monitor 审计覆盖这两类操作。

[操作日志中间件](middleware/operation_log.go)提供两种操作清单。路由提供方和日志归属插件都需启用。

- `middleware.LogActions(ctx)` 只列出普通操作，供 System 展示和校验日志排除项。
- `middleware.LogActionsByPlugin(ctx)` 同时列出普通操作和强制记录的操作，按日志写入时的 `plugin_id` 分组，供 Monitor 构建审计选项和校验规则。某项操作可供选择，只说明路由具备记录能力。实际审计范围取决于已写入的日志。

操作日志记录管理接口的操作人、路由、方法、路径、IP、HTTP 状态码、业务码和耗时（毫秒）。查询日志本身会跳过记录。参数按字段路径保存，过滤密码、令牌和密钥等字段。新记录中，路径含有独立 `email` 或 `mobile` 字段的值替换为 `***`，已配置排除的字段直接省略。历史记录保持原样。处理后的 JSON 超过上限（默认 5000 字节）时仅保存 `_truncated`、`_original_bytes` 和 `_field_count`。

登录日志记录账号认证的成功和失败结果。可识别的账号按管理员 ID 关联，历史记录保留当时使用的登录名、邮箱或手机号。浏览器和系统从 User-Agent 识别，登录地点标记本机和内网，公网地址保留 IP。两类日志均按 ID 倒序分页。

## 测试

从仓库根目录运行 `go -C plugins test ./admin/...`，使用宿主的测试数据库配置。

[业务集成测试](tests/) 覆盖接口授权、菜单、角色、初始化和并发操作。[建表迁移测试](tests/migrations/schema_test.go) 验证新库字段和默认值。单独运行迁移测试可执行 `go -C plugins test ./admin/tests/migrations`。
