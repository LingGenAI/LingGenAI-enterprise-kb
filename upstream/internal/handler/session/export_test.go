package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

type exportSessionSvc struct{ interfaces.SessionService }

func (exportSessionSvc) GetSession(context.Context, string) (*types.Session, error) {
	return &types.Session{ID: "s1", Title: "工艺问答", TenantID: 7}, nil
}

type exportMessageSvc struct{ interfaces.MessageService }

func (exportMessageSvc) GetMessagesBySession(context.Context, string, int, int) ([]*types.Message, error) {
	return []*types.Message{
		{Role: "user", Content: "额定压力是多少", CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)},
		{Role: "assistant", Content: "额定压力为 1.6MPa。", KnowledgeReferences: types.References{
			{KnowledgeID: "k1", ID: "c1", SourceLocators: types.SourceLocators{{Page: 3, Start: 10, End: 20}}},
		}},
	}, nil
}

type exportAudit struct {
	interfaces.AuditLogService
	calls int
	last  *types.AuditLog
}

func (a *exportAudit) Log(_ context.Context, entry *types.AuditLog) error {
	a.calls++
	a.last = entry
	return nil
}

func TestExportSession_MarkdownAndAudit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	audit := &exportAudit{}
	h := &Handler{sessionService: exportSessionSvc{}, messageService: exportMessageSvc{}, audit: audit}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/s1/export?format=markdown", nil)
	c.Params = gin.Params{{Key: "id", Value: "s1"}}

	h.ExportSession(c)
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"# 工艺问答", "## 用户", "## 助手", "knowledge:k1", "第 3 页"} {
		if !strings.Contains(body, want) {
			t.Fatalf("导出内容缺少 %q:\n%s", want, body)
		}
	}
	if audit.calls != 1 || audit.last.Action != "session_export" {
		t.Fatalf("导出未写审计: %+v", audit.last)
	}
	if audit.last.ScopeID != "s1" || audit.last.TenantID != 7 {
		t.Fatalf("审计范围错误: %+v", audit.last)
	}
}

func TestExportSession_HTML(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &Handler{sessionService: exportSessionSvc{}, messageService: exportMessageSvc{}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/sessions/s1/export?format=html", nil)
	c.Params = gin.Params{{Key: "id", Value: "s1"}}

	h.ExportSession(c)
	if w.Code != http.StatusOK {
		t.Fatalf("状态码 %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "<!doctype html>") || !strings.Contains(body, "引用来源") {
		t.Fatalf("HTML 导出异常: %s", body[:200])
	}
}

func TestFormatReference(t *testing.T) {
	ref := &types.SearchResult{KnowledgeID: "k1", ID: "c1",
		SourceLocators: types.SourceLocators{{Page: 2, Start: 5, End: 8}}}
	got := formatReference(ref)
	for _, want := range []string{"knowledge:k1", "chunk:c1", "第 2 页", "偏移 5-8"} {
		if !strings.Contains(got, want) {
			t.Fatalf("formatReference 缺少 %q: %s", want, got)
		}
	}
}
