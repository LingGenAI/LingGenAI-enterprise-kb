// modelruntime.go — 模型运行时状态页 API（T-MODEL-03，REQ-17.5）。
package handler

import (
	"net/http"

	"github.com/Tencent/WeKnora/internal/modelruntime"
	"github.com/gin-gonic/gin"
)

// ModelRuntimeHandler 模型运行时状态接口。
type ModelRuntimeHandler struct {
	runtime modelruntime.Runtime
	ramGB   int
}

// NewModelRuntimeHandler 创建状态接口（runtime 由容器注入）。
func NewModelRuntimeHandler(rt modelruntime.Runtime, ramGB int) *ModelRuntimeHandler {
	return &ModelRuntimeHandler{runtime: rt, ramGB: ramGB}
}

// GetStatus GET /api/v1/modelruntime/status：端点健康、推荐清单与降级建议。
func (h *ModelRuntimeHandler) GetStatus(c *gin.Context) {
	rep, err := modelruntime.CollectStatus(c.Request.Context(), h.runtime, h.ramGB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rep})
}
