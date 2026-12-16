package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tencent/WeKnora/internal/modelruntime"
	"github.com/gin-gonic/gin"
)

func TestModelRuntimeStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rt := modelruntime.NewOllamaRuntime("http://127.0.0.1:1", []modelruntime.ModelRecommendation{
		{Name: "qwen2.5:32b", Purpose: modelruntime.PurposeChat, MinRAMGB: 32},
	})
	h := NewModelRuntimeHandler(rt, 16)
	r := gin.New()
	r.GET("/status", h.GetStatus)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/status", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d", w.Code)
	}
	var out struct {
		Data modelruntime.StatusReport `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Data.Endpoints) != 1 || len(out.Data.Advisories) == 0 {
		t.Fatalf("状态报告异常: %+v", out.Data)
	}
}
