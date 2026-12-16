#!/usr/bin/env bash
# sign-notarize.sh — macOS 签名与公证（T-DESK-04，可选）
# 需要 secrets：MACOS_CERTIFICATE（base64 p12）、MACOS_CERTIFICATE_PWD、
# MACOS_NOTARIZATION_APPLE_ID、MACOS_NOTARIZATION_TEAM_ID、MACOS_NOTARIZATION_APP_PWD
set -euo pipefail
VERSION="${1:-dev}"
DMG=$(find dist/macos -name "LingGenAI-${VERSION}-macos.dmg" | head -1)
if [ -z "$DMG" ]; then
  echo "未找到 dmg，跳过签名" >&2
  exit 1
fi
if [ -z "${MACOS_CERTIFICATE:-}" ]; then
  echo "未配置签名证书，跳过（开发构建可接受）"
  exit 0
fi
echo "$MACOS_CERTIFICATE" | base64 -d > /tmp/dev-cert.p12
security create-keychain -p "$MACOS_CERTIFICATE_PWD" build.keychain
security import /tmp/dev-cert.p12 -k build.keychain -P "$MACOS_CERTIFICATE_PWD" -T /usr/bin/codesign
APP=$(find cmd/desktop/build -name "LingGenAI.app" | head -1)
codesign --force --deep --sign "Developer ID Application" --timestamp --options runtime "$APP"
xcrun notarytool submit "$DMG" \
  --apple-id "$MACOS_NOTARIZATION_APPLE_ID" \
  --team-id "$MACOS_NOTARIZATION_TEAM_ID" \
  --password "$MACOS_NOTARIZATION_APP_PWD" \
  --wait
xcrun stapler staple "$DMG"
echo "签名与公证完成"
