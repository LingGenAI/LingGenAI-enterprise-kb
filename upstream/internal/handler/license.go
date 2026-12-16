// license.go — 授权信息页与离线激活 API（T-LIC-03）。
package handler

import (
	"io"
	"net/http"

	"github.com/Tencent/WeKnora/internal/licensing"
	"github.com/gin-gonic/gin"
)

// LicenseHandler 授权信息接口。
type LicenseHandler struct {
	manager *licensing.Manager
}

// NewLicenseHandler 创建授权接口。
func NewLicenseHandler(manager *licensing.Manager) *LicenseHandler {
	return &LicenseHandler{manager: manager}
}

// GetStatus GET /api/v1/license/status：授权状态/版本/到期提醒。
func (h *LicenseHandler) GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"success": true, "data": h.manager.Status()})
}

// ActivateLicense POST /api/v1/license/activate：离线激活（上传 .lgk-license 文件内容）。
func (h *LicenseHandler) ActivateLicense(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 64<<10))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid license body"})
		return
	}
	if err := h.manager.Activate(string(body)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": h.manager.Status()})
}
