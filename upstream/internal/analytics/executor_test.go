package analytics

import (
	"strings"
	"testing"
)

func TestExecutorReadOnlyQuery(t *testing.T) {
	e, err := NewExecutor("")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	res, err := e.Query(t.Context(), "SELECT 1 AS v UNION ALL SELECT 2", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("查询行数错误: %d", len(res.Rows))
	}
}

func TestExecutorRejectsWrites(t *testing.T) {
	e, err := NewExecutor("")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, q := range []string{
		"DELETE FROM t",
		"SELECT * FROM a; DROP TABLE b",
		"UPDATE t SET x = 1",
		"SELECT * FROM a -- comment",
		"ATTACH DATABASE 'x.db' AS x",
	} {
		if _, err := e.Query(t.Context(), q, 10); err == nil {
			t.Errorf("危险查询应被拒绝: %q", q)
		}
	}
}

func TestExecutorEnforcesLimit(t *testing.T) {
	e, err := NewExecutor("")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	res, err := e.Query(t.Context(), "SELECT * FROM range(100)", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) > 5 {
		t.Fatalf("行数上限未生效: %d", len(res.Rows))
	}
}

func TestMetricQuery_ConsistentSemantics(t *testing.T) {
	m := &Metric{
		Code: "order_amount", Expression: "SUM(order_amount)",
		FilterDef: `{"status":"已审核"}`, TimeDim: "order_date",
	}
	// 任意问法（不同维度/时间范围）度量与口径必须一致
	sql1, err := MetricQuery(m, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	sql2, err := MetricQuery(m, []string{"region"}, "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{sql1, sql2} {
		if !strings.Contains(sql, "SUM(order_amount)") || !strings.Contains(sql, "status = '已审核'") {
			t.Fatalf("口径不一致: %s", sql)
		}
	}
	if !strings.Contains(sql2, "GROUP BY region") || !strings.Contains(sql2, "order_date >= '2026-01-01'") {
		t.Fatalf("维度/时间过滤错误: %s", sql2)
	}
	// P-16：任意问法 SQL 只读校验必须通过
	for _, sql := range []string{sql1, sql2} {
		if err := validateSelectQuery(sql); err != nil {
			t.Fatalf("生成的 SQL 未通过只读校验: %s: %v", sql, err)
		}
	}
}
