#!/bin/sh
set -eu

# 容器内运行。开发镜像已带 Air 或 pnpm 时直接复用。
install_api() {
    cd /app
    (cd /src && go build -o /tmp/catchadmin .)
    if [ ! -s .env ]; then
        /tmp/catchadmin key:generate
    fi
    exec /tmp/catchadmin catch:install --skip-frontend
}

start_api() {
    cd /app
    command -v air >/dev/null || go install github.com/air-verse/air@v1.67.4
    export APP_KEY="$(sed -n 's/^APP_KEY=//p' .env)"
    cd /src
    exec air -c .air.toml \
        -build.cmd 'go build -o /app/app .' -build.entrypoint /app/app \
        -build.exclude_dir 'node_modules,web,frontend,output,work,storage,public,resources,.git,.idea' \
        -build.poll true -build.poll_interval 500
}

start_web() {
    cd /src/ui
    export PATH="/pnpm/bin:$PATH"
    if [ ! -f .env ] && [ ! -f .env.local ] && [ -f .env.example ]; then
        (
            umask 077
            set -C
            cat .env.example > .env.local
            node -e 'console.log("VITE_LOCK_ENCRYPT_KEY=" + require("node:crypto").randomUUID())' >> .env.local
        )
    fi
    command -v pnpm >/dev/null || npm install -g --prefix /pnpm pnpm@12.26.0
    {
        sha256sum package.json pnpm-lock.yaml pnpm-workspace.yaml
        for file in ../plugins/*/web/package.json; do
            if [ -f "$file" ]; then sha256sum "$file"; fi
        done
    } > /tmp/deps
    if [ ! -x node_modules/.bin/vite ] || ! cmp -s /tmp/deps node_modules/.dev-deps; then
        pnpm install --frozen-lockfile --prefer-offline --store-dir /pnpm/store
        cp /tmp/deps node_modules/.dev-deps
    fi

    # 容器内由 Vite 代理公共存储和健康检查。
    exec node --input-type=module -e '
        import { createServer } from "vite"
        const api = process.env.VITE_ADMIN_PROXY_TARGET
        const server = await createServer({ server: {
            host: "0.0.0.0", port: 8008, strictPort: true,
            proxy: { "/storage": api, "/up": api }
        } })
        await server.listen()
        server.printUrls()
    '
}

case "${1:-}" in
    install) install_api ;;
    api) start_api ;;
    web) start_web ;;
    health) exec node -e 'fetch("http://127.0.0.1:8008/api/version").then(r => r.json()).then(v => process.exit(v.laravel ? 0 : 1)).catch(() => process.exit(1))' ;;
    "") ;;
    *) echo "用法：./up.sh" >&2; exit 1 ;;
esac

# 宿主机入口
cd "$(dirname "$0")"
compose() {
    docker compose -f compose.yaml "$@"
}

if [ -z "${UI_DIR:-}" ]; then
    if [ -f web/pnpm-lock.yaml ]; then UI_DIR=web; else UI_DIR=frontend; fi
fi
if [ ! -f "$UI_DIR/pnpm-lock.yaml" ]; then
    echo "找不到 $UI_DIR/pnpm-lock.yaml，请检查前端目录。" >&2
    exit 1
fi
export UI_DIR

if [ -z "${WEB_PORT:-}" ]; then
    current=$(compose port web 8008 2>/dev/null || true)
    WEB_PORT=${current##*:}
    if [ -z "$WEB_PORT" ]; then
        WEB_PORT=8008
        while command -v lsof >/dev/null && lsof -nP -iTCP:"$WEB_PORT" -sTCP:LISTEN >/dev/null 2>&1; do
            WEB_PORT=$((WEB_PORT + 1))
        done
    fi
fi
export WEB_PORT

# 先完成安装，再启动依赖插件表的服务和定时采样。
compose up -d --wait --pull missing db
if [ -t 0 ] && [ -t 1 ]; then
    compose run --rm --no-deps api /src/up.sh install
else
    compose run --rm --no-deps -T -e CATCHADMIN_ADMIN_PASSWORD api /src/up.sh install
fi
compose up -d --wait --pull missing
echo "CatchAdmin 已启动，访问 http://127.0.0.1:$WEB_PORT/#/auth/login"
