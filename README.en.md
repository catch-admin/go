<div align="center">
  <h1>
    <img src="frontend/src/assets/images/common/logo.png" width="84" alt="" align="middle"><br>
    CatchAdmin Go
  </h1>
  <p><a href="README.md">简体中文</a> | <strong>English</strong></p>
  <p>Build Go admin panels with plugins, multilingual support, and AI-assisted development.</p>
  <a href="https://go.catchadmin.com/">Website</a> |
  <a href="https://go.catchadmin.com/#demo">Permissions demo</a> |
  <a href="https://go.catchadmin.com/docs/">Documentation</a> |
  <a href="#quick-start">Quick start</a> |
  <a href="https://go.catchadmin.com/docs/plugins/create/">Plugin development</a> |
  <a href="#ai-assisted-development">AI-assisted development</a> |
  <a href="#screenshots">Screenshots</a> |
  <a href="https://github.com/JaguarJack/catch-admin">PHP edition</a>
</div>

<p align="center">
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27"></a>
  <a href="frontend/package.json"><img src="https://img.shields.io/badge/Vue-3-42B883?style=for-the-badge&logo=vuedotjs&logoColor=white" alt="Vue 3"></a>
  <a href="frontend/package.json"><img src="https://img.shields.io/badge/Element_Plus-2-409EFF?style=for-the-badge" alt="Element Plus 2"></a>
  <a href="frontend/vite.config.ts"><img src="https://img.shields.io/badge/Vite-8-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite 8"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/Apache-2.0-D22128?style=for-the-badge&logo=apache&logoColor=white" alt="Apache 2.0"></a>
</p>

## Overview

CatchAdmin Go is an open-source admin framework built with **Laravel for Go and Vue 3**. Use it to build content management systems, CRM applications, and tools that automate office workflows. The Vue frontend communicates with the Go backend through an API.

CatchAdmin Go includes plugins for [access control](plugins/admin/README.md), [system administration](plugins/system/README.md), and [monitoring](plugins/monitor/README.md). Each plugin keeps its Go endpoints, database migrations, menus, permissions, translations, and Vue pages together.

## Tech stack

| Layer | Technologies |
| --- | --- |
| Backend | Go 1.27, Laravel for Go |
| Frontend | Vue 3, TypeScript, Vue Router, Pinia |
| UI | Element Plus, Tailwind CSS |
| Build tools | Vite, pnpm |
| Databases | SQLite, MySQL, PostgreSQL |

## Features

