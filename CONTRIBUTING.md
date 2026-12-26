# 参与贡献 CatchAdmin Go

欢迎为应用骨架、内置插件和管理后台贡献代码、测试与文档。一个能稳定复现问题的示例，或一处让新用户少走弯路的文档修正，都会有帮助。

## 从哪里开始

- **反馈 Bug**　可以先[搜索已有 Issue](https://github.com/catch-admin/go/issues?q=is%3Aissue)。提交 [Bug 反馈](https://github.com/catch-admin/go/issues/new?template=bug_report.yml)时，描述遇到的问题即可。版本、复现步骤和运行环境都可以选填。
- **提出功能建议**　在[功能建议](https://github.com/catch-admin/go/issues/new?template=feature_request.yml)里写下你的想法即可。涉及新依赖、数据库结构或公共接口的较大改动，建议先讨论方案。
- **修复小问题**　文档勘误、小范围修复和测试补充可以直接发起 Pull Request（PR）。
- **报告安全漏洞**　请按[安全政策](SECURITY.md)私下联系维护者，避免公开披露细节。

如果模板不合适，也可以[新建空白 Issue](https://github.com/catch-admin/go/issues/new) 自由描述。公开提交前请移除密码、令牌和个人信息。

## 哪些功能适合放进骨架

优先考虑多个项目都能直接使用的能力，例如改进角色授权、文件管理、监控体验和后台公共组件。新增依赖时，请说明现有工具无法满足的需求。

商城、CRM、工单系统等业务功能适合做成[独立插件](https://go.catchadmin.com/docs/plugins/create/)。客户专属流程和配置留在业务项目中。

| 修改内容 | 代码位置 |
| --- | --- |
| 应用启动、公共路由 | [bootstrap/](bootstrap/)、[routes/](routes/) |
| 认证、管理员、角色与菜单 | [plugins/admin/](plugins/admin/) |
| 系统设置、字典、文件与通知 | [plugins/system/](plugins/system/) |
| 监控与审计 | [plugins/monitor/](plugins/monitor/) |
| 公共布局、组件与请求工具 | [frontend/](frontend/) |

插件的页面放在各自的 `web/pages/`，测试放在各自的 `tests/`。动手前可参考[插件约定](plugins/README.md)、[后台前端说明](frontend/README.md)和[开发指引](AGENTS.md)。

## 本地开发

1. Fork [catch-admin/go](https://github.com/catch-admin/go)，将自己的副本克隆到本地。以下命令都在仓库根目录执行。
2. 从最新的 `main` 创建分支，例如 `git switch -c fix/file-folder-move`。
3. 按[快速开始](README.md#快速开始)准备环境。已有源码时，运行 `go run . catch:install`，使用独立的开发数据库。后续启动用 `npm run dev`。

修改 Go 文件后运行 `gofmt`。更改插件接口时，同步核对 `operations.go`，重新生成对应的前端类型。例如修改系统插件后，运行 `go run . catch:gen:types --plugin=system --json`，检查并提交生成的差异。新增界面文案时同步更新中英文语言文件。

## 如何验证

按改动范围选择检查。应用和 `plugins/` 各有一个 Go 模块，根目录的 `go test ./...` 只覆盖应用模块。

| 改动范围 | 在仓库根目录执行 |
| --- | --- |
| 应用骨架 | `go test ./...`、`go vet ./...` |
| 单个内置插件，以系统插件为例 | `go -C plugins test ./system/...`、`go -C plugins vet ./system/...` |
| 跨插件改动 | `go -C plugins test ./...`、`go -C plugins vet ./...` |
| 管理后台和插件页面 | `pnpm --dir frontend run build`、`pnpm --dir frontend run lint`、`pnpm --dir frontend run test:access` |
| Inertia 页面 | `npm run types:check`、`npm run build` |

- 修复 Bug 时，尽量补一个能复现原问题的回归测试。权限相关改动要覆盖受限账号。
- 涉及查询、迁移或事务时，分别用 MySQL 和 PostgreSQL 验证。将 `DATABASE_URL` 指向独立测试实例，测试账号需有建库权限。队列集成测试按需设置 `LARAVEL_TEST_REDIS_URL`。
- 全新安装后，先构建后台再运行 lint，构建会生成 ESLint 需要的 `.auto-import.json`。

## 提交与评审

一个 PR 尽量解决一个问题。提交信息写明改动目的，例如 `fix: 修复文件列表切换目录后未刷新的问题`、`docs: 补充 Docker 启动说明`。

提交前用 `git diff --cached` 检查暂存内容。请排除密钥、真实数据、日志和本地配置。联调独立插件时，也请排除仅供本地使用的插件注册和依赖变更。

将分支推送到自己的副本，向本仓库的 `main` 提交 PR。说明改动前后的行为、兼容性影响和测试结果。未能验证的场景请注明原因。修改界面时可附脱敏截图。

项目许可见 [Apache License 2.0](LICENSE)。引入第三方代码或素材时，请注明来源并保留相应的许可和版权声明。
