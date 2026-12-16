// diagnostics.go — 诊断包导出（T-ACC-03，REQ-16.1）。
// 一键导出脱敏配置、日志与版本信息（zip），供售后与问题定位。
package handler

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// DiagnosticsHandler 诊断包导出接口。
type DiagnosticsHandler struct {
	dataDir string
	version string
}

// NewDiagnosticsHandler 创建诊断接口。
func NewDiagnosticsHandler(dataDir, version string) *DiagnosticsHandler {
	return &DiagnosticsHandler{dataDir: dataDir, version: version}
}

// ExportDiagnostics GET /api/v1/diagnostics/export：导出诊断包（zip）。
func (h *DiagnosticsHandler) ExportDiagnostics(c *gin.Context) {
	c.Header("Content-Disposition", "attachment; filename=lgk-diagnostics.zip")
	c.Header("Content-Type", "application/zip")
	zw := zip.NewWriter(c.Writer)
	defer zw.Close()

	// 版本与运行环境信息
	info := map[string]any{
		"version": h.version, "exported_at": time.Now().UTC(),
		"os": os.Getenv("GOOS"), "data_dir": filepath.Base(h.dataDir),
	}
	h.addJSON(zw, "version.json", info)
	// 脱敏配置（.env.lite：密钥类值替换为 ***）
	h.addSanitizedFile(zw, ".env.lite")
	// 最近日志（尾部 200 行）
	h.addLogTail(zw, "app.log", 200)
	_ = zw.Flush()
}

func (h *DiagnosticsHandler) addJSON(zw *zip.Writer, name string, v any) {
	w, err := zw.Create(name)
	if err != nil {
		return
	}
	raw, _ := json.MarshalIndent(v, "", "  ")
	_, _ = w.Write(raw)
}

// 脱敏：密码/密钥/token 类配置值替换为 ***。
var secretLineRE = regexp.MustCompile(`(?i)(password|secret|token|api[_-]?key|credential)(\s*[=:]\s*)(.*)`)

func sanitizeConfig(raw string) string {
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		if m := secretLineRE.FindStringSubmatch(line); len(m) > 0 {
			line = m[1] + m[2] + "***"
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func (h *DiagnosticsHandler) addSanitizedFile(zw *zip.Writer, name string) {
	raw, err := os.ReadFile(filepath.Join(h.dataDir, name))
	if err != nil {
		return
	}
	w, err := zw.Create("sanitized-"+name)
	if err != nil {
		return
	}
	_, _ = w.Write([]byte(sanitizeConfig(string(raw))))
}

func (h *DiagnosticsHandler) addLogTail(zw *zip.Writer, name string, maxLines int) {
	raw, err := os.ReadFile(filepath.Join(h.dataDir, name))
	if err != nil {
		return
	}
	lines := strings.Split(string(raw), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	w, err := zw.Create(name)
	if err != nil {
		return
	}
	_, _ = w.Write([]byte(strings.Join(lines, "\n")))
}

// DiagnosticsReport 诊断包内容清单。
type DiagnosticsReport struct {
	Files []string `json:"files"`
}

// Report 诊断包内容清单（用于 UI 展示导出内容）。
func (h *DiagnosticsHandler) Report() DiagnosticsReport {
	return DiagnosticsReport{Files: []string{"version.json", "sanitized-.env.lite", "app.log"}}
}
