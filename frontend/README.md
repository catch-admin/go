<p align="center">
  <img src="src/assets/images/common/logo.png" width="84" alt="CatchAdmin">
</p>
<h1 align="center">CatchAdmin UI</h1>
<p align="center">CatchAdmin 的 Vue 3 管理后台，提供动态菜单、操作权限和可复用的业务组件。</p>
<p align="center">
  <a href="package.json"><img src="https://img.shields.io/badge/Vue-3-16855B" alt="Vue 3"></a>
  <a href="tsconfig.json"><img src="https://img.shields.io/badge/TypeScript-3178C6" alt="TypeScript"></a>
  <a href="package.json"><img src="https://img.shields.io/badge/Element_Plus-2-2276C9" alt="Element Plus 2"></a>
  <a href="vite.config.ts"><img src="https://img.shields.io/badge/Vite-8-6554C0" alt="Vite 8"></a>
</p>
<p align="center">
  <a href="../README.md">项目首页</a> · <a href="#本地启动">本地启动</a> · <a href="#前端架构">前端架构</a> · <a href="#组件与-hooks">组件与 Hooks</a> · <a href="#开发插件页面">开发插件页面</a>
</p>

`frontend/` 提供所有插件共用的布局、路由、请求和状态管理。业务页面跟随插件存放在 `plugins/<id>/web/`。例如，修改角色权限弹窗时打开 [Admin 的角色表单](../plugins/admin/web/pages/role/form.vue)，调整所有列表的工具栏时打开[公共表格组件](src/components/core/tables/)。

[![给日志审计员分配菜单和操作权限](../docs/images/role-permissions.png)](../docs/images/role-permissions.png)

## 本地启动

