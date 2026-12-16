#!/usr/bin/env bash
# backup.sh — 数据目录备份与恢复（T-DESK-05，REQ-12.5）
# 用法：desktop/backup.sh backup [destDir] | desktop/backup.sh restore <zip> <destDir>
set -euo pipefail
DATA_DIR="${LGK_DATA_DIR:-$HOME/Library/Application Support/LingGenAI Lite}"
CMD="${1:-}"
case "$CMD" in
  backup)
    DEST="${2:-./backups}"
    mkdir -p "$DEST"
    TS=$(date +%Y%m%d-%H%M%S)
    OUT="$DEST/lgk-backup-$TS.zip"
    if [[ ! -d "$DATA_DIR" ]]; then
      echo "数据目录不存在: $DATA_DIR" >&2
      exit 1
    fi
    # SQLite 在线备份（WAL 安全）+ 其余文件打包
    TMP=$(mktemp -d)
    trap 'rm -rf "$TMP"' EXIT
    if [[ -f "$DATA_DIR/lite.db" ]]; then
      sqlite3 "$DATA_DIR/lite.db" ".backup '$TMP/lite.db'"
    fi
    rsync -a --exclude 'lite.db*' --exclude 'lock.pid' "$DATA_DIR/" "$TMP/"
    (cd "$TMP" && zip -qr "$OUT" .)
    echo "备份完成: $OUT"
    ;;
  restore)
    ZIP="${2:?用法: backup.sh restore <zip> <destDir>}"
    DEST="${3:?用法: backup.sh restore <zip> <destDir>}"
    mkdir -p "$DEST"
    unzip -q -o "$ZIP" -d "$DEST"
    echo "恢复完成: $DEST"
    ;;
  *)
    echo "用法: desktop/backup.sh backup [destDir] | desktop/backup.sh restore <zip> <destDir>" >&2
    exit 2
    ;;
esac
