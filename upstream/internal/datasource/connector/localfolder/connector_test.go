package localfolder

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

func newTestTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	mk := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mk("/docs/a.md", "# A 工艺文档")
	mk("/docs/b.txt", "B 技术手册")
	mk("/docs/sub/c.md", "C 子目录文档")
	mk("/docs/skip.exe", "binary")
	mk("/.hidden/d.md", "hidden")
	return root
}

func configFor(root string, ids ...string) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type:        "local-folder",
		Settings:    map[string]interface{}{"root_dir": root},
		ResourceIDs: ids,
	}
}

func externalIDs(items []types.FetchedItem) map[string]bool {
	out := map[string]bool{}
	for _, it := range items {
		out[it.ExternalID] = it.IsDeleted
	}
	return out
}

func TestFetchAll_ReturnsSupportedFiles(t *testing.T) {
	root := newTestTree(t)
	c := NewConnector()
	items, err := c.FetchAll(context.Background(), configFor(root), nil)
	if err != nil {
		t.Fatalf("FetchAll: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("期望 3 个支持格式文件，实际 %d: %+v", len(items), items)
	}
	for _, it := range items {
		if len(it.Content) == 0 {
			t.Fatalf("%s 内容为空", it.ExternalID)
		}
		if it.IsDeleted {
			t.Fatalf("%s 不应标记删除", it.ExternalID)
		}
	}
}

func TestIncremental_Idempotent(t *testing.T) {
	// P-01：同一来源重复同步，第二轮零变更。
	root := newTestTree(t)
	c := NewConnector()
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, configFor(root), nil)
	if err != nil {
		t.Fatal(err)
	}
	items, _, err := c.FetchIncremental(ctx, configFor(root), cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("第二轮增量应零变更，实际 %d", len(items))
	}
}

func TestIncremental_ModifyAndDelete(t *testing.T) {
	// P-02：修改与删除在增量同步中被正确反映。
	root := newTestTree(t)
	c := NewConnector()
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, configFor(root), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 修改 a.md（确保 mtime 变化）并删除 b.txt
	time.Sleep(5 * time.Millisecond)
	if err := os.WriteFile(filepath.Join(root, "docs/a.md"), []byte("# A 修订版"), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := os.Chtimes(filepath.Join(root, "docs/a.md"), now, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "docs/b.txt")); err != nil {
		t.Fatal(err)
	}
	items, _, err := c.FetchIncremental(ctx, configFor(root), cur)
	if err != nil {
		t.Fatal(err)
	}
	got := externalIDs(items)
	var updated, deleted int
	for id, isDeleted := range got {
		switch {
		case isDeleted:
			deleted++
		default:
			updated++
			_ = id
		}
	}
	if updated != 1 || deleted != 1 {
		t.Fatalf("期望 1 修改 1 删除，实际 updated=%d deleted=%d: %+v", updated, deleted, got)
	}
}

func TestScopeChangeRejected(t *testing.T) {
	root := newTestTree(t)
	c := NewConnector()
	ctx := context.Background()
	_, cur, err := c.FetchIncremental(ctx, configFor(root), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.FetchIncremental(ctx, configFor(t.TempDir()), cur); err == nil {
		t.Fatal("root_dir 变更应被拒绝")
	}
}

func TestListResourcesAndAncestors(t *testing.T) {
	root := newTestTree(t)
	c := NewConnector()
	res, err := c.ListResources(context.Background(), configFor(root), "/docs")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, r := range res {
		names[r.ExternalID] = true
	}
	if !names["/docs/a.md"] || !names["/docs/sub"] || names["/docs/skip.exe"] {
		t.Fatalf("资源列举不符合预期: %+v", names)
	}
	ancestors, err := c.ResolveResourceAncestors(context.Background(), configFor(root), []string{"/docs/sub/c.md"})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, a := range ancestors {
		found[a] = true
	}
	if !found["/docs"] || !found["/docs/sub"] || !found["/"] {
		t.Fatalf("祖先解析不完整: %+v", found)
	}
}
