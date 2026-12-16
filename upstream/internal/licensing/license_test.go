package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"
)

func testKeys(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSignAndVerify(t *testing.T) {
	pub, priv := testKeys(t)
	payload := LicensePayload{
		LicenseID: "LGK-1", Licensee: "示例企业", Edition: "ent",
		Sites: 1, MaxUsers: 50, IssuedAt: time.Now(), ExpiresAt: time.Now().AddDate(1, 0, 0),
	}
	token, err := SignPayload(payload, priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyLicense(token, pub)
	if err != nil {
		t.Fatal(err)
	}
	if got.Licensee != payload.Licensee || got.Edition != payload.Edition {
		t.Fatalf("负载不一致: %+v", got)
	}
}

// P-05：任意字节翻转必验签失败。
func TestVerifyLicense_TamperAlwaysFails(t *testing.T) {
	pub, priv := testKeys(t)
	token, err := SignPayload(LicensePayload{LicenseID: "LGK-1", Licensee: "A"}, priv)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(token); i++ {
		tampered := []byte(token)
		tampered[i] ^= 0x01
		if _, err := VerifyLicense(string(tampered), pub); err == nil {
			t.Fatalf("第 %d 字节篡改后验签通过", i)
		}
	}
	// 错误公钥也应失败
	pub2, _ := func() (ed25519.PublicKey, ed25519.PrivateKey) {
		p, k, _ := ed25519.GenerateKey(rand.Reader)
		return p, k
	}()
	if _, err := VerifyLicense(token, pub2); err == nil {
		t.Fatal("错误公钥验签通过")
	}
}

// P-04：到期后写全拒、读全通。
func TestLicenseState_ExpiredReadWrite(t *testing.T) {
	expired := NewLicenseState(&LicensePayload{Edition: "ent", ExpiresAt: time.Now().Add(-time.Hour)}, time.Now())
	if expired.State() != StateExpired {
		t.Fatalf("应为 expired: %s", expired.State())
	}
	if expired.CanWrite() {
		t.Fatal("到期后写应被拒绝")
	}
	if !expired.CanRead() {
		t.Fatal("到期后读应保留")
	}
	trial := NewLicenseState(nil, time.Now())
	if trial.Edition() != EditionTrial || trial.State() != StateTrial {
		t.Fatalf("未激活应为 trial: %+v", trial)
	}
}

func TestCheckClockRollback(t *testing.T) {
	lastSeen := time.Now()
	if err := CheckClockRollback(lastSeen.Add(-24*time.Hour), lastSeen, time.Hour); err == nil {
		t.Fatal("时钟回拨应被拒绝")
	}
	if err := CheckClockRollback(lastSeen, lastSeen, time.Hour); err != nil {
		t.Fatalf("正常时间应通过: %v", err)
	}
}

func TestExpiryWarning(t *testing.T) {
	now := time.Now()
	s := NewLicenseState(&LicensePayload{Edition: "ent", ExpiresAt: now.Add(15 * 24 * time.Hour)}, now)
	if !s.ExpiryWarning(now) {
		t.Fatal("到期前 30 天应提醒")
	}
}
