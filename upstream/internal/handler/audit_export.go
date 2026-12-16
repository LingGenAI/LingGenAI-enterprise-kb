// audit_export.go — 审计日志导出（T-PLAT-06，REQ-14.4/16）：CSV/JSONL 下载，导出写审计。
package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/gin-gonic/gin"
)

// ExportTenantAuditLog 导出空间审计日志（游标遍历，最多 10000 条防御上限）。
// GET /tenants/:id/audit-log/export?format=csv|jsonl&action=&outcome=&actor=
func (h *AuditLogHandler) ExportTenantAuditLog(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID, ok := parseTenantIDFromPath(c)
	if !ok {
		return
	}
	format := c.DefaultQuery("format", "csv")
	if format != "csv" && format != "jsonl" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "format must be csv or jsonl"})
		return
	}

	var entries []*types.AuditLog
	var afterID uint64
	for page := 0; page < 100; page++ { // 游标分页遍历（防御上限）
		q := &interfaces.AuditLogQuery{
			AfterID:      afterID,
			Limit:        500,
			Action:       types.AuditAction(c.Query("action")),
			Outcome:      types.AuditOutcome(c.Query("outcome")),
			ActorUserID:  c.Query("actor"),
			UnscopedOnly: true,
		}
		batch, err := h.auditService.List(ctx, tenantID, q)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list audit logs"})
			return
		}
		entries = append(entries, batch...)
		if len(batch) < 500 || len(entries) >= 10000 {
			break
		}
		afterID = batch[len(batch)-1].ID
	}
	if len(entries) > 10000 {
		entries = entries[:10000]
	}

	// 导出写审计（action=audit_export）
	_ = h.auditService.Log(ctx, &types.AuditLog{
		TenantID:  tenantID,
		Action:    "audit_export",
		ScopeType: "audit_log",
		Details:   types.JSON(fmt.Sprintf(`{"format":%q,"count":%d}`, format, len(entries))),
	})

	filename := fmt.Sprintf("audit-logs.%s", format)
	c.Header("Content-Disposition", "attachment; filename="+filename)
	if format == "jsonl" {
		c.Header("Content-Type", "application/x-ndjson; charset=utf-8")
		for _, e := range entries {
			raw, _ := e.Details.MarshalJSON()
			fmt.Fprintf(c.Writer, `{"id":%d,"time":%q,"action":%q,"actor":%q,"outcome":%q,"details":%s}`+"\n",
				e.ID, e.CreatedAt.Format("2006-01-02T15:04:05Z"), e.Action, e.ActorUserID, e.Outcome, raw)
		}
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	w := csv.NewWriter(c.Writer)
	_ = w.Write([]string{"id", "time", "action", "actor_user_id", "outcome", "scope_type", "scope_id", "target_type", "target_id", "details"})
	for _, e := range entries {
		_ = w.Write([]string{
			strconv.FormatUint(e.ID, 10), e.CreatedAt.Format("2006-01-02T15:04:05Z"),
			string(e.Action), e.ActorUserID, string(e.Outcome),
			e.ScopeType, e.ScopeID, e.TargetType, e.TargetID, string(e.Details),
		})
	}
	w.Flush()
}
