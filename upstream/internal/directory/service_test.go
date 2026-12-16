package directory

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSyncFromREST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer dir-token" {
			t.Error("鉴权头未透传")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{"users": []map[string]any{
				{"id": "u1", "name": "张三", "email": "zhang@corp.com", "dept": "工艺部"},
				{"id": "u2", "name": "李四", "email": "li@corp.com", "dept": "质量部"},
			}},
		})
	}))
	defer srv.Close()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatal(err)
	}
	svc := NewService(db)
	n, err := svc.SyncFromREST(t.Context(), 7, SyncConfig{
		BaseURL: srv.URL, Path: "/api/users", ItemsPath: "data.users",
		IDField: "id", NameField: "name", EmailField: "email", DeptField: "dept",
		Headers: map[string]string{"Authorization": "Bearer dir-token"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("应同步 2 个用户，实际 %d", n)
	}
	users, err := svc.ListUsers(t.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || users[0].Dept == "" {
		t.Fatalf("目录缓存错误: %+v", users)
	}
	// 再次同步应全量替换（只读同步，不重复）
	if _, err := svc.SyncFromREST(t.Context(), 7, SyncConfig{
		BaseURL: srv.URL, Path: "/api/users", ItemsPath: "data.users", IDField: "id",
		Headers: map[string]string{"Authorization": "Bearer dir-token"},
	}); err != nil {
		t.Fatal(err)
	}
	users2, _ := svc.ListUsers(t.Context(), 7)
	if len(users2) != 2 {
		t.Fatalf("重复同步后用户数异常: %d", len(users2))
	}
}
