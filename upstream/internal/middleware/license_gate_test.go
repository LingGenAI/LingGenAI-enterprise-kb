package middleware

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/licensing"
	"github.com/gin-gonic/gin"
)

func TestLicenseWriteGate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	manager := licensing.NewManager(pub, "")
	payload := licensing.LicensePayload{
		LicenseID: "LGK-1", Licensee: "A", Edition: "lite",
		ExpiresAt: time.Now().Add(-time.Hour), IssuedAt: time.Now().Add(-2 * time.Hour),
	}
	token, _ := licensing.SignPayload(payload, priv)
	if err := manager.Activate(token); err != nil {
		t.Fatal(err)
	}
	r := gin.New()
	r.Use(LicenseWriteGate(manager))
	r.POST("/api/v1/documents", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/api/v1/documents", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.POST("/api/v1/license/activate", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/documents", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("到期后写应 403，实际 %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/documents", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("读应放行，实际 %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/license/activate", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("激活接口应豁免门控，实际 %d", w.Code)
	}
}
