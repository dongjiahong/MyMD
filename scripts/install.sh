#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="MyMD"
APP_BUNDLE="$ROOT_DIR/dist/${APP_NAME}.app"
TARGET_APP="/Applications/${APP_NAME}.app"

if [[ "${1:-}" == "--rebuild" ]] || [[ ! -d "$APP_BUNDLE" ]]; then
  "$ROOT_DIR/scripts/bundle.sh"
fi

echo "==> 正在安装 ${APP_NAME}.app 到 /Applications..."
ditto "$APP_BUNDLE" "$TARGET_APP"

echo "==> 安装完成: $TARGET_APP"
echo "    可通过 Spotlight 搜索「MyMD」启动，或在终端执行: open -a MyMD <file.md>"
