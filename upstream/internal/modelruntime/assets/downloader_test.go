package assets

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func shaHexDL(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestDownloadAndVerify(t *testing.T) {
	content := []byte("fake-onnx-model-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" {
			w.WriteHeader(http.StatusPartialContent)
		}
		_, _ = w.Write(content)
	}))
	defer srv.Close()
	dest := filepath.Join(t.TempDir(), "model.onnx")
	if err := Download(t.Context(), srv.Client(), srv.URL, dest, shaHexDL(content), int64(len(content))); err != nil {
		t.Fatalf("下载校验失败: %v", err)
	}
	if err := VerifyLocal(dest, shaHexDL(content)); err != nil {
		t.Fatalf("本地校验失败: %v", err)
	}
	// 篡改后期望哈希应失败
	if err := VerifyLocal(dest, shaHexDL([]byte("other"))); err == nil {
		t.Fatal("错误哈希应拒绝加载（P-19）")
	}
}

func TestImportOffline(t *testing.T) {
	content := []byte("offline-model")
	zipPath := filepath.Join(t.TempDir(), "assets.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w1, _ := zw.Create("model.onnx")
	_, _ = w1.Write(content)
	manifest := map[string]any{"assets": []map[string]string{{"name": "model.onnx", "sha256": shaHexDL(content)}}}
	w2, _ := zw.Create("manifest.json")
	_ = json.NewEncoder(w2).Encode(manifest)
	_ = zw.Close()
	_ = f.Close()

	dest := filepath.Join(t.TempDir(), "imported.onnx")
	if err := ImportOffline(zipPath, "model.onnx", dest, shaHexDL(content)); err != nil {
		t.Fatalf("离线包导入失败: %v", err)
	}
	if err := VerifyLocal(dest, shaHexDL(content)); err != nil {
		t.Fatalf("导入校验失败: %v", err)
	}
	// 期望哈希不匹配应拒绝
	if err := ImportOffline(zipPath, "model.onnx", dest, shaHexDL([]byte("x"))); err == nil {
		t.Fatal("清单哈希不一致应拒绝")
	}
}
