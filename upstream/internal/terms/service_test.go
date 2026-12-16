package terms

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
	if err := db.AutoMigrate(&TermEntry{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestSetAndListTerms(t *testing.T) {
	db := newTestDB(t)
	svc := NewService(db)
	ctx := t.Context()
	entries := []TermEntry{
		{Term: "一次合格率", Aliases: `["FPY","直通率"]`, Category: "质量"},
		{Term: "ZBK-9000", Aliases: `["ZBK"]`, Category: "型号"},
	}
	if err := svc.SetTerms(ctx, 1, "kb1", entries); err != nil {
		t.Fatal(err)
	}
	got, err := svc.ListTerms(ctx, 1, "kb1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("期望 2 条术语，实际 %d", len(got))
	}
	protected, err := svc.ProtectedTerms(ctx, 1, "kb1")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"一次合格率": true, "FPY": true, "直通率": true, "ZBK-9000": true, "ZBK": true}
	for _, term := range protected {
		if !want[term] {
			t.Fatalf("保护词表包含非预期术语 %q: %v", term, protected)
		}
	}
	if len(protected) != len(want) {
		t.Fatalf("保护词表长度 %d 不等于 %d", len(protected), len(want))
	}
}

func TestExpandQuery(t *testing.T) {
	ctx := t.Context()
	db := newTestDB(t)
	svc := NewService(db)
	if err := svc.SetTerms(ctx, 1, "kb1", []TermEntry{
		{Term: "一次合格率", Aliases: `["FPY","直通率"]`},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.ExpandQuery(ctx, 1, "kb1", "本月 FPY 是多少")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("应扩展出术语组 3 个同义词，实际 %v", got)
	}
}

func TestTenantIsolation(t *testing.T) {
	ctx := t.Context()
	db := newTestDB(t)
	svc := NewService(db)
	if err := svc.SetTerms(ctx, 1, "kb1", []TermEntry{{Term: "A"}}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetTerms(ctx, 2, "kb1", []TermEntry{{Term: "B"}}); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.ListTerms(ctx, 2, "kb1")
	if len(got) != 1 || got[0].Term != "B" {
		t.Fatalf("租户隔离失败: %+v", got)
	}
}
