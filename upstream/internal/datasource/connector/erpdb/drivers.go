package erpdb

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"      // MySQL 驱动（MIT）
	_ "github.com/jackc/pgx/v5/stdlib"     // PostgreSQL pgx stdlib（MIT）
	_ "github.com/microsoft/go-mssqldb"    // SQL Server 驱动（BSD-2-Clause）
)

// openReadOnlyDB 打开驱动级只读连接：
//   - PostgreSQL：DSN 注入 default_transaction_read_only=on
//   - SQL Server：DSN 注入 ApplicationIntent=ReadOnly
//   - MySQL：连接后 SET SESSION TRANSACTION READ ONLY
// 静态只读校验在 parseConfig/queryWithIncrement 已完成（P-10）。
func openReadOnlyDB(cfg config) (*sql.DB, error) {
	var driverName, dsn string
	dsn = cfg.dsn
	switch cfg.driver {
	case "mysql":
		driverName = "mysql"
	case "postgres":
		driverName = "pgx"
		dsn = appendDSNParam(dsn, "default_transaction_read_only", "on")
	case "sqlserver":
		driverName = "sqlserver"
		dsn = appendDSNParam(dsn, "ApplicationIntent", "ReadOnly")
	default:
		return nil, fmt.Errorf("unsupported driver %q", cfg.driver)
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if cfg.driver == "mysql" {
		if _, err := db.Exec("SET SESSION TRANSACTION READ ONLY"); err != nil {
			db.Close()
			return nil, fmt.Errorf("enforce read-only session: %w", err)
		}
	}
	return db, nil
}

// appendDSNParam 以 URL query 形式附加 DSN 参数（无 ? 则补 ?，否则补 &）。
func appendDSNParam(dsn, key, value string) string {
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	return dsn + sep + key + "=" + value
}
