#!/usr/bin/env bash
# sign-windows.sh — Windows 签名（T-DESK-04，可选）
# 需要 secrets：WINDOWS_CERTIFICATE（base64 pfx）、WINDOWS_CERTIFICATE_PASSWORD
set -euo pipefail
VERSION="${1:-dev}"
if [ -z "${WINDOWS_CERTIFICATE:-}" ]; then
  echo "未配置签名证书，跳过（开发构建可接受）"
  exit 0
fi
echo "$WINDOWS_CERTIFICATE" | base64 -d > /tmp/dev-cert.pfx
EXE=$(find dist -name "LingGenAI-${VERSION}-windows-setup.exe" | head -1)
if [ -z "$EXE" ]; then
  echo "未找到安装包，跳过签名" >&2
  exit 1
fi
# Windows runner 使用 signtool（Windows SDK 自带）
signtool sign /f /tmp/dev-cert.pfx /p "$WINDOWS_CERTIFICATE_PASSWORD" /fd sha256 /td sha256 /tr http://timestamp.digicert.com "$EXE"
echo "Windows 签名完成"
