package handler

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestExportDiagnostics_Sanitized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.lite"), []byte("APP_PORT=8080\nDB_PASSWORD=secret123\nAPI_KEY=abc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.log"), []byte("line1\nline2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := NewDiagnosticsHandler(dir, "v0.1.0")
	r := gin.New()
	r.GET("/export", h.ExportDiagnostics)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/export", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d", w.Code)
	}

	zr, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var sanitized string
	for _, f := range zr.File {
		if f.Name == "sanitized-.env.lite" {
			rc, _ := f.Open()
			raw, _ := io.ReadAll(rc)
			rc.Close()
			sanitized = string(raw)
		}
	}
	if sanitized == "" {
		t.Fatal("诊断包缺少脱敏配置")
	}
	if bytes.Contains([]byte(sanitized), []byte("secret123")) || bytes.Contains([]byte(sanitized), []byte("abc")) {
		t.Fatalf("密钥未脱敏: %s", sanitized)
	}
	if !bytes.Contains([]byte(sanitized), []byte("***")) {
		t.Fatalf("脱敏标记缺失: %s", sanitized)
	}
}
