#!/usr/bin/env bash
# preflight.sh — ENT 算力盒子部署预检（T-MODEL-04，REQ-17.1）
# 检查：ARM64 架构、内存、磁盘、端口、Docker、Ollama 端点、（可选）NVIDIA 驱动。
set -uo pipefail
FAIL=0
note() { echo "[preflight] $1"; }
warn() { echo "[preflight][WARN] $1"; }
err() { echo "[preflight][ERROR] $1"; FAIL=1; }

ARCH=$(uname -m)
if [[ "$ARCH" != "aarch64" && "$ARCH" != "arm64" ]]; then
  warn "当前架构 $ARCH 非 ARM64（本部署物面向 ARM64 算力盒子）"
else
  note "架构: $ARCH ✓"
fi

MEM_KB=$(grep MemTotal /proc/meminfo | awk '{print $2}')
MEM_GB=$((MEM_KB / 1024 / 1024))
if (( MEM_GB < 16 )); then
  err "统一内存 ${MEM_GB}GB < 16GB（推荐 32GB+，DGX Spark 为 128GB）"
else
  note "内存: ${MEM_GB}GB ✓"
fi

FREE_GB=$(df -BG --output=avail . | tail -1 | tr -dc '0-9')
if (( FREE_GB < 20 )); then
  err "磁盘可用 ${FREE_GB}GB < 20GB（模型与索引需要空间）"
else
  note "磁盘: ${FREE_GB}GB ✓"
fi

if ! command -v docker >/dev/null; then
  err "未安装 Docker"
else
  note "Docker: $(docker --version | head -c 60) ✓"
fi

if ! docker compose version >/dev/null 2>&1; then
  err "Docker Compose 插件不可用"
fi

for PORT in 8080 11434; do
  if ss -ltn 2>/dev/null | grep -q ":$PORT "; then
    warn "端口 $PORT 已被占用（可能已有实例运行）"
  else
    note "端口 $PORT 空闲 ✓"
  fi
done

if command -v nvidia-smi >/dev/null 2>&1; then
  note "NVIDIA: $(nvidia-smi --query-gpu=name --format=csv,noheader | head -1) ✓"
else
  warn "未检测到 nvidia-smi（GB10 需安装 NVIDIA 驱动；纯 CPU 部署可忽略）"
fi

if curl -sf -m 3 http://127.0.0.1:11434/api/tags >/dev/null 2>&1; then
  note "Ollama 端点可达 ✓"
else
  warn "Ollama 端点不可达（部署后请执行模型向导拉取模型）"
fi

if (( FAIL )); then
  echo "[preflight] 存在阻断项，部署终止"
  exit 1
fi
echo "[preflight] 预检通过"
