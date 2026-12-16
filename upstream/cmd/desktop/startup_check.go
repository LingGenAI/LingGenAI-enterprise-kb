// startup_check.go — 启动自检（T-DESK-01，REQ-12.4）：SQLite 完整性校验与修复建议。
package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// checkSQLiteIntegrity 对 Lite 数据目录下的 SQLite 主库执行 PRAGMA integrity_check。
// 通过返回 nil；失败返回含可操作修复建议的错误（先备份再重建索引，不删除用户数据）。
func checkSQLiteIntegrity(dir string) error {
	dbPath := filepath.Join(dir, "lite.db")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		return nil // 首次启动尚无数据库，跳过
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	defer db.Close()
	var result string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("数据库完整性检查失败: %w（建议先备份 %s 后执行索引重建，原始数据不会丢失）", err, dbPath)
	}
	if result != "ok" {
		return fmt.Errorf("数据库完整性异常: %s（建议先备份 %s 后执行索引重建，原始数据不会丢失）", result, dbPath)
	}
	return nil
}
