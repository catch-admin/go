# CatchAdmin Go

这是基于 Laravel for Go 和 CatchAdmin Core 的应用骨架。命令从仓库根目录执行，`<id>` 替换为实际插件 ID。安装见[快速开始](README.md#快速开始)，`npm run dev` 启动 Go 服务、队列和 Vue 后台。

## 项目结构

- [bootstrap/app.go](bootstrap/app.go) 加载 [plugins/plugins.go](plugins/plugins.go) 中的插件。业务代码、迁移、测试和页面放在 `plugins/<id>/`。
- [Admin](plugins/admin/README.md) 管认证、组织和权限，[System](plugins/system/README.md) 管配置、字典、文件、通知和任务，[Monitor](plugins/monitor/README.md) 管监控和审计。
- Vue 后台页面放在 `plugins/<id>/web/pages/`，公共组件、Hooks 和请求客户端在 [frontend/src/](frontend/src/)。[Inertia 页面](resources/js/pages/) 使用 React，开发服务用 `npm run dev:inertia`。
- 插件共用 [plugins/go.mod](plugins/go.mod)，保留宿主的 `replace plugins => ./plugins`。非内置插件在各自仓库提交。提交公共骨架时排除仅供联调的导入、`Entry()` 和依赖改动。

## 开发约定

沿用同插件的实现和[插件约定](plugins/README.md)。Core 开发命令仅在 `APP_ENV=local` 或 `testing` 下可用。

- **插件注册**　在 `plugin.go` 的 `Entry()` 中返回 `plugin.Entry`。`Manifest` 声明基本信息、依赖、菜单和权限，`Plugin` 使用 `plugin.Definition` 注册路由、命令和迁移。生成前用 `--dry-run --json` 核对写入范围。新建插件时，`catch:make:plugin` 加 `--register` 才会更新宿主清单。
- **插件依赖**　先用 `go doc go.catchadmin.com/catchadmin/plugin.Manifest` 核对当前版本的字段。Core `v0.2.2` 支持用 `Dependencies.Plugins` 声明直接依赖的插件及版本约束，用 `Dependencies.Backend` 固定第三方 Go 模块版本。已有插件可沿用 `Requires`。同一插件在两处声明时，版本约束必须一致。生成 CRUD 后核对 `resources.go` 和入口测试。
- **权限**　注册、启用和角色授权相互独立。服务端按实际动作检查权限、数据范围和字段读写。修改共享查询时核对列表、下拉和导出各自的范围。
- **接口**　保持路由名、权限键和响应兼容。后台用 `api.OK`、`api.Page`、`api.Fail` 返回结果。改动请求或响应类型时，核对所有引用它的 `operations.go`。
- **类型生成**　首次构建后台或 Go 接口契约变更后，对每个受影响的插件运行 `go run . catch:gen:types --plugin=<id> --json` 并检查差异。Vue 从 `web/types/api.generated.ts` 的 `Operations` 取类型，禁止手改生成文件。
- **数据**　优先用 Laravel Model 和查询构造器。改表时新增并注册前向迁移，保留已发布的迁移。内部字段 `deleted_at` 不对外暴露。
- **多语言**　Go 和 Vue 共用插件的 `lang/zh-CN.json` 与 `lang/en.json`。文件写相对键，调用时加插件 ID 前缀。
- **前端**　插件专用的 npm 依赖由作者在 `web/package.json` 声明并随插件提交，[手动安装](frontend/README.md)后检查宿主 `frontend/pnpm-lock.yaml`。复用[后台组件和 Hooks](frontend/README.md) 及 `adminRequest`。插件内用相对路径，跨插件显式导入用 `@plugins/<id>/web/...`，禁止用多层 `../` 跨插件。宿主公共代码用 `@/`，图片用 `@imgs/`。

## Skills

按任务选读 [.agents/skills/](.agents/skills/) 下的 `<名称>/SKILL.md`。

- 插件装配、依赖、事件、站内通知和设置页用 `catchadmin-plugin`，插件固定调度和后台计划用 `catchadmin-schedule`。
- CRUD 模板、业务资源和查询用 `catchadmin-crud`，接口契约与类型生成用 `catchadmin-api`，插件回归验证用 `catchadmin-testing`。
- Vue 后台用 `catchadmin-frontend`，菜单同步、动作授权和数据权限用 `catchadmin-permission`。
- XLSX 导入导出及任务通知用 `catchadmin-excel`，System 附件和数据字典分别用 `catchadmin-file`、`catchadmin-dictionary`。
- 缺少 CatchAdmin 技能时，用 `go list -m -f '{{.Dir}}' go.catchadmin.com/catchadmin` 定位当前 Core，直接读取其中的 `skills/` 和 `docs/README.md`。
- Laravel for Go 的 API 以当前依赖的文档为准，按 [writing-laravel-go-apps](.agents/skills/writing-laravel-go-apps/SKILL.md) 定位。宿主登录与 Policy 查 `auth-and-authorization`，原生队列与调度查 `queues-and-workflows`，Inertia React 页面查 `inertia-frontend`。

## 验证

按改动范围选择检查。宿主的 `go test ./...` 不覆盖插件模块。共享行为的测试可能在调用方插件中。

| 改动 | 命令 |
| --- | --- |
| 宿主 Go | `go test ./...`、`go vet ./...` |
| 单个插件 Go | `go -C plugins test ./<id>/...`、`go -C plugins vet ./<id>/...` |
| 跨插件 Go | `go -C plugins test ./...`、`go -C plugins vet ./...` |
| Vue 后台 | `pnpm --dir frontend run lint`、`pnpm --dir frontend run test:access`、`pnpm --dir frontend run build` |
| Inertia 页面 | `npm run types:check`、`npm run check`、`npm run build` |

- 对改动的 Go 文件运行 `gofmt`。安装、迁移或清理前确认目标环境。
- 改动查询、迁移或事务时，分别用 SQLite、MySQL 和 PostgreSQL 验证。SQLite 测试使用 `DATABASE_URL=sqlite::memory:`，多连接和子进程测试使用独立临时文件。MySQL 和 PostgreSQL 的 `DATABASE_URL` 指向独立测试环境，账号需能创建测试库。涉及 Redis 时再配置 `LARAVEL_TEST_REDIS_URL`。
- 改动权限时，用受限角色验证页面和直接 HTTP 请求，确认被拒绝的写入没有改变数据。

综合检查用 `go run . catch:check --verify --json`。加 `--plugin=<id>` 会跳过宿主和其他插件的 Go 测试，也会跳过前端测试和 Lint。

核对 `data.verification` 和 `issues`。即使退出码为 0，`partial` 仍表示有警告或跳过项。交付时说明实际结果和未覆盖项。
