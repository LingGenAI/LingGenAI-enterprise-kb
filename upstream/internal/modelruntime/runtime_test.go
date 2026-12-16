package modelruntime

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newOllamaServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]any{
				{"name": "qwen2.5:14b"}, {"name": "bge-m3"},
			}})
		case "/api/pull":
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "success"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestOllamaRuntime_DiscoverHealthPull(t *testing.T) {
	srv := newOllamaServer(t)
	defer srv.Close()
	r := NewOllamaRuntime(srv.URL, []ModelRecommendation{
		{Name: "qwen2.5:14b", Purpose: PurposeChat, MinRAMGB: 16},
		{Name: "bge-m3", Purpose: PurposeEmbedding, Dimension: 1024, MinRAMGB: 4},
	})
	eps, err := r.Discover(t.Context())
	if err != nil || len(eps) != 1 {
		t.Fatalf("Discover 失败: %v %v", eps, err)
	}
	health, err := r.Health(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !health[0].OK || len(health[0].Models) != 2 {
		t.Fatalf("健康检查异常: %+v", health[0])
	}
	if err := r.Pull(t.Context(), "bge-m3"); err != nil {
		t.Fatalf("Pull 失败: %v", err)
	}
	name, err := r.RecommendedModel(PurposeEmbedding)
	if err != nil || name != "bge-m3" {
		t.Fatalf("推荐模型错误: %q %v", name, err)
	}
}

func TestOllamaRuntime_Unreachable(t *testing.T) {
	r := NewOllamaRuntime("http://127.0.0.1:1", nil)
	eps, err := r.Discover(t.Context())
	if err != nil || len(eps) != 0 {
		t.Fatalf("不可达应返回空列表且无错误: %v %v", eps, err)
	}
	health, err := r.Health(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if health[0].OK {
		t.Fatal("不可达端点不应健康")
	}
}

func TestVLLMRuntime_Health(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer vk" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "qwen-32b"}}})
	}))
	defer srv.Close()
	r := NewVLLMRuntime(srv.URL, "vk", nil)
	health, err := r.Health(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !health[0].OK || len(health[0].Models) != 1 {
		t.Fatalf("vLLM 健康检查异常: %+v", health[0])
	}
	eps, err := r.Discover(t.Context())
	if err != nil || len(eps) != 1 {
		t.Fatalf("vLLM Discover 失败: %v %v", eps, err)
	}
}
