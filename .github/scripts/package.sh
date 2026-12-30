#!/usr/bin/env bash
set -euo pipefail

# Archive only the committed tree, including the nested plugins module.
out=${1:?Provide an output directory}
mkdir -p "$out"
git archive --format=zip --prefix=catchadmin/ --output="$out/catchadmin.zip" HEAD -- . ':(exclude).github'
cd "$out"
unzip -tq catchadmin.zip
files=$(unzip -Z1 catchadmin.zip)
for file in .env.example .air.toml go.mod go.sum main.go plugins/go.mod plugins/go.sum package-lock.json frontend/.env.example frontend/pnpm-lock.yaml up.sh; do
    grep -Fxq "catchadmin/$file" <<< "$files" || { echo "Missing $file" >&2; exit 1; }
done
if grep -Ev '/\.env\.example$' <<< "$files" | grep -E '(^|/)(\.env(\.[^/]*)?|\.git(hub)?|go\.work(\.sum)?|node_modules|frontend/dist|public/build|public/hot|storage/logs/[^.][^/]*|\.catchadmin-install|storage/installed\.lock|storage/database|[^/]*\.(sqlite3?|db)(-wal|-shm|-journal)?)(/|$)'; then
    echo "Unexpected local files in release archive" >&2
    exit 1
fi
if command -v sha256sum >/dev/null; then
    sha256sum catchadmin.zip > catchadmin.zip.sha256
else
    shasum -a 256 catchadmin.zip > catchadmin.zip.sha256
fi
