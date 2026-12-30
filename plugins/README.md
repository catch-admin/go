# CatchAdmin 插件目录约定

## 非内置插件的仓库归属

非内置插件默认直接在宿主的 `plugins/<id>/` 中开发，每个插件目录都是独立 Git 仓库，沿用宿主的 `plugins/go.mod` 和后台前端工具链。以 `ai` 为例，宿主在本地 `.git/info/exclude` 中加入 `/plugins/ai/`，插件的 Git 操作从宿主根目录用 `git -C plugins/ai` 执行。

宿主已跟踪的 [plugins.go](plugins.go) 仍会显示本地注册改动。提交公共骨架时排除插件的导入和 `ai.Entry()`，插件代码与版本在独立仓库维护。新建和接入已有仓库的步骤见[独立开发非内置插件](https://go.catchadmin.com/docs/plugins/create/#独立开发非内置插件)。

## 同时声明插件和 Go 模块

从 Core `v0.2.2` 开始，可以在 `plugin.Manifest` 的 `Dependencies` 字段中同时声明插件依赖和第三方 Go 模块。已有插件可继续使用 `Requires`。下面的示例插件使用 Admin 登录，并直接导入 `golang.org/x/mod/modfile`。

```go
Dependencies: plugin.Dependencies{
    Plugins: map[string]string{"admin": "^1.0.0"},
    Backend: map[string]string{"golang.org/x/mod": "v0.42.0"},
},
```

- `Plugins` 和 `Requires` 按插件 ID 合并。同一 ID 的约束去掉首尾空白后必须相同。注册后的 `Requires` 包含全部直接依赖。只使用一种写法即可。
- `Backend` 可省略。填入时，在入口中用字面量列出插件直接导入的全部第三方 Go 模块及精确版本，包括测试和条件编译代码。标准库、宿主插件、Core 和 Laravel 由宿主管理。包路径要换成所属模块路径，版本可使用完整伪版本。
- 安装预览在临时副本中解析模块。已有版本冲突时先核对宿主和插件两个 `go.mod`。运行 `catch:check` 核对实际导入和声明。前端依赖继续写在 `web/package.json` 的 `dependencies`。
- CRUD 模板检查 `Requires` 和 `Dependencies.Plugins`。只有两处都没有声明 `admin` 时才在 `Dependencies.Plugins` 补上 `^1.0.0`。为已有插件追加资源时，核对 `resources.go` 和 `tests/plugin_test.go` 是否都能识别这两个字段。

## 创建与注册

从宿主根目录执行 `laravel catch:make:plugin article --register --dry-run --json` 预览新插件，去掉 `--dry-run` 重跑以写入并注册。随后用 `laravel catch:make:crud article Post` 生成资源。完整步骤见[开发命令与公告示例](https://github.com/catch-admin/go-core/blob/main/docs/11-dev-commands.md)。

每个插件位于 `plugins/<id>/`，目录名、根包名与 `Manifest.ID` 一致。ID 以小写英文字母开头，后续可用小写英文字母和数字，例如 `admin`、`inventory`。名称须可作为 Go 包被宿主导入，选名时避开 Go 关键字（如 `type`）以及 `main`、`internal`、`vendor` 等特殊名称。

仓库内插件共用 [Go 模块 `plugins`](go.mod)，导入路径为 `plugins/<id>` 下的包，例如 `plugins/admin/models`。宿主通过 [go.mod](../go.mod) 的 `replace plugins => ./plugins` 加载本地模块，从插件注册包调用返回 `plugin.Entry` 的 `Entry` 函数。各插件在自己的错误包中定义对外提示，跨插件可复用依赖插件的错误。[插件清单](plugins.go)导入插件根包并在 `All()` 中列出各插件的 `Entry()`。插件子包使用共享类型时导入对应的子包，避免反向依赖插件根包。

```text
plugins/<id>/
├── README.md                         # 用途、启用方式、接口与命令
├── plugin.go                         # Entry、Manifest、能力注册
├── operations.go                     # operations() 集中声明插件接口契约
├── enums/                            # 可选，业务枚举
├── models/
│   └── <entity>.go                   # 数据模型、表名、模型相关查询
├── routes/
│   └── admin.go                      # Laravel 命名路由、分组中间件、handler
├── web/
│   ├── package.json                  # 可选，插件专用的 npm 依赖
│   ├── types/api.generated.ts        # catch:gen:types 生成的前端接口类型
│   ├── pages/                        # 插件的 Vue 页面组件
│   ├── components/
│   │   └── public/                   # 可选，宿主和插件模板按需导入的组件
│   └── route.ts                      # 可选，声明公开路由和登录后通用路由
├── handlers/
│   ├── <resource>.go                 # 同一 handlers 包，按资源分文件
│   └── requests/
│       └── <resource>.go             # requests 包，请求结构、查询参数和 Laravel 验证规则
├── internal/
│   └── <domain>/                     # 插件私有业务，例如 auth
├── commands/
│   └── <action>.go                   # 插件 CLI 命令
├── tests/                            # 插件测试与测试辅助代码
│   └── <resource>_test.go
└── database/
    ├── migrations/
    │   ├── migrations.go             # All 列出各项迁移
    │   └── YYYY_MM_DD_HHMMSS_<change>.go
    └── seeders/                      # 初始化数据
```

所有插件在根目录保留 `plugin.go` 和 `operations.go`，两者使用相同的包名。其余目录按需创建。在 `Manifest` 中用 `Title` 写插件名称，用 `Description` 简述用途。两者可选，供插件管理页和 `catch:plugin:list` 展示。[后台管理插件](admin/plugin.go)

`plugin.go` 的 `Entry()` 用 `Operations: operations()` 注册根目录 `operations.go` 返回的 `[]plugin.Operation`。无接口时返回空切片。多个资源共用这一份文件。请求类型放在 `handlers/requests/`，按需导出 Handler 使用的响应类型，供根包直接引用。示例见 [Admin](admin/operations.go)、[System](system/operations.go)、[Monitor](monitor/operations.go)。

新增接口时，按 [OpenAPI 生成规范](https://github.com/catch-admin/go-core/blob/main/docs/12-openapi.md) 编写 Handler。用 `laravel catch:inspect --route=<完整路由名> --json` 检查请求和响应类型。

## 前端页面与路由

在 `web/package.json` 中声明插件专用的 npm 依赖，随插件提交。`catch:plugin:install` 发现此文件时会按插件目录安装依赖。手动接入或更新前端依赖时，在项目根目录执行以下命令。

```sh
cd frontend
pnpm --filter ../plugins/announcement/web --fail-if-no-match install --no-frozen-lockfile --ignore-scripts
```

将 `announcement` 换成实际插件 ID。业务项目应保存更新后的 `frontend/pnpm-lock.yaml`。没有插件专用依赖时可以省略 `web/package.json`，跳过这一步。

Admin、System、Monitor 的页面从各自的 `web/types/api.generated.ts` 导入接口类型。首次构建或改动 Go 契约后，在宿主根目录执行以下命令。仅修改单个插件时可给生成命令加 `--plugin=system` 等筛选条件。

```sh
go run . catch:gen:types --json
cd frontend
pnpm install --frozen-lockfile
pnpm build
```

宿主的 `adminRequest` 用 `params` 传查询参数，用 `data` 传 JSON 请求体或 FormData。普通请求返回响应的 `data`。分页使用 `adminRequest.page<Row>({ url, params, signal })`，对应 `api.Page` 的 `{ code, msg, data, current, size, total }`。表格只读取 `data` 数组和三个数字字段 `current`、`size`、`total`，分页格式错误时显示加载失败。

接收服务端事件（SSE）时调用 `await adminRequest.stream({ url, data, signal })`。宿主使用 POST，沿用后台前缀、登录令牌与语言。HTTP 200 且响应类型为 `text/event-stream` 时返回字节流。插件负责解析事件，用户点击停止或组件卸载时调用 `AbortController.abort()` 取消请求。

`AdminForm` 和 `AdminSearchBar` 的控件属性统一放在 `props` 内，例如 `{ key: 'status', label: '状态', type: 'select', props: { options, clearable: true } }`。表单的点分隔字段名用于读写嵌套对象，搜索栏保留原始查询键名。

Vue 页面放在 `plugins/<id>/web/pages/`。页面内用相对路径引用插件文件，用 `@/` 引用宿主前端代码。

`WangEditor` 使用后台 `/upload/image` 上传图片，取响应的 `data.url` 插入正文。私有存储返回的 `url` 为 `null`，图片留在文件中心。

页面目录用小写，多个单词用短横线连接。目录入口用 `index.vue`，同一页面的子组件按功能命名，如 `form.vue`、`detail.vue`、`table.vue` 和 `login-records.vue`。跨页面组件放在 `web/components/`，文件名使用 PascalCase，如 `AssignmentTree.vue`。导入时使用 PascalCase，例如 `import AdminForm from './form.vue'`。

| 页面用途 | 在哪里声明 | 示例 |
| --- | --- | --- |
| 游客可访问的页面 | `web/route.ts`，设置 `meta.isPublic: true` | 登录页 `/auth/login` |
| 所有登录用户可访问的页面 | `web/route.ts`，默认需要登录 | 工作台 `/dashboard/console`、个人中心 `/system/user-center` |
| 需要菜单授权的后台页面 | 插件的 `Manifest.Menus` | `Component: "/plugins/announcement/history"` 对应 `web/pages/history.vue` 或 `web/pages/history/index.vue` |

每个插件用一个 `web/route.ts` 默认导出路由数组。以 [Admin 路由](admin/web/route.ts)中的登录页和个人中心为例。

```ts
import type { AppRouteRecord } from '@/types/router'

export default [
  {
    path: '/auth/login',
    name: 'Login',
    component: '/plugins/admin/login',
    meta: { title: 'menus.login.title', isPublic: true, isHideTab: true }
  },
  {
    path: '/system/user-center',
    name: 'UserCenter',
    component: '/plugins/admin/user-center',
    meta: { title: 'menus.system.userCenter', isHide: true, isHideTab: true, keepAlive: true }
  }
] satisfies AppRouteRecord[]
```

[宿主](../frontend/src/router/routes/pluginRoutes.ts)自动收集 `plugins/*/web/route.ts`。顶层路由标记 `isPublic: true` 时随应用启动注册，其余路由在登录后合入菜单。公开页面和登录后页面分开声明为顶层路由，保持路径和名称唯一。`meta.isHide` 控制菜单可见性，`meta.isHideTab` 控制标签可见性。

插件路由统一用组件路径，宿主按需加载页面。插件页面和路由随前端构建发布。停用 Go 插件后，这些前端路由仍会注册，相关 API 返回 404。

Go 插件的 `Manifest.Menus` 提供菜单声明。登录后，前端从 `GET /admin/user/info` 的 `data.menus` 读取当前管理员可见的菜单，根据 `data.actions` 显示操作。[菜单处理器](../frontend/src/router/core/MenuProcessor.ts)

### 插件顶栏入口

需要跨页面显示快捷按钮时，创建 `plugins/<id>/web/header.vue`。[AdminHeader](../frontend/src/components/core/layouts/admin-header/index.vue) 会把各插件入口统一放在语言切换之后、通知之前。多个插件共用这个位置，按模块发现顺序渲染，当前没有位置或排序配置。

Vite 在构建时收集入口，后台顶栏挂载时异步加载每个入口模块。保持 `header.vue` 轻量，用 `useAction().hasAction(...)` 控制按钮可见性。抽屉和业务组件通过 `defineAsyncComponent` 声明，首次打开时再用 `v-if` 挂载。完整示例见[在后台顶栏添加入口](https://go.catchadmin.com/docs/frontend/pages/#在后台顶栏添加入口)。

### 工作台组件

在插件的 `web/dashboard.ts` 默认导出 [DashboardWidget](../frontend/src/types/dashboard.ts) 数组。参考 [Monitor 的声明](monitor/web/dashboard.ts)，其中一张卡片可以这样接入。

```ts
import type { DashboardWidget } from '@/types/dashboard'

export default [
  {
    key: 'monitor.system-status',
    slot: 'card',
    permission: 'monitor.overview.show',
    component: () => import('./dashboard/system-status.vue')
  }
] satisfies DashboardWidget[]
```

`key` 使用全局唯一的 `插件名.组件名`。Vite 构建时收集声明，工作台按当前账号的动作权限筛选，再异步加载组件。清单里只放声明，把请求和业务依赖留在组件内。新增或移除清单后重新构建前端。

- `card` 在右栏展示所有获授权的卡片。组件接收 `refreshAt` 时间戳，点击工作台刷新按钮时更新。
- `alerts` 使用「安全提醒」标签，按发现顺序选取第一个获授权的组件。组件还接收 `active` 控制内容显示，并通过 `summary` 上报 [DashboardAlertSummary](../frontend/src/types/dashboard.ts)。即使标签未选中也要查询摘要，成功或失败时都要上报 `loading: false`，供工作台决定初始标签。

## 前端导入路径

在 Vue 和 TypeScript 中，按文件归属选择导入路径。以 System 插件的 [登录配置页](system/web/pages/setting/login.vue) 为例。

| 文件归属 | 导入规则 | 示例 |
| --- | --- | --- |
| 当前插件 | 使用相对路径 | `./captcha.vue`、`../../api` |
| 其他插件 | 统一使用 `@plugins/<id>/web/...` | `@plugins/admin/web/components/formFields` |
| 宿主前端 | 使用 `@/`、`@imgs/` 等已有别名 | `@/utils/format`、`@imgs/common/logo.png` |

`@plugins` 指向宿主的 `plugins/` 目录。跨插件导入组件、函数、类型或图片时，禁止用多层 `../` 跳到其他插件。别名配置见 [Vite](../frontend/vite.config.ts) 和 [TypeScript](../frontend/tsconfig.json)。路由的 `component` 字段仍使用 `/plugins/<id>/...`。

公共工具和类型直接从宿主导入。类型使用 `import type`。

| 导入内容 | 宿主模块 |
| --- | --- |
| `formatMenuTitle` | `@/locales` |
| `formatTime`、`timeZone` | `@/utils/time` |
| `formatPercent`、`bytes` | `@/utils/format` |
| `getSystemConfig`、`SystemConfig` | `@/api/system` |
| `LoginParams`、`LoginResponse`、`LoginCaptcha`、`UserInfo` | `@/types/api/auth` |
| `notificationAction` | `@/utils/notification` |
| `NotificationItem`、`NotificationQuery` 等通知类型 | `@/types/api/notification` |
| 文件分类 `kinds` | `@/api/file` |
| `FileRow`、`FileDetail`、`Folder`、`FileFilters` | `@/types/api/file` |

## 公开组件

**公开组件**放在 `plugins/<id>/web/components/public/` 的第一层。文件名使用首字母大写的插件 ID 加 PascalCase 组件名，例如 `ai/web/components/public/AiPicker.vue`。宿主和其他插件的 Vue 模板可以直接使用 `<AiPicker v-model="value" />`。Vite 按需导入并生成组件类型声明。启动或构建时会检查前缀及重名，包括宿主目录的 `index.vue`。其他目录中的插件组件仍需显式导入。

自动导入适用于静态模板标签。脚本中传递组件对象或使用动态组件时请显式导入。公开组件随前端构建发布，插件停用后标签仍能解析。调用其他插件的接口时，在 `Manifest.Dependencies.Plugins` 或 `Manifest.Requires` 声明依赖，接口照常鉴权。

## 插件语言文件

插件在 `plugin.go` 用 `//go:embed lang/*.json` 嵌入语言文件，将文件系统赋给 `plugin.Definition.Locales`。每个插件单独维护 `lang/zh-CN.json` 和 `lang/en.json`。例如 [Admin 中文包](admin/lang/zh-CN.json) 写 `role.has_children`，Core 和 Vue 自动加上插件 ID 前缀。Go 使用 `go.laravel.com/lang` 的 `lang.Get(r, "admin.role.has_children")`，Vue 模板使用 `{{ $t('admin.role.has_children') }}`。

参数在 JSON 中写作 `:name`。Go 传 `lang.Get(r, key, "name", name)`，Vue 传 `$t(key, { name })`。单复数消息在 JSON 中提供 `one` 和 `other`，用 `:count` 表示数量。调用时分别用 `lang.Choice(r, count, key, key)` 和 `$t(key, count)`。语言文件会打包进后台前端，只放可公开的文字。发布时同时构建 Go 和前端。

`adminRequest` 按后台语言发送 `Accept-Language`。服务端默认语言和回退语言见宿主的 `APP_LOCALE` 和 `APP_FALLBACK_LOCALE`。新增语言时，宿主 `lang/` 和插件 `lang/` 都要有对应的 JSON 文件。详见[多语言](https://go.catchadmin.com/docs/backend/i18n/)。

## 错误处理

在 `<id>err/errors.go` 定义具名错误。动态参数由错误包的函数封装，例如 [systemerr.AccountsWithoutLogin](system/systemerr/errors.go)。验证器复用的翻译键可放在 `messages.go`。Handler 统一遵循 [Core HTTP 契约](https://github.com/catch-admin/go-core/blob/main/docs/04-http-access.md)。

- 普通业务限制用 `api.BusinessError` 定义。调用 `api.Fail(adminerr.RoleHasChildren)` 返回 HTTP 200 和业务码 400。直接传入字符串时，`api.Fail` 原样返回字符串。
- 需要指定 HTTP 状态的业务错误用 `api.NewError` 定义，例如 `monitorerr.EventChanged`。Handler 用 `api.Fail(err)` 保留 409 等状态。
- 单字段错误用 `api.FieldError` 绑定字段。表单通过 `validation.For` 组装原生 `rule.Field`，内联校验用 `rule.Field`。专用提示用 `rule.Message` 覆盖单条规则，自定义校验在失败时用 `field.Fail(key)`。`api.Fail(err)` 返回 422，`data` 保留各字段错误。角色层级等非字段校验可返回 422 和空的 `data`（`null`）。
- 需要调用方识别的错误用 `errors.Is` 或 `errors.As` 判断。数据库和系统错误直接返回，或用 `fmt.Errorf("sync administrator roles: %w", err)` 补充上下文。Handler 将错误交给 `api.Fail(err)`，5xx 默认显示通用状态提示。
- 允许降级时，上报错误并明确返回不可用状态。命令行需要隐藏底层细节时，保留可追溯的错误链，输出安全提示。用测试同时验证错误原因和输出内容。

## 内置插件依赖

[Admin](admin/README.md) 负责身份、权限和组织管理，可独立注册。[System](system/README.md) 依赖 Admin，提供系统配置、文件中心、日志查询、字典、通知和 Excel 任务。[Monitor](monitor/README.md) 依赖两者。

**保持依赖单向。** 可选插件的组件和专属测试放在插件自己的目录。基础插件直接导入这些文件，会让缺少可选插件的项目在构建或测试时失败，即使页面上有权限判断。例如 Monitor 通过[工作台组件](#工作台组件)清单接入 Admin。

插件共享的配置和上传校验放在 [plugins/internal](internal/)。模型通过 Core 的 [tree.CheckAncestors](https://github.com/catch-admin/go-core/blob/main/tree/tree.go) 检查父级是否存在及是否成环。文件读写通过 [plugins/system/files](system/files/) 调用，业务插件需在清单中声明对 System 的依赖。

## 各部分如何配合

- **注册**。在 `plugin.go` 里组合清单、路由、迁移和命令。将新入口加入 [plugins.go](plugins.go) 的 `All()`。宿主通过 `catchadmin.ServiceProvider(plugins.All()...)` 统一加载。插件依赖及版本约束声明在 `Manifest.Dependencies.Plugins` 或 `Manifest.Requires`，使用 Admin 中间件或引用 Admin 权限键的其他插件须显式声明对 `admin` 的依赖。[Admin 注册示例](admin/README.md) · [宿主入口](../bootstrap/app.go) · [插件契约](https://github.com/catch-admin/go-core/blob/main/docs/02-plugins.md)
- **HTTP**。在 `plugin.go` 中设置 `plugin.Definition{Routes: routes.Admin}`。在 `routes/admin.go` 的 `func Admin(router *routing.Router)` 中注册命名路由和中间件。路径相对于后台前缀（默认 `/admin`）。目录校验与宿主挂载都会调用回调，注册结果须一致且无外部副作用。Handler 统一放在 `plugins/<id>/handlers/`，按资源分文件。[后台路由](admin/routes/admin.go) · [路由契约](https://github.com/catch-admin/go-core/blob/main/docs/04-http-access.md)
- **授权**。插件自行选择中间件。使用 Admin 鉴权时，给受保护的路由组依次挂载 `middleware.Authenticate{}` 和 `middleware.Permission{}`，在 `Manifest.Permissions` 声明与路由名相同的权限键。页面与按钮仍由 `Manifest.Menus` 声明。
- **表单验证**。插件的请求结构放在 `handlers/requests/`，保持 `requests` 包。请求结构在 `Rules()` 中用 `validation.For` 声明规则，Handler 调用 `r.Validate[requests.Role]()`，失败时返回 `api.Fail(err)`。多条规则以 `rule.Bail` 开头，当前字段首次失败后继续验证其他字段。HTTP 与命令共用 `requests.NewAdminForm(id)` 创建的 `adminForm`。新增传 `nil`，编辑传路由 ID 的指针。[角色表单](admin/handlers/requests/role.go) · [登录表单](admin/handlers/requests/login.go) · [管理员表单](admin/handlers/requests/admin.go)
- **查询参数**。用 `r.Query` 或 `r.QueryInto` 读取。可选参数校验失败时框架会恢复默认值。需要对越界值返回 422 时，在绑定后用 `validation.Validate` 单独校验。管理员列表在 Handler 中直接读取筛选参数。[管理员列表筛选](admin/handlers/admin.go)
- **列表分页**。筛选结构嵌入 [`api.PageParams`](https://github.com/catch-admin/go-core/blob/main/api/request.go)，用 `r.Query[T]()` 读取 `current` 和 `size`，默认第 1 页、每页 20 条。先限定可见记录，再用 `q.Scope(f.Apply)` 筛选，稳定排序后返回 `api.Page(q.Paginate(db.Writer(r), f.Page()))`。只需分页时直接用 `r.Query[api.PageParams]()`。每页条数由接口校验。需要对格式错误的数字返回 422 时，参考 [Monitor 列表分页](monitor/README.md#列表分页)。[模型列表](https://github.com/catch-admin/go-core/blob/main/docs/05-model-lists.md) · [Admin 岗位列表](admin/handlers/position.go)
- **模型与业务**。数据库模型放在 `models/`。HTTP 和命令共用的业务操作按领域组织到 `internal/<domain>/`，使用 Go 的导入边界约束访问。
- **当前管理员**。经过 Admin 的 `middleware.Authenticate{}` 后，用 `r.User[models.Admin]()` 或 [`models.CurrentAdmin(ctx)`](admin/models/admin.go) 读取管理员，`models` 来自 `plugins/admin/models`。只需字符串 ID 时用 `go.laravel.com/auth` 的 `auth.ID(ctx)`。Core 的数据权限和异步任务继续使用 `access.Current(ctx)`。[身份契约](https://github.com/catch-admin/go-core/blob/main/docs/04-http-access.md)
- **内部字段**。所有插件的 `deleted_at` 仅供数据库内部使用。模型需要访问该列时，给 `DeletedAt` 标记 `json:"-"`。请求参数、接口响应、导出和前端类型均排除该字段。[管理员模型](admin/models/admin.go) · [回归测试](admin/tests/permission_test.go)
- **数据库**。每项前向迁移一个文件，用创建时间命名；在 `migrations.All` 显式列出，再由插件入口注册。移动已发布迁移时，保留其注册名与执行内容，时间列沿用框架迁移 API。[admin 迁移](admin/database/migrations/migrations.go)
- **测试**。插件的单元测试、HTTP 测试、命令测试、迁移测试和测试辅助代码统一放在 `plugins/<id>/tests/` 下。用 [testapp.New](https://github.com/catch-admin/go-core/blob/main/tests/testapp/testapp.go) 注册测试所需的插件，通过公开接口验证行为。宿主装配和应用会话隔离测试放在根目录的 `tests/feature/`。从仓库根目录运行 `go -C plugins test ./...`。[后台插件测试](admin/tests/) · [宿主测试](../tests/feature/)

需要从零编写插件时，可以按公告示例逐个建立入口、模型、路由、处理函数和迁移，再接入宿主。[公告插件开发示例](https://github.com/catch-admin/go-core/blob/main/docs/11-dev-commands.md)
