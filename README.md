<div align="center">
  <h1>
    <img src="frontend/src/assets/images/common/logo.png" width="84" alt="" align="middle"><br>
    CatchAdmin Go
  </h1>
  <p><strong>简体中文</strong> | <a href="README.en.md">English</a></p>
  <p>快速搭建 Go 管理后台，支持插件扩展、多语言和 AI 辅助开发</p>
  <a href="https://go.catchadmin.com/">官网</a> |
  <a href="https://go.catchadmin.com/#demo">权限演示</a> |
  <a href="https://go.catchadmin.com/docs/">开发文档</a> |
  <a href="#快速开始">快速开始</a> |
  <a href="https://go.catchadmin.com/docs/plugins/create/">插件开发</a> |
  <a href="#ai-辅助开发">AI 辅助开发</a> |
  <a href="#项目预览">项目预览</a> |
  <a href="https://github.com/JaguarJack/catch-admin">PHP 版</a>
</div>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27"></a>
  <a href="frontend/package.json"><img src="https://img.shields.io/badge/Vue-3-42B883?style=for-the-badge&logo=vuedotjs&logoColor=white" alt="Vue 3"></a>
  <a href="frontend/package.json"><img src="https://img.shields.io/badge/Element_Plus-2-409EFF?style=for-the-badge" alt="Element Plus 2"></a>
  <a href="frontend/vite.config.ts"><img src="https://img.shields.io/badge/Vite-8-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite 8"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Apache-2.0-D22128?style=for-the-badge&logo=apache&logoColor=white" alt="Apache 2.0"></a>
</p>

## 介绍

CatchAdmin Go 是基于 **Laravel for Go 和 Vue 3** 的开源后台管理框架，采用前后端分离与插件化架构，适合搭建 CMS、CRM、OA 等管理系统。

项目内置[权限管理](plugins/admin/README.md)、[系统管理](plugins/system/README.md)和[系统监控](plugins/monitor/README.md)三个插件。每个插件独立管理 Go 接口、数据库迁移、菜单权限、语言包和 Vue 页面。

## 技术栈

| 分类 | 技术 |
| --- | --- |
| 后端 | Go 1.27、Laravel for Go |
| 前端 | Vue 3、TypeScript、Vue Router、Pinia |
| UI | Element Plus、Tailwind CSS |
| 构建 | Vite、pnpm |
| 数据库 | SQLite、MySQL、PostgreSQL |

## 核心功能

