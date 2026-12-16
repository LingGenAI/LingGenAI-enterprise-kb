package analytics

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Opportunity{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestExportRowsToExcel(t *testing.T) {
	result := &QueryResult{
		Columns: []string{"region", "amount"},
		Rows: [][]interface{}{{"华东", 100}, {"华南", 200}},
	}
	f, err := ExportRowsToExcel("订单统计", result)
	if err != nil {
		t.Fatal(err)
	}
	if f == nil {
		t.Fatal("Excel 文件生成失败")
	}
}

func TestOpportunityScan_P18EvidenceRequired(t *testing.T) {
	db := newTestDB(t)
	svc := NewOpportunityService(db)
	metrics := []CustomerMetrics{
		{CustomerRef: "客户A", CommCount: 8, OrderDelta: -1000},  // 命中规则
		{CustomerRef: "客户B", CommCount: 8, OrderDelta: -500},   // 命中但无证据
		{CustomerRef: "客户C", CommCount: 1, OrderDelta: 2000},   // 不命中
	}
	evidenceSearch := func(customerRef string) ([]string, error) {
		if customerRef == "客户A" {
			return []string{"mail:folder:101", "mail:folder:102"}, nil
		}
		return nil, nil // 客户B 无证据
	}
	out, err := svc.Scan(t.Context(), 7, metrics, evidenceSearch)
	if err != nil {
		t.Fatal(err)
	}
	// 仅客户A 出线索（有数据依据+文档引用），客户B 无证据不出线索，客户C 不命中
	if len(out) != 1 || out[0].CustomerRef != "客户A" {
		t.Fatalf("商机线索错误: %+v", out)
	}
	if out[0].Metrics == "" || out[0].EvidenceRefs == "" {
		t.Fatal("线索必须同时附数据依据与文档引用（P-18）")
	}
}
