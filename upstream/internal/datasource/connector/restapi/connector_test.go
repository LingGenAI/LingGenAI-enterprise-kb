package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
)

func baseConfig(serverURL string, pagination map[string]any) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type: "rest-api",
		Credentials: map[string]interface{}{
			"base_url": serverURL,
			"headers":  map[string]any{"Authorization": "Bearer test-token"},
		},
		Settings: map[string]interface{}{
			"path": "/api/items", "items_path": "data.items",
			"id_field": "id", "title_field": "name", "content_fields": "desc",
			"updated_field": "updated_at", "pagination": pagination,
		},
	}
}

func TestFetchAll_PagePagination(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	var lastAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastAuth = r.Header.Get("Authorization")
		page := r.URL.Query().Get("page")
		items := []map[string]any{}
		if page == "1" {
			for i := 1; i <= 2; i++ {
				items = append(items, map[string]any{"id": i, "name": "条目", "desc": "内容"})
			}
		} else if page == "2" {
			items = append(items, map[string]any{"id": 3, "name": "条目3", "desc": "内容3"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"items": items}})
	}))
	defer srv.Close()
	c := NewConnector(func() *http.Client { return srv.Client() })
	items, err := c.FetchAll(t.Context(), baseConfig(srv.URL, map[string]any{"mode": "page", "size": 2}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("分页应遍历两页共 3 条，实际 %d", len(items))
	}
	if lastAuth != "Bearer test-token" {
		t.Fatalf("鉴权头未透传: %q", lastAuth)
	}
}

func TestIncremental_FingerprintAndDeletion(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	items := []map[string]any{
		{"id": 1, "name": "A", "desc": "内容A"},
		{"id": 2, "name": "B", "desc": "内容B"},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"items": items}})
	}))
	defer srv.Close()
	c := NewConnector(func() *http.Client { return srv.Client() })
	ctx := t.Context()
	_, cur, err := c.FetchIncremental(ctx, baseConfig(srv.URL, nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 无变更
	second, _, err := c.FetchIncremental(ctx, baseConfig(srv.URL, nil), cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 0 {
		t.Fatalf("无变更应零条目，实际 %d", len(second))
	}
	// 删除 id=2，修改 id=1 内容
	items = []map[string]any{{"id": 1, "name": "A", "desc": "内容A-改"}}
	third, _, err := c.FetchIncremental(ctx, baseConfig(srv.URL, nil), cur)
	if err != nil {
		t.Fatal(err)
	}
	var updated, deleted int
	for _, it := range third {
		if it.IsDeleted {
			deleted++
		} else {
			updated++
		}
	}
	if updated != 1 || deleted != 1 {
		t.Fatalf("期望 1 修改 1 删除，实际 updated=%d deleted=%d", updated, deleted)
	}
}

func TestCursorPagination(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cursor := r.URL.Query().Get("cursor")
		var items []map[string]any
		next := ""
		if cursor == "" {
			items = append(items, map[string]any{"id": 1, "name": "A", "desc": "a"})
			next = "page2"
		} else if cursor == "page2" {
			items = append(items, map[string]any{"id": 2, "name": "B", "desc": "b"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"items": items, "next_cursor": next},
		})
	}))
	defer srv.Close()
	c := NewConnector(func() *http.Client { return srv.Client() })
	items, err := c.FetchAll(t.Context(), baseConfig(srv.URL,
		map[string]any{"mode": "cursor", "cursor_path": "data.next_cursor"}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("cursor 分页应遍历两页，实际 %d", len(items))
	}
}

func TestValidateSelectConfigErrors(t *testing.T) {
	bad := baseConfig("http://127.0.0.1:1", nil)
	bad.Settings["path"] = "../etc"
	c := NewConnector(nil)
	if err := c.Validate(t.Context(), bad); err == nil {
		t.Fatal("非法 path 应被拒绝")
	}
}
