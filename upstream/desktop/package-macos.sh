#!/usr/bin/env bash
# package-macos.sh — macOS 安装包（T-DESK-03，REQ-12.1）
# 依赖：wails CLI（go install github.com/wailsapp/wails/v2/cmd/wails@latest）、hdiutil（macOS 自带）
# 用法：desktop/package-macos.sh [v0.1.0] [--skip-build]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1:-dev}"
APP_NAME="LingGenAI"
BUNDLE_ID="com.linggenai.enterprisekb"
DIST="dist/macos"

if [[ "${2:-}" != "--skip-build" ]]; then
  echo ">> wails build（desktop）"
  cd "$ROOT/cmd/desktop"
  wails build -m -platform darwin/universal -ldflags "-X main.version=$VERSION" \
    -o "$APP_NAME"
fi

APP_PATH=$(find "$ROOT/cmd/desktop/build" -maxdepth 3 -name "$APP_NAME.app" | head -1)
if [[ ! -d "$APP_PATH" ]]; then
  echo "未找到 $APP_NAME.app（请先执行 wails build）" >&2
  exit 1
fi

echo ">> 组装 dmg"
rm -rf "$DIST"
mkdir -p "$DIST/dmg-root"
cp -R "$APP_PATH" "$DIST/dmg-root/$APP_NAME.app"
ln -s /Applications "$DIST/dmg-root/Applications"
hdiutil create -volname "$APP_NAME" -srcfolder "$DIST/dmg-root" \
  -ov -format UDZO "$DIST/LingGenAI-${VERSION}-macos.dmg"
echo ">> 完成: $DIST/LingGenAI-${VERSION}-macos.dmg"
