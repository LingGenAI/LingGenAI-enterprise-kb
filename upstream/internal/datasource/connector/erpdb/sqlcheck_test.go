package erpdb

import (
	"testing"

	"pgregory.net/rapid"
)

func TestValidateSelectQuery(t *testing.T) {
	valid := []string{
		"SELECT * FROM orders",
		"select id, title from process_card where is_deleted = 0",
		"WITH t AS (SELECT 1) SELECT * FROM t",
		"SELECT * FROM orders;",
		"SELECT * FROM (SELECT id FROM a) AS x WHERE updated_at > '2026-01-01'",
		"SELECT 'DELETE' AS note FROM t", // 字符串字面量中的关键字不算写操作
	}
	for _, q := range valid {
		if err := validateSelectQuery(q); err != nil {
			t.Errorf("应通过: %q，实际 %v", q, err)
		}
	}
	invalid := []string{
		"",
		"DELETE FROM orders",
		"SELECT * FROM a; DROP TABLE b",
		"UPDATE orders SET x = 1",
		"SELECT * FROM a -- comment",
		"SELECT * FROM a /* comment */",
		"EXEC sp_who",
		"SELECT * FROM a; SELECT * FROM b",
		"WITH t AS (DELETE FROM a) SELECT * FROM t",
		"ATTACH DATABASE 'x.db' AS x",
	}
	for _, q := range invalid {
		if err := validateSelectQuery(q); err == nil {
			t.Errorf("应拒绝: %q", q)
		}
	}
}

// P-10 属性：任意含写操作/多语句/注释的输入必被拒绝；任意合法 SELECT 模板包装后仍为单条 SELECT。
func TestProperty_QueryAlwaysReadOnly(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// 合法模板经 queryWithIncrement 包装后仍须通过只读校验
		cfg := testConfig()
		last := rapid.StringMatching(`[0-9]{4}-[0-9]{2}-[0-9]{2}`).Draw(rt, "last")
		wrapped := cfg.queryWithIncrement(last)
		if err := validateSelectQuery(wrapped); err != nil {
			rt.Fatalf("包装后的查询未通过只读校验: %q: %v", wrapped, err)
		}
		// 任意危险输入必拒绝
		kw := rapid.SampledFrom([]string{"DELETE", "UPDATE", "DROP", "INSERT", "TRUNCATE", "EXEC"}).Draw(rt, "kw")
		pos := rapid.IntRange(0, 2).Draw(rt, "pos")
		parts := []string{"SELECT * FROM a", kw + " FROM b", "SELECT 1"}
		q := parts[pos] + ";" + parts[(pos+1)%3]
		if err := validateSelectQuery(q); err == nil {
			rt.Fatalf("多语句危险查询被放行: %q", q)
		}
	})
}
