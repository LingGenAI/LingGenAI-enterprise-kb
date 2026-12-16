// license.go — License 文件格式与 Ed25519 签名验签（T-LIC-01，REQ-13）。
// 文件形式：base64url(JSON payload) + "." + base64url(Ed25519 signature)。
// 验签通过才可激活；任何字节翻转必验签失败（P-05）。
package licensing

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// LicensePayload 授权负载（五维计费 + 模块 + 订单引用）。
type LicensePayload struct {
	LicenseID  string    `json:"licenseId"`
	Licensee   string    `json:"licensee"`
	Product    string    `json:"product"`
	Edition    string    `json:"edition"` // lite | ent
	Sites      int       `json:"sites"`
	MaxUsers   int       `json:"maxUsers"`
	MaxSpaces  int       `json:"maxSpaces,omitempty"`
	ExpiresAt  time.Time `json:"expiresAt"`
	IssuedAt   time.Time `json:"issuedAt"`
	Features   []string  `json:"features,omitempty"` // analytics | kg | multimodal
	OrderRef   string    `json:"orderRef,omitempty"`
}

// SignPayload 用 Ed25519 私钥签发 License 文件内容。
func SignPayload(p LicensePayload, priv ed25519.PrivateKey) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, raw)
	return base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// VerifyLicense 验签并解析负载（P-05：签名无效/负载篡改必失败）。
func VerifyLicense(token string, pub ed25519.PublicKey) (*LicensePayload, error) {
	var payload, sigB64 string
	if n := len(token); n > 0 {
		for i := 0; i < n; i++ {
			if token[i] == '.' {
				payload, sigB64 = token[:i], token[i+1:]
				break
			}
		}
	}
	if payload == "" || sigB64 == "" {
		return nil, fmt.Errorf("license 格式非法（缺少签名分隔）")
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("license 负载编码非法: %w", err)
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return nil, fmt.Errorf("license 签名编码非法: %w", err)
	}
	if !ed25519.Verify(pub, raw, sig) {
		return nil, fmt.Errorf("license 签名无效")
	}
	var p LicensePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("license 负载解析失败: %w", err)
	}
	return &p, nil
}

// CheckClockRollback 时钟回拨检测：当前时间显著早于最近运行时间即拒绝。
func CheckClockRollback(now, lastSeen time.Time, tolerance time.Duration) error {
	if !lastSeen.IsZero() && now.Before(lastSeen.Add(-tolerance)) {
		return fmt.Errorf("检测到时钟回拨（当前 %s 早于最近运行 %s），拒绝激活", now.Format("2006-01-02"), lastSeen.Format("2006-01-02"))
	}
	return nil
}
