package erpdb

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Tencent/WeKnora/internal/types"
)

func testConfig() config {
	return config{
		driver: "postgres", dsn: "postgres://ro@localhost/erp",
		query:          "SELECT id, title, body, updated_at, is_deleted FROM process_card",
		idField:        "id", titleField: "title",
		contentFields:  []string{"body"},
		incrementField: "updated_at", deleteField: "is_deleted",
	}
}

func TestFetchAll_FieldMappingAndSoftDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := testConfig()
	mock.ExpectQuery("SELECT id, title, body, updated_at, is_deleted FROM process_card").
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "body", "updated_at", "is_deleted"}).
			AddRow("1", "工艺卡A", "参数 X=10", "2026-01-01 10:00:00", "0").
			AddRow("2", "工艺卡B", "已删除条目", "2026-01-02 10:00:00", "1"))

	c := NewConnector(func(config) (*sql.DB, error) { return db, nil })
	items, err := c.FetchAll(t.Context(), &types.DataSourceConfig{Type: "erp-db",
		Credentials: map[string]interface{}{"driver": cfg.driver, "dsn": cfg.dsn},
		Settings: map[string]interface{}{
			"query": cfg.query, "id_field": "id", "title_field": "title",
			"content_fields": "body", "increment_field": "updated_at", "delete_field": "is_deleted",
		}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("期望 2 行，实际 %d", len(items))
	}
	if !strings.Contains(string(items[0].Content), "参数 X=10") {
		t.Fatalf("字段映射内容错误: %s", items[0].Content)
	}
	if !items[1].IsDeleted {
		t.Fatal("is_deleted=1 应映射为软删除")
	}
}

func TestIncremental_AppendsIncrementFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("SELECT \\* FROM \\(SELECT id, title, body, updated_at, is_deleted FROM process_card\\) AS lgk_src WHERE updated_at > '2026-01-01 10:00:00'").
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "body", "updated_at", "is_deleted"}).
			AddRow("3", "工艺卡C", "新增", "2026-01-03 10:00:00", "0"))

	cur := &types.SyncCursor{ConnectorCursor: map[string]interface{}{
		"schema_version": 1.0, "scope": testConfig().scope(), "last_increment": "2026-01-01 10:00:00",
	}}
	c := NewConnector(func(config) (*sql.DB, error) { return db, nil })
	items, next, err := c.FetchIncremental(t.Context(), &types.DataSourceConfig{Type: "erp-db",
		Credentials: map[string]interface{}{"driver": "postgres", "dsn": "postgres://ro@localhost/erp"},
		Settings: map[string]interface{}{
			"query": "SELECT id, title, body, updated_at, is_deleted FROM process_card",
			"id_field": "id", "title_field": "title", "content_fields": "body",
			"increment_field": "updated_at", "delete_field": "is_deleted",
		}}, cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Title != "工艺卡C" {
		t.Fatalf("增量结果错误: %+v", items)
	}
	decoded, err := decodeCursor(next)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.LastIncrement != "2026-01-03 10:00:00" {
		t.Fatalf("增量游标未推进: %q", decoded.LastIncrement)
	}
}

func TestPhysicalDeletionReconcile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("SELECT id, title, body, updated_at, is_deleted FROM process_card").
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "body", "updated_at", "is_deleted"}).
			AddRow("1", "工艺卡A", "保留", "2026-01-01 10:00:00", "0"))

	cur := &types.SyncCursor{ConnectorCursor: map[string]interface{}{
		"schema_version": 1.0, "scope": testConfig().scope(),
		"known_ids": []string{"1", "2", "3"},
	}}
	c := NewConnector(func(config) (*sql.DB, error) { return db, nil })
	items, _, err := c.FetchIncremental(t.Context(), &types.DataSourceConfig{Type: "erp-db",
		Credentials: map[string]interface{}{"driver": "postgres", "dsn": "postgres://ro@localhost/erp"},
		Settings: map[string]interface{}{
			"query": "SELECT id, title, body, updated_at, is_deleted FROM process_card",
			"id_field": "id", "title_field": "title", "content_fields": "body",
			"delete_field": "is_deleted",
		}}, cur)
	if err != nil {
		t.Fatal(err)
	}
	var deleted int
	for _, it := range items {
		if it.IsDeleted {
			deleted++
		}
	}
	if deleted != 2 {
		t.Fatalf("应产出 2 条物理删除项（id=2,3），实际 %d", deleted)
	}
}
