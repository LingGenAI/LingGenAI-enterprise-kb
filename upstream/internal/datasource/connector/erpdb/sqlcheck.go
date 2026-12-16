// sqlcheck.go — 只读 SQL 静态校验（P-10，REQ-05.2）。
// 目标：erp-db 任意配置下生成的 SQL 均为单条 SELECT（含 WITH...SELECT），
// 禁止多语句、写操作关键字、注释/字符串绕过。
package erpdb

import (
	"fmt"
	"strings"
	"unicode"
)

// validateSelectQuery 校验查询是否单条只读 SELECT。
// 拒绝：多语句（;）、写关键字（INSERT/UPDATE/DELETE/DDL/EXEC 等）、注释（--、/* */）、
// 以括号/UNION 之外的可疑前缀。允许 WITH ... SELECT 与末尾可选分号。
func validateSelectQuery(q string) error {
	s := strings.TrimSpace(q)
	if s == "" {
		return fmt.Errorf("query is required")
	}
	// 末尾允许单个分号
	s = strings.TrimSuffix(s, ";")
	s = strings.TrimSpace(s)
	if strings.Contains(s, ";") {
		return fmt.Errorf("only a single SELECT statement is allowed (no multi-statements)")
	}
	if strings.Contains(s, "--") || strings.Contains(s, "/*") || strings.Contains(s, "*/") {
		return fmt.Errorf("comments are not allowed in query template")
	}
	upper := strings.ToUpper(s)
	switch {
	case strings.HasPrefix(upper, "SELECT"), strings.HasPrefix(upper, "WITH"):
	default:
		return fmt.Errorf("query must start with SELECT or WITH")
	}
	// 写操作与危险关键字按词边界检查（跳过字符串字面量内容）
	for _, kw := range []string{
		"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "TRUNCATE",
		"MERGE", "REPLACE", "EXEC", "EXECUTE", "CALL", "GRANT", "REVOKE",
		"SET", "USE", "ATTACH", "DETACH", "COPY", "LOAD", "OUTFILE", "INFILE",
	} {
		if containsWord(upper, kw) {
			return fmt.Errorf("write/dangerous keyword %q is not allowed", kw)
		}
	}
	return nil
}

// containsWord 按标识符边界检测关键字（跳过单引号字符串与双引号标识符内容）。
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
		// 读取一个标识符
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

func isIdentChar(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}
