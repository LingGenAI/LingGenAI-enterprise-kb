// executor.go — DuckDB 只读执行器（T-BI-03，REQ-18.3）。
// P-15：任意自然语言输入生成的 SQL 必为单条 SELECT，执行带行数/超时上限。
package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode"

	_ "github.com/duckdb/duckdb-go/v2"
)

// Executor DuckDB 只读执行器。
type Executor struct {
	db *sql.DB
}

// NewExecutor 打开 DuckDB（path 为空用内存库）。
func NewExecutor(path string) (*Executor, error) {
	dsn := ":memory:"
	if path != "" {
		dsn = path
	}
	db, err := sql.Open("duckdb", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return &Executor{db: db}, nil
}

// Close 关闭执行器。
func (e *Executor) Close() error { return e.db.Close() }

// DB 暴露底层 *sql.DB（物化建表/测试用）。
func (e *Executor) DB() *sql.DB { return e.db }

// validateSelectQuery 只读 SQL 静态校验（单条 SELECT/WITH，禁写/多语句/注释）。
func validateSelectQuery(q string) error {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(q), ";"))
	if s == "" {
		return fmt.Errorf("query is required")
	}
	if strings.Contains(s, ";") {
		return fmt.Errorf("only single SELECT allowed")
	}
	if strings.Contains(s, "--") || strings.Contains(s, "/*") || strings.Contains(s, "*/") {
		return fmt.Errorf("comments not allowed")
	}
	upper := strings.ToUpper(s)
	if !strings.HasPrefix(upper, "SELECT") && !strings.HasPrefix(upper, "WITH") {
		return fmt.Errorf("query must start with SELECT or WITH")
	}
	for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "TRUNCATE", "MERGE", "REPLACE", "EXEC", "EXECUTE", "CALL", "GRANT", "REVOKE", "ATTACH", "DETACH", "COPY", "LOAD"} {
		if containsWord(upper, kw) {
			return fmt.Errorf("write/dangerous keyword %q not allowed", kw)
		}
	}
	return nil
}

func containsWord(upperSQL, kw string) bool {
	inSingle, inDouble := false, false
	for i := 0; i < len(upperSQL); i++ {
		ch := upperSQL[i]
		switch {
		case ch == '\'' && !inDouble:
			inSingle = !inSingle
			continue
		case ch == '"' && !inSingle:
			inDouble = !inDouble
			continue
		}
		if inSingle || inDouble {
			continue
		}
		if !isIdentChar(rune(ch)) {
			continue
		}
		j := i
		for j < len(upperSQL) && isIdentChar(rune(upperSQL[j])) {
			j++
		}
		if upperSQL[i:j] == kw {
			return true
		}
		i = j - 1
	}
	return false
}

func isIdentChar(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// QueryResult 查询结果（列名 + 行）。
type QueryResult struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
}

// Query 只读执行（P-15：静态校验 + 强制 LIMIT + 超时熔断）。
func (e *Executor) Query(ctx context.Context, query string, maxRows int) (*QueryResult, error) {
	if err := validateSelectQuery(query); err != nil {
		return nil, fmt.Errorf("%w: %v", errReadOnlyViolation, err)
	}
	if maxRows <= 0 || maxRows > 10000 {
		maxRows = 10000
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	limited := fmt.Sprintf("SELECT * FROM (%s) AS lgk_result LIMIT %d", strings.TrimSuffix(strings.TrimSpace(query), ";"), maxRows)
	rows, err := e.db.QueryContext(ctx, limited)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := &QueryResult{Columns: cols}
	for rows.Next() {
		values := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		out.Rows = append(out.Rows, values)
	}
	return out, rows.Err()
}

// errReadOnlyViolation 只读违反错误。
var errReadOnlyViolation = fmt.Errorf("read-only SQL violation")