- ☑️ **Admin accounts** — Assign administrators to departments, positions, and roles.
- ☑️ **Role-based access control** — Control which menus, buttons, and API endpoints each role can access.
- ☑️ **Data permissions** — Restrict visible records by department and set read and write permissions for individual fields.
- ☑️ **[Localization](https://go.catchadmin.com/docs/backend/i18n/)** — Simplified Chinese and English are built in. The Go API and Vue pages share each plugin's translations.
- ☑️ **System settings** — Customize the admin panel name, logo, login page, and CAPTCHA.
- ☑️ **Data dictionaries** — Manage shared options such as statuses and categories in one place.
- ☑️ **File management** — Organize uploads in folders and control who can preview or download private attachments.
- ☑️ **Excel imports and exports** — Track jobs, download exports, and use error reports to correct failed imports.
- ☑️ **In-app notifications** — View notifications and mark them as read.
- ☑️ **Scheduled tasks** — Set schedules and review past runs.
- ☑️ **Monitoring** — Check online users, server health, cache connections, and queue backlogs.
- ☑️ **Audit logs** — Search login and activity logs, configure audit rules, and investigate unusual events.
- ☑️ **Plugin management** — Inspect dependencies, menus, and permissions. Enable or disable plugins as needed.
- ☑️ **[Plugin development](https://go.catchadmin.com/docs/plugins/create/)** — Create plugins from the command line or install a specific version from GitHub.
- ☑️ **[CRUD generation](https://go.catchadmin.com/docs/practice/project/)** — Define fields to generate database migrations, Go endpoints, Vue list views, and forms.
- ☑️ **API documentation** — Generate TypeScript types and OpenAPI documentation from Go request and response types.
- ☑️ **[AI-assisted development](#ai-assisted-development)** — Give coding agents project conventions and step-by-step instructions through `AGENTS.md` and Skills.

## Project structure

```text
├─ bootstrap/        # Application startup and configuration
├─ routes/           # Shared routes
├─ plugins/          # Application plugins
│  ├─ plugins.go     # Plugin registry
│  ├─ admin/         # Administrators, roles, departments, and permissions
│  ├─ system/        # Settings, files, notifications, and tasks
│  └─ monitor/       # System monitoring and security audits
└─ frontend/         # Vue layouts, routing, and shared components
```

In each plugin's [plugin.go](plugins/README.md), use `Manifest` to declare metadata, dependencies, and permissions. Use `Plugin` to register routes, migrations, and other capabilities. Declare plugin-specific npm dependencies in `web/package.json` and commit it with the plugin. Keep the plugin's pages in `web/pages/` and shared layouts and components in [frontend/src/](frontend/README.md).

## Quick start

### Install with a coding agent (recommended)

Give this prompt to Codex, Claude Code, or another coding agent that can access the internet and run commands in your terminal. The agent will ask whether you want to use Docker, check your environment, install missing dependencies, and start the admin panel.

```text
Follow this guide to install and start CatchAdmin Go.
https://go.catchadmin.com/install.md
```

[Installation guide](https://go.catchadmin.com/install/) · [Markdown version](https://go.catchadmin.com/install.md)

### Prerequisites

- Go 1.27 or later
- Node.js 22.18+ (22.x), 24.11+ (24.x), or 26+, with npm and pnpm 12.26.0 or later
- SQLite (compiled into the Go application), MySQL, or PostgreSQL

For local development, choose SQLite in the web or command-line installer. The default database file is `storage/database/catchadmin.sqlite`. To add SQLite to an existing project, upgrade CatchAdmin Core to `v0.2.2` or later in both the application and plugin modules. Then register `sqlite.Driver` from `go.laravel.com/db/sqlite` in the `Drivers` list in `bootstrap/app.go`.

For an unattended installation with SQLite, you can set `DATABASE_URL=sqlite:storage/database/catchadmin.sqlite`. The installer does not copy this environment variable into `.env`, so pass the same value to your web server, queue workers, and scheduler. The Docker Compose setup uses PostgreSQL.

### Install CatchAdmin Go

```sh
go run go.catchadmin.com/create@latest demo
```

Run this command in an interactive terminal. Once the download finishes, choose the web installer, the command-line installer, or the option to download the source code only.

Press Enter to use the web installer and keep the terminal open. The installer opens your browser when the page is ready. If it doesn't open, visit the URL printed in the terminal. Follow the prompts to configure the database and create a super admin account.

If you already have the source code and haven't configured the application, run `go run .` from the project root and open the [local installer](http://127.0.0.1:8000/install). To use the command-line wizard, run `go run . catch:install`.

After an interactive local installation, `catch:install` starts the development services with `laravel dev` or, if the Laravel CLI is unavailable, `npm run dev`. Press Ctrl+C to stop the services. To use the command-line wizard without starting the services, append `--no-dev` to the `create` or `catch:install` command.

### Local development

To restart the development services, run the following command from the project directory. If a parent directory contains a `go.work` file for another project, run `export GOWORK=off` in your terminal first.

```sh
npm run dev
```

You can also run `laravel dev` with the Laravel CLI. Vite opens the [admin login page](http://localhost:8008/#/auth/login) by default. If Vite uses another port, append `/#/auth/login` to the URL it prints. Sign in with the account you created during installation.

The installer creates `.env` in the project root and `frontend/.env.local` for the admin panel. `APP_LOCALE` and `APP_FALLBACK_LOCALE` set the default and fallback locales. Both default to `zh-CN`. The application already registers Chinese and English translations, so you can skip `lang:publish` on a fresh installation.

To change the login URL, set `VITE_ADMIN_LOGIN_PATH=/console/sign-in` in `frontend/.env.local`. Restart the development services or rebuild the admin panel, then visit `/#/console/sign-in`. The admin API prefix is still controlled by `CATCHADMIN_ROUTE_PREFIX` and `VITE_ADMIN_ROUTE_PREFIX`.

### Run with Docker

With Docker and Docker Compose installed, run these commands to try the admin panel.

```sh
git clone https://github.com/catch-admin/go.git demo
cd demo
./up.sh
```

Open the login URL printed at the end of the script. The Docker script in this repository uses port `8008` by default.

See the [plugin development guide](plugins/README.md) for examples of plugin entry points and dependencies. Core `v0.2.2` supports `Manifest.Dependencies` and remains compatible with `Manifest.Requires`.

## AI-assisted development

- ☑️ **[AGENTS.md](AGENTS.md)** — Describes the project structure, coding conventions, and test commands. [CLAUDE.md](CLAUDE.md) points to the same guide.
- ☑️ **[Laravel for Go Skills](.agents/skills/)** — Eight built-in skills cover routing, databases, form validation, authentication, queues, testing, and more.
- ☑️ **[CatchAdmin Skills](https://github.com/catch-admin/go-core/tree/main/skills)** — Cover plugins, CRUD, API contracts, the Vue admin panel, permissions, testing, Excel, attachments, data dictionaries, and scheduled tasks.

Run this command from the project root in your local development environment to install or update CatchAdmin Skills in `.agents/skills/`.

```sh
go run . catch:agent:init
```

[Example task for a coding agent](https://go.catchadmin.com/blog/go-ai-development/)

> Add a title filter to the announcements list. Check the existing implementation first and reuse the filtering logic. Add Chinese and English translations and tests for department-level data permissions.

## Documentation and support

[Installation](https://go.catchadmin.com/docs/start/install/) · [Docker configuration](https://go.catchadmin.com/docs/start/docker/) · [CLI commands](https://go.catchadmin.com/docs/tools/commands/) · [Testing guide](https://github.com/catch-admin/go-core/blob/main/docs/07-testing.md) · [Report an issue](https://github.com/catch-admin/go/issues)

## License

[Apache License 2.0](LICENSE)

## Screenshots

| Admin login | Role permissions |
| :---: | :---: |
| ![Admin login](docs/images/login.png) | ![Role permissions](docs/images/role-permissions.png) |
| **Plugin management** | **System settings** |
| ![Plugin management](docs/images/plugin-details.png) | ![System settings](docs/images/system-settings.png) |
