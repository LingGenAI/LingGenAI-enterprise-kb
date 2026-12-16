package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type exportAuditSvc struct {
	interfaces.AuditLogService
	logCalls int
}

func (s *exportAuditSvc) List(context.Context, uint64, *interfaces.AuditLogQuery) ([]*types.AuditLog, error) {
	return []*types.AuditLog{
		{ID: 102, TenantID: 7, Action: types.AuditActionMemberAdded, ActorUserID: "u1"},
		{ID: 95, TenantID: 7, Action: types.AuditActionAccessDenied, ActorUserID: "u2"},
	}, nil
}

func (s *exportAuditSvc) Log(_ context.Context, _ *types.AuditLog) error {
	s.logCalls++
	return nil
}

func TestExportTenantAuditLog_CSVAndAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &exportAuditSvc{}
	h := NewAuditLogHandler(svc)
	r := gin.New()
	r.GET("/tenants/:id/audit-log/export", h.ExportTenantAuditLog)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tenants/7/audit-log/export?format=csv", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d: %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, want := range []string{"id,time,action", "102", "95", "audit-logs.csv"} {
		if !strings.Contains(body+string(w.Header().Get("Content-Disposition")), want) {
			t.Fatalf("导出缺少 %q:\n%s", want, body)
		}
	}
	if svc.logCalls != 1 {
		t.Fatalf("导出应写审计 1 次，实际 %d", svc.logCalls)
	}
}

func TestExportTenantAuditLog_JSONL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &exportAuditSvc{}
	h := NewAuditLogHandler(svc)
	r := gin.New()
	r.GET("/tenants/:id/audit-log/export", h.ExportTenantAuditLog)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/tenants/7/audit-log/export?format=jsonl", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"id":102`) || !strings.Contains(w.Body.String(), "\n") {
		t.Fatalf("JSONL 格式异常: %s", w.Body.String())
	}
}
