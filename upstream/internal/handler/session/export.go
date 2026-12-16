// export.go — 会话导出（T-QA-03，REQ-09.5）：Markdown / 打印 HTML，导出写审计。
package session

import (
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/gin-gonic/gin"
)

// ExportSession 导出会话为 Markdown（下载）或打印友好 HTML（前端 PDF 打印用）。
// GET /api/v1/sessions/:id/export?format=markdown|html
func (h *Handler) ExportSession(c *gin.Context) {
	sessionID := c.Param("id")
	format := c.DefaultQuery("format", "markdown")
	ctx := c.Request.Context()

	session, err := h.sessionService.GetSession(ctx, sessionID)
	if err != nil || session == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
		return
	}
	messages, err := h.messageService.GetMessagesBySession(ctx, sessionID, 1, 1000)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load messages"})
		return
	}

	// 导出写审计（REQ-14.4）：记录操作者、会话与格式。
	if h.audit != nil {
		_ = h.audit.Log(ctx, &types.AuditLog{
			TenantID:  session.TenantID,
			Action:    "session_export",
			ScopeType: "session",
			ScopeID:   sessionID,
			Details:   types.JSON(fmt.Sprintf(`{"format":%q,"messages":%d}`, format, len(messages))),
		})
	}

	title := session.Title
	if title == "" {
		title = "会话导出"
	}
	if format == "html" {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderExportHTML(title, messages)))
		return
	}
	filename := fmt.Sprintf("session-%s.md", sessionID)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(http.StatusOK, "text/markdown; charset=utf-8", []byte(renderExportMarkdown(title, session, messages)))
}

func messageTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func roleLabel(role string) string {
	if role == "user" {
		return "用户"
	}
	return "助手"
}

func renderExportMarkdown(title string, session *types.Session, messages []*types.Message) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "> 导出时间：%s · 消息数：%d\n\n", time.Now().Format("2006-01-02 15:04:05"), len(messages))
	for _, m := range messages {
		fmt.Fprintf(&b, "## %s（%s）\n\n", roleLabel(m.Role), messageTime(m.CreatedAt))
		fmt.Fprintf(&b, "%s\n\n", m.Content)
		if len(m.KnowledgeReferences) > 0 {
			b.WriteString("**引用来源**：\n\n")
			for i, ref := range m.KnowledgeReferences {
				fmt.Fprintf(&b, "%d. %s\n", i+1, formatReference(ref))
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

func formatReference(ref *types.SearchResult) string {
	var parts []string
	if ref.KnowledgeID != "" {
		parts = append(parts, "knowledge:"+ref.KnowledgeID)
	}
	if ref.ID != "" {
		parts = append(parts, "chunk:"+ref.ID)
	}
	for _, loc := range ref.SourceLocators {
		if loc.Page > 0 {
			parts = append(parts, fmt.Sprintf("第 %d 页", loc.Page))
		}
		if loc.Start > 0 || loc.End > 0 {
			parts = append(parts, fmt.Sprintf("偏移 %d-%d", loc.Start, loc.End))
		}
	}
	if len(parts) == 0 {
		return "（无溯源信息）"
	}
	return strings.Join(parts, " · ")
}

func renderExportHTML(title string, messages []*types.Message) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\"><title>" + html.EscapeString(title) + "</title>")
	b.WriteString("<style>body{font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;max-width:800px;margin:40px auto;padding:0 20px;line-height:1.7;color:#222}h1{font-size:22px}h2{font-size:16px;margin-top:28px;border-bottom:1px solid #ddd;padding-bottom:4px}.meta{color:#888;font-size:12px}.refs{background:#f6f6f6;padding:10px 14px;border-radius:6px;font-size:13px}pre{white-space:pre-wrap;word-break:break-word;font:inherit}@media print{body{margin:10px auto}}</style></head><body>")
	fmt.Fprintf(&b, "<h1>%s</h1>", html.EscapeString(title))
	for _, m := range messages {
		fmt.Fprintf(&b, "<h2>%s <span class=\"meta\">%s</span></h2>", roleLabel(m.Role), messageTime(m.CreatedAt))
		fmt.Fprintf(&b, "<pre>%s</pre>", html.EscapeString(m.Content))
		if len(m.KnowledgeReferences) > 0 {
			b.WriteString("<div class=\"refs\"><strong>引用来源：</strong><ol>")
			for _, ref := range m.KnowledgeReferences {
				fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(formatReference(ref)))
			}
			b.WriteString("</ol></div>")
		}
	}
	b.WriteString("</body></html>")
	return b.String()
}
