// license_gate.go — 授权写路径门控中间件（UP-037，P-04）。
// 到期/无效授权时写操作（POST/PUT/DELETE）拒绝并提示升级，读操作放行。
package middleware

import (
	"net/http"
	"strings"

	"github.com/Tencent/WeKnora/internal/licensing"
	"github.com/gin-gonic/gin"
)

// LicenseWriteGate 写路径授权门控。
func LicenseWriteGate(manager *licensing.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 授权管理接口（状态/激活）豁免门控（续费换发必须可激活）。
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/license/") {
			c.Next()
			return
		}
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
			if !manager.CanWrite() {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "授权已到期或无效，写操作已禁用；现有数据保持可检索，请续费或联系供应商升级授权。",
				})
				return
			}
		}
		c.Next()
	}
}
