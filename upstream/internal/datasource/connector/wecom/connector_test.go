package wecom

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
)

type fakeWeCom struct {
	tokenCalls  atomic.Int32
	listCalls   atomic.Int32
	rateLimited atomic.Int32
	entries     map[string][]fileEntry // fatherid -> items
	files       map[string]string      // fileid -> 内容
}

func (f *fakeWeCom) handler(t *testing.T) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/cgi-bin/gettoken", func(w http.ResponseWriter, r *http.Request) {
		f.tokenCalls.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "access_token": "tok", "expires_in": 7200})
	})
	mux.HandleFunc("/cgi-bin/wedrive/file_list", func(w http.ResponseWriter, r *http.Request) {
		f.listCalls.Add(1)
		if f.rateLimited.Load() == 1 {
			f.rateLimited.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 45009, "errmsg": "rate limited"})
			return
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		fatherid, _ := req["fatherid"].(string)
		items := f.entries[fatherid]
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errcode": 0, "has_more": false, "next_start": 0,
			"file_list": map[string]any{"item": items},
		})
	})
	mux.HandleFunc("/cgi-bin/wedrive/file_download", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errcode": 0, "download_url": "http://"+r.Host+"/dav?fileid="+req["fileid"],
			"cookie_name": "c", "cookie_value": "v",
		})
	})
	mux.HandleFunc("/dav", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(f.files[r.URL.Query().Get("fileid")]))
	})
	return mux
}

func newFake() *fakeWeCom {
	return &fakeWeCom{
		entries: map[string][]fileEntry{
			"sp1": {
				{FileID: "dir1", FileName: "工艺目录", SpaceID: "sp1", FatherID: "sp1", FileType: 1},
				{FileID: "fa", FileName: "a.pdf", SpaceID: "sp1", FatherID: "sp1", FileType: 2,
					FileSize: 100, Mtime: 1000, Sha: "sha-a"},
				{FileID: "doc1", FileName: "在线文档", SpaceID: "sp1", FatherID: "sp1", FileType: 3},
				{FileID: "fx", FileName: "x.exe", SpaceID: "sp1", FatherID: "sp1", FileType: 2},
			},
			"dir1": {
				{FileID: "fb", FileName: "b.md", SpaceID: "sp1", FatherID: "dir1", FileType: 2,
					FileSize: 50, Mtime: 1000, Sha: "sha-b"},
			},
		},
		files: map[string]string{"fa": "pdf-content", "fb": "md-content"},
	}
}

func testConfig(serverURL string) *types.DataSourceConfig {
	return &types.DataSourceConfig{
		Type:        "wecom",
		Credentials: map[string]interface{}{"corpid": "corp", "secret": "sec"},
		Settings:    map[string]interface{}{"spaceid": "sp1", "api_base": serverURL},
	}
}

func TestFetchAll_TraverseAndFilter(t *testing.T) {
	fake := newFake()
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	c := NewConnector(nil)
	items, err := c.FetchAll(t.Context(), testConfig(srv.URL), nil)
	if err != nil {
		t.Fatal(err)
	}
	// a.pdf + b.md（微文档与 exe 跳过）
	if len(items) != 2 {
		t.Fatalf("期望 2 个文件，实际 %d: %+v", len(items), items)
	}
	for _, it := range items {
		if len(it.Content) == 0 {
			t.Fatalf("%s 内容为空", it.ExternalID)
		}
	}
}

func TestIncremental_AndDeletion(t *testing.T) {
	fake := newFake()
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	c := NewConnector(nil)
	ctx := t.Context()
	_, cur, err := c.FetchIncremental(ctx, testConfig(srv.URL), nil)
	if err != nil {
		t.Fatal(err)
	}
	// 第二轮无变更
	items, _, err := c.FetchIncremental(ctx, testConfig(srv.URL), cur)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("无变更应零条目，实际 %d", len(items))
	}
	// 删除 b.md，修改 a.pdf 指纹
	fake.entries["dir1"] = nil
	fake.entries["sp1"][1].Sha = "sha-a2"
	fake.entries["sp1"][1].Mtime = 2000
	items, _, err = c.FetchIncremental(ctx, testConfig(srv.URL), cur)
	if err != nil {
		t.Fatal(err)
	}
	var updated, deleted int
	for _, it := range items {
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

func TestTokenCachedAcrossSyncs(t *testing.T) {
	fake := newFake()
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	c := NewConnector(nil)
	ctx := t.Context()
	cfg := testConfig(srv.URL)
	if _, _, err := c.FetchIncremental(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.FetchIncremental(ctx, cfg, nil); err != nil {
		t.Fatal(err)
	}
	if got := fake.tokenCalls.Load(); got != 1 {
		t.Fatalf("access_token 应缓存复用（1 次获取），实际 %d 次", got)
	}
}

func TestRateLimitBackoffRetry(t *testing.T) {
	fake := newFake()
	fake.rateLimited.Store(1) // 首次 file_list 限流，退避后成功
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	c := NewConnector(nil)
	start := time.Now()
	items, err := c.FetchAll(t.Context(), testConfig(srv.URL), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("限流退避后应同步成功，实际 %d 条目", len(items))
	}
	if time.Since(start) < 900*time.Millisecond {
		t.Fatal("应存在退避等待")
	}
}
