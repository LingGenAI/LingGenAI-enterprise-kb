package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"
)

func TestManagerActivateAndGate(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(pub, "")
	if m.Status().State != StateTrial {
		t.Fatalf("初始应为 trial: %+v", m.Status())
	}
	// 签发有效 License
	payload := LicensePayload{
		LicenseID: "LGK-1", Licensee: "测试企业", Edition: "ent",
		Sites: 1, MaxUsers: 50, ExpiresAt: time.Now().AddDate(1, 0, 0), IssuedAt: time.Now(),
	}
	token, err := SignPayload(payload, priv)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Activate(token); err != nil {
		t.Fatal(err)
	}
	if m.Status().State != StateActive || m.Status().Edition != EditionENT {
		t.Fatalf("激活后状态错误: %+v", m.Status())
	}
	if !m.CanWrite() {
		t.Fatal("有效授权写应放行")
	}
	// 篡改激活应失败
	if err := m.Activate(token[:len(token)-2] + "xx"); err == nil {
		t.Fatal("篡改 license 应拒绝激活")
	}
}

func TestManagerExpiredGate(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(pub, "")
	payload := LicensePayload{
		LicenseID: "LGK-2", Licensee: "测试企业", Edition: "lite",
		ExpiresAt: time.Now().Add(-time.Hour), IssuedAt: time.Now().Add(-24 * time.Hour),
	}
	token, _ := SignPayload(payload, priv)
	if err := m.Activate(token); err != nil {
		t.Fatal(err)
	}
	if m.CanWrite() {
		t.Fatal("到期后写应被拒绝（P-04）")
	}
	if m.Status().State != StateExpired {
		t.Fatalf("应为 expired: %+v", m.Status())
	}
}
