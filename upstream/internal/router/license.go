// license.go — 授权管理器装配（UP-037）。
package router

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"

	"github.com/Tencent/WeKnora/internal/licensing"
)

// 开发用验签公钥（发布时由签发流程注入生产公钥，禁止硬编码生产私钥）。
// 生成对应测试私钥仅用于开发联调（见 licensing/README 的签发流程）。
const devPublicKeyB64 = "PASTE_DEV_PUBLIC_KEY_HERE"

// newLicenseManager 创建授权管理器（公钥 + 状态文件）。
func newLicenseManager() *licensing.Manager {
	var pub ed25519.PublicKey
	if b64 := os.Getenv("LGK_PUBLIC_KEY_B64"); b64 != "" {
		if raw, err := base64.RawURLEncoding.DecodeString(b64); err == nil {
			pub = ed25519.PublicKey(raw)
		}
	} else if raw, err := base64.RawURLEncoding.DecodeString(devPublicKeyB64); err == nil {
		pub = ed25519.PublicKey(raw)
	}
	statePath := filepath.Join(os.Getenv("LGK_DATA_DIR"), "license-state.json")
	return licensing.NewManager(pub, statePath)
}