使用 Docker 启动了[完整项目](../README.md#用-docker-启动)时，Vue 服务已经就绪。手动开发时，先按[本地开发指南](../README.md#本地开发)启动 Go 服务并创建管理员。保留与 `frontend/` 同级的 `plugins/` 目录，Vite 会从中查找页面和组件。

使用 Node.js 22.12 或更高的 22.x 版本和 pnpm 12.26.0。在仓库根目录执行以下命令。

```sh
cd frontend
if [ ! -f .env.local ] && [ ! -f .env ]; then
    cp .env.example .env.local
    node -e 'console.log("VITE_LOCK_ENCRYPT_KEY=" + require("node:crypto").randomUUID())' >> .env.local
fi
pnpm install --frozen-lockfile
pnpm dev
```

打开 Vite 打印的地址，在末尾加上 `/#/auth/login`。[.env.example](.env.example) 和 Core `v0.2.0` 全新安装时生成的 `.env.local` 均默认使用端口 `8008`。以后在 `frontend/` 目录运行 `pnpm dev` 即可。

### 手动安装插件依赖

插件作者在 `plugins/<id>/web/package.json` 中声明 npm 包及版本，随插件提交这份文件。[pnpm 工作区](pnpm-workspace.yaml)会读取这些清单。手动接入带有前端依赖的插件时，在 **`frontend/` 目录**执行以下命令，将 `announcement` 换成插件 ID。

```sh
pnpm --filter ../plugins/announcement/web --fail-if-no-match install --no-frozen-lockfile --ignore-scripts
```

安装命令会更新当前目录的 `pnpm-lock.yaml`。业务项目应保存这份锁文件，后续部署时执行 `pnpm install --frozen-lockfile`。

### 环境变量

默认值见 [.env.example](.env.example)。在 `.env.local` 覆盖本地配置后重启 Vite。`VITE_` 变量会暴露给浏览器，请勿在其中存放服务端密钥。

| 变量 | 模板值 | 用途 |
| --- | --- | --- |
| `VITE_APP_NAME` | `CatchAdmin` | 系统名称的初始值 |
| `VITE_PORT` | `8008` | 开发服务器端口 |
| `VITE_BASE_URL` | `/` | 前端静态资源的公共路径 |
| `VITE_ADMIN_ROUTE_PREFIX` | `/admin` | 后台 API 前缀，与 Go 的 `CATCHADMIN_ROUTE_PREFIX` 保持一致。设为 `/` 时需自行配置开发代理 |
| `VITE_ADMIN_LOGIN_PATH` | `/auth/login` | 登录页面路径，不包含域名、`#` 和查询参数 |
| `VITE_ADMIN_PROXY_TARGET` | `http://127.0.0.1:8000` | Vite 开发时转发后台请求的目标地址 |

### 自定义登录入口

在 `.env.local` 设置 `VITE_ADMIN_LOGIN_PATH=/console/sign-in`，重启 Vite 后访问当前站点的 `/#/console/sign-in`。生产环境修改后重新构建并发布前端。路径各段支持英文字母、数字、下划线和短横线，请避开插件和菜单已有路径。

默认入口和自定义入口使用相同的访问规则。游客访问根路径、后台内页、注册页和未知地址时显示前端 404。插件声明的公开页面仍可访问。主动退出和登录过期仍按路由名跳到当前入口。自定义路径后，原地址不再保留。

浏览器可以读取登录路径。此设置仅控制前端导航，API 地址和后端鉴权保持不变。

## 前端架构

[main.ts](src/main.ts) 创建 Vue 应用，安装 Pinia、Vue Router、全局指令、错误处理和国际化。页面使用 TypeScript 和 Element Plus，样式由 Tailwind CSS 和 SCSS 提供。

```mermaid
flowchart TD
    Plugin["插件 web/route.ts"] -->|isPublic 为 true| Static["公开路由"]
    Plugin -->|默认需要登录| Routes["注册动态路由"]
    Info["登录后获取 user/info"] --> Menus["menus 可见菜单"]
    Info --> Actions["actions 操作权限"]
    Menus --> Routes
    Static --> Router["Vue Router"]
    Routes --> Router
    Router --> Page["加载 Vue 页面"]
    Actions --> Buttons["控制页面操作"]
    Page --> Buttons
```

| 目录 | 职责 |
| --- | --- |
| [src/views/](src/views/) · [src/components/core/](src/components/core/) | 异常页、公共布局和组件 |
| [src/router/](src/router/) | 静态路由、登录检查、菜单转换与页面加载 |
| [src/store/modules/](src/store/modules/) | 用户、菜单、标签页和系统配置等 Pinia 状态 |
| [src/api/](src/api/) · [src/utils/http/](src/utils/http/) | 公共接口与基于 Axios 的后台请求封装 |
| [src/hooks/core/](src/hooks/core/) | 列表、弹窗、提交和操作权限等组合式函数 |
| [src/config/](src/config/) · [src/locales/](src/locales/) | 系统默认配置和多语言文案 |
| [plugins/admin/web/](../plugins/admin/web/) | 登录、工作台、个人中心、角色和部门等页面 |

### 从菜单到接口

用「权限管理 → 角色管理」可以看到同一个功能在三处使用的路径。

| 位置 | 默认值 | 由谁处理 |
| --- | --- | --- |
| 浏览器地址 | `/#/system/role` | [Vue Router](src/router/index.ts) 使用 Hash 路由 |
| 菜单组件标识 | `/plugins/admin/role` | [ComponentLoader](src/router/core/ComponentLoader.ts) 匹配 [role/index.vue](../plugins/admin/web/pages/role/index.vue) |
| 列表接口 | `GET /admin/roles` | [getRoles()](../plugins/admin/web/api.ts) 调用 `adminRequest`，由 [Go 路由](../plugins/admin/routes/admin.go)接收 |

登录后，[路由守卫](src/router/guards/beforeEach.ts)请求 `GET /admin/user/info`。[MenuProcessor](src/router/core/MenuProcessor.ts) 合并当前账号的菜单和内置页面，[RouteRegistry](src/router/core/RouteRegistry.ts) 注册动态路由。页面通过 `useAction()` 检查操作权限，Go 后端独立校验接口请求。

## 组件与 Hooks

| 组件 | 适用场景 |
| --- | --- |
| [AdminSearchBar](src/components/core/forms/admin-search-bar/index.vue) | 根据字段配置生成搜索条件 |
| [AdminTable](src/components/core/tables/admin-table/index.vue) | 展示表格数据和自定义列 |
| [AdminTablePanel](src/components/core/tables/admin-table-panel/index.vue) | 将表格、工具栏、树形展开和可选的 Excel 操作组合在一起 |
| [AdminForm](src/components/core/forms/admin-form/index.vue) | 根据字段定义渲染表单控件 |
| [AdminFormDialog](src/components/core/forms/admin-form-dialog/index.vue) | 在弹窗中完成表单校验和提交 |

[角色列表](../plugins/admin/web/pages/role/index.vue)用 [useAsyncList](src/hooks/core/useAsyncList.ts) 管理加载、失败和刷新，用 [useFormDialog](src/hooks/core/useFormDialog.ts) 打开新增或编辑表单，用 [useRowAction](src/hooks/core/useRowAction.ts) 处理删除确认和重复点击。

例如，在[角色表格](../plugins/admin/web/pages/role/table.vue)中控制「新增角色」操作，可以直接复用后台下发的权限键。

```ts
import { computed } from 'vue'
import { useAction } from '@/hooks/core/useAction'

const { hasAction } = useAction()
const canCreate = computed(() => hasAction('permission.roles.store'))
```

## 开发插件页面

1. **创建页面**。在 `plugins/<id>/web/pages/` 下创建页面，目录入口用 `index.vue`。通过 `@/` 引用宿主的 `frontend/src/`，用相对路径引用插件自己的文件。
2. **声明入口**。需要菜单授权的页面在 `plugin.go` 的 `Manifest.Menus` 中声明。通用页面在插件的 [web/route.ts](../plugins/admin/web/route.ts) 中声明，默认登录后可访问。游客可访问的顶层路由设置 `meta.isPublic: true`。[宿主](src/router/routes/pluginRoutes.ts)自动收集各插件的路由。
3. **调用接口**。在 `web/api.ts` 中使用 [adminRequest](src/utils/http/index.ts)。查询参数放在 `params`，请求体放在 `data`。后台前缀和登录令牌由请求层统一处理。
4. **同步类型**。Go 接口契约变化后，在仓库根目录执行 `go run . catch:gen:types --plugin=admin --json`，将 `admin` 换成自己的插件 ID。生成结果写入插件的 `web/types/api.generated.ts`。

跨插件共享的 Vue 组件放在 `web/components/public/`。命名、按需导入和分页约定见[插件开发指南](../plugins/README.md#前端页面与路由)。

- [顶栏入口](../plugins/README.md#插件顶栏入口)放在插件的 `web/header.vue`。[AdminHeader](src/components/core/layouts/admin-header/index.vue) 在语言切换和通知之间挂载入口。入口只做权限判断和按钮展示，面板在首次打开时异步加载。
- 接收 POST 事件流时使用 [adminRequest.stream](src/utils/http/index.ts)。传入 `{ url, data, signal }`，取得 `ReadableStream<Uint8Array>` 后交给 SSE 解析器。调用示例见[流式请求文档](https://go.catchadmin.com/docs/frontend/request/#接收流式响应)。

## 检查与构建

在 `frontend/` 目录执行以下命令。

| 命令                | 用途                                              |
| ------------------- | ------------------------------------------------- |
| `pnpm test:access`  | 运行宿主与插件的前端测试                          |
| `pnpm lint`         | 依次检查宿主和插件的前端代码                      |
| `pnpm lint:plugins` | 仅检查插件的前端代码和测试                        |
| `pnpm build`        | 用 Vite 构建到 `dist/`，随后用 `vue-tsc` 检查类型 |

测试入口自动发现 `frontend/tests/*.test.mjs` 和各插件 `web/`、`tests/` 下的 `*.test.mjs`，包括插件的子目录。所有测试都从 `frontend/` 运行，共用宿主的 TypeScript 加载器和语言包。

插件检查使用宿主的 ESLint 和 Prettier 配置，覆盖 `plugins/*/web/` 的源码和插件前端测试，跳过生成的 `web/types/api.generated.ts`。按目录发现插件，无需在宿主逐个注册。安装或移除插件后重新运行命令即可。

将 `frontend/dist/` 部署到静态站点，并将同源的后台 API 请求转发到 Go 服务。插件页面、路由和组件随前端发布，修改这些文件后需要重新构建。停用 Go 插件后，已发布的前端路由仍会注册，相关接口返回 404。

## 许可证

前端与宿主共用 [Apache 2.0 许可证](../LICENSE)。
