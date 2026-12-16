package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/analytics"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newAnalyticsServices(t *testing.T) (*analytics.MetricService, *analytics.Executor) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&analytics.Metric{}); err != nil {
		t.Fatal(err)
	}
	exec, err := analytics.NewExecutor("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exec.Close() })
	return analytics.NewMetricService(db), exec
}

func TestMetricQueryTool(t *testing.T) {
	metrics, exec := newAnalyticsServices(t)
	if err := metrics.Create(t.Context(), &analytics.Metric{
		TenantID: 7, Code: "order_amount", Name: "订单额", Expression: "SUM(amount)",
	}); err != nil {
		t.Fatal(err)
	}
	tool := NewMetricQueryTool(metrics, exec, 7)
	// lgk_dataset 表不存在会报错，先建表并插入数据
	if _, err := exec.DB().Exec("CREATE TABLE lgk_dataset (region VARCHAR, amount INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.DB().Exec("INSERT INTO lgk_dataset VALUES ('华东', 100), ('华南', 200)"); err != nil {
		t.Fatal(err)
	}
	args, _ := json.Marshal(MetricQueryInput{Code: "order_amount", Dims: []string{"region"}})
	result, err := tool.Execute(t.Context(), args)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("指标查询失败: %s", result.Error)
	}
	sql, _ := result.Data["sql"].(string)
	if !strings.Contains(sql, "SUM(amount)") || !strings.Contains(sql, "GROUP BY region") {
		t.Fatalf("语义层 SQL 错误: %s", sql)
	}
}

func TestSQLQueryTool_RejectsWrite(t *testing.T) {
	_, exec := newAnalyticsServices(t)
	tool := NewSQLQueryTool(exec)
	args, _ := json.Marshal(SQLQueryInput{Query: "DELETE FROM t"})
	result, err := tool.Execute(t.Context(), args)
	if err != nil {
		t.Fatal(err)
	}
	if result.Success {
		t.Fatal("写操作应被拒绝")
	}
}

func TestChartRenderTool(t *testing.T) {
	tool := NewChartRenderTool()
	args, _ := json.Marshal(ChartRenderInput{
		Type: "bar", X: "region", Y: "amount",
		Columns: []string{"region", "amount"},
		Rows:    [][]interface{}{{"华东", 100}, {"华南", 200}},
		Title:   "订单统计",
	})
	result, err := tool.Execute(t.Context(), args)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatal(result.Error)
	}
	if !strings.Contains(result.Output, "华东") || !strings.Contains(result.Output, `"type":"bar"`) {
		t.Fatalf("图表配置错误: %s", result.Output)
	}
}