- ☑️ **账号管理**　维护管理员账号，分配部门、岗位和角色。
- ☑️ **角色权限**　按角色分配菜单、按钮和接口权限。
- ☑️ **数据权限**　按部门限定可见记录，按字段控制读写权限。
- ☑️ **[多语言](https://go.catchadmin.com/docs/backend/i18n/)**　内置简体中文和英文，Go 接口和 Vue 页面共用插件语言包。
- ☑️ **系统配置**　自定义后台名称、Logo、登录页和验证码。
- ☑️ **数据字典**　统一维护业务状态、分类等常用选项。
- ☑️ **文件管理**　按目录管理上传文件，控制私有附件的预览和下载权限。
- ☑️ **Excel 导入导出**　查看任务记录，下载导出结果和导入纠错文件。
- ☑️ **站内通知**　查看消息，标记已读。
- ☑️ **定时任务**　设置执行计划，查看运行记录。
- ☑️ **系统监控**　查看在线用户、服务器状态、缓存连接和队列积压。
- ☑️ **日志审计**　查询登录和操作日志，配置审计规则，处理异常事件。
- ☑️ **插件管理**　查看插件依赖、菜单和权限，按需启用或停用插件。
- ☑️ **[插件扩展](https://go.catchadmin.com/docs/plugins/create/)**　用命令行创建业务插件，或从 GitHub 按版本安装插件。
- ☑️ **[代码生成](https://go.catchadmin.com/docs/practice/project/)**　根据字段配置生成数据库迁移、Go 接口、Vue 列表和表单。
- ☑️ **接口文档**　从 Go 请求和响应类型生成 TypeScript 类型和 OpenAPI 文档。
- ☑️ **[AI 辅助开发](#ai-辅助开发)**　通过 `AGENTS.md` 和 Skills 为编程助手提供项目规范和开发步骤。

## 项目结构

```text
├─ bootstrap/        # 应用启动与配置
├─ routes/           # 公共路由
├─ plugins/          # 业务插件
│  ├─ plugins.go     # 插件注册清单
│  ├─ admin/         # 管理员、角色、部门和权限
│  ├─ system/        # 系统配置、文件、通知和任务
│  └─ monitor/       # 系统监控和安全审计
└─ frontend/         # Vue 后台布局、路由和公共组件
```

新插件在 [plugin.go](plugins/README.md) 中用 `Manifest` 声明基本信息、依赖和权限，用 `Plugin` 注册路由、迁移等能力。插件专用的 npm 依赖写入 `web/package.json` 并随插件提交。业务页面放在各插件的 `web/pages/` 目录，公共布局和组件放在 [frontend/src/](frontend/README.md)。

<a id="catchadmin-后台管理"></a>

## 快速开始

### 用 Agent 安装（推荐）

将下面的指令复制给能联网、能操作本机终端的 Codex、Claude Code 等编程助手。Agent 会先询问是否使用 Docker，再检查环境、补齐依赖并启动后台。

```text
请按以下指南安装并启动 CatchAdmin Go
https://go.catchadmin.com/install.md
```

[查看安装指南](https://go.catchadmin.com/install/) · [Markdown 原文](https://go.catchadmin.com/install.md)

### 环境准备

- Go 1.27+
- Node.js 22.18+（22.x）、24.11+（24.x）或 26+，npm、pnpm 12.26.0+
- SQLite 随 Go 应用编译，也可使用 MySQL 或 PostgreSQL

本地开发可在网页或命令行安装向导中选择 SQLite，默认文件为 `storage/database/catchadmin.sqlite`。已有项目接入 SQLite 时，将宿主和插件模块的 Core 依赖同步升级到 `v0.2.2` 或更高版本，并在 `bootstrap/app.go` 的 `Drivers` 中注册 `go.laravel.com/db/sqlite` 的 `sqlite.Driver`。

无人值守安装可设置 `DATABASE_URL=sqlite:storage/database/catchadmin.sqlite`。通过进程提供的地址不会写入 `.env`，请为后续的 Web、队列和调度进程设置相同的值。Compose 继续使用 PostgreSQL。

### 安装

```sh
go run go.catchadmin.com/create@latest demo
```

在本地交互终端中，下载完成后可选择网页安装、命令行安装或仅下载源码。按回车默认选择网页安装。请保持终端运行，安装页就绪后创建器会自动打开浏览器。若未打开，请访问终端显示的安装地址。按提示配置数据库并创建超级管理员。

如果已下载源码且尚未配置应用，在项目根目录运行 `go run .`，再访问[本机安装页](http://127.0.0.1:8000/install)。也可以运行 `go run . catch:install` 进入命令行向导。

本地交互安装成功后，`catch:install` 自动运行 `laravel dev`，未安装 Laravel CLI 时运行 `npm run dev`。按 Ctrl+C 停止服务。只想完成安装时，给 `create` 或 `catch:install` 追加 `--no-dev`，使用命令行向导且不启动开发服务。

### 本地开发

需要再次启动时，进入项目目录运行以下命令。若上级目录有其他项目的 `go.work`，先在当前终端执行 `export GOWORK=off`。

```sh
npm run dev
```

也可使用 Laravel CLI 运行 `laravel dev`。Vite 默认打开 [后台登录页](http://localhost:8008/#/auth/login)。如果 Vite 显示其他端口，请在它打印的地址后加上 `/#/auth/login`，使用安装时创建的账号登录。

安装向导会生成根目录的 `.env` 和后台的 `frontend/.env.local`。默认语言和回退语言由 `APP_LOCALE`、`APP_FALLBACK_LOCALE` 控制，模板均设为 `zh-CN`。骨架已注册中英文语言文件，首次安装无需运行 `lang:publish`。

要更换后台登录页地址，可在 `frontend/.env.local` 中设置 `VITE_ADMIN_LOGIN_PATH=/console/sign-in`，重启开发服务或重新构建后台后访问 `/#/console/sign-in`。后台 API 前缀仍由 `CATCHADMIN_ROUTE_PREFIX` 和 `VITE_ADMIN_ROUTE_PREFIX` 控制。

### 用 Docker 启动

安装 Docker 和 Docker Compose 后，可直接运行以下命令体验后台。

```sh
git clone https://github.com/catch-admin/go.git demo
cd demo
./up.sh
```

打开脚本最后打印的登录地址。当前源码的 Docker 脚本默认使用 `8008` 端口。

插件入口和依赖示例见[插件开发约定](plugins/README.md)。Core `v0.2.2` 支持 `Manifest.Dependencies`，也兼容已有的 `Manifest.Requires`。

## AI 辅助开发

- ☑️ **[AGENTS.md](AGENTS.md)**　项目自带目录说明、编码约定和测试命令，[CLAUDE.md](CLAUDE.md) 引用同一份指引。
- ☑️ **[Laravel for Go Skills](.agents/skills/)**　内置 8 个 Skills，涵盖路由、数据库、表单校验、认证、队列和测试等。
- ☑️ **[CatchAdmin Skills](https://github.com/catch-admin/go-core/tree/main/skills)**　覆盖插件、CRUD、接口契约、Vue 后台、权限、测试，以及 Excel、附件、字典与定时任务。

在本地开发环境的项目根目录运行以下命令，在 `.agents/skills/` 中安装或更新 CatchAdmin Skills。

```sh
go run . catch:agent:init
```

[给 AI 助手的任务示例](https://go.catchadmin.com/blog/go-ai-development/)

> 给公告列表增加标题搜索。先检查已有实现，复用现有筛选逻辑，补充中英文文案和部门数据权限测试。

## 相关文档

[安装指南](https://go.catchadmin.com/docs/start/install/) · [Docker 配置](https://go.catchadmin.com/docs/start/docker/) · [常用命令](https://go.catchadmin.com/docs/tools/commands/) · [测试指南](https://github.com/catch-admin/go-core/blob/main/docs/07-testing.md) · [问题反馈](https://github.com/catch-admin/go/issues)

## 版权

[Apache 2.0 许可证](LICENSE)

<a id="系统预览"></a>

## 项目预览

| 管理员登录 | 角色权限 |
| :---: | :---: |
| ![管理员登录](docs/images/login.png) | ![角色权限](docs/images/role-permissions.png) |
| **插件管理** | **系统配置** |
| ![插件管理](docs/images/plugin-details.png) | ![系统配置](docs/images/system-settings.png) |
