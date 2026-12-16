package analytics

import (
	"context"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func fakeRows(_ context.Context, _ *Dataset) ([]string, [][]interface{}, error) {
	return []string{"id", "region", "amount"}, [][]interface{}{
		{"1", "华东", "100"},
		{"2", "华南", "200"},
	}, nil
}

func TestDatasetRefreshIdempotent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Dataset{}); err != nil {
		t.Fatal(err)
	}
	exec, err := NewExecutor("")
	if err != nil {
		t.Fatal(err)
	}
	defer exec.Close()
	svc := NewDatasetService(db, exec, fakeRows)
	ds := &Dataset{TenantID: 7, Name: "orders", Table: "orders", SourceType: "erp-db"}
	if err := svc.Create(t.Context(), ds); err != nil {
		t.Fatal(err)
	}
	// 连续两次刷新应幂等（版本推进但数据一致）
	if err := svc.Refresh(t.Context(), ds.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Refresh(t.Context(), ds.ID); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetDataset(t.Context(), ds.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.DatasetVersion != 2 {
		t.Fatalf("版本应推进到 2，实际 %d", got.DatasetVersion)
	}
	res, _, err := svc.QueryDataset(t.Context(), ds.ID, "SELECT region, amount FROM orders ORDER BY id", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("物化数据行数错误: %d", len(res.Rows))
	}
}
