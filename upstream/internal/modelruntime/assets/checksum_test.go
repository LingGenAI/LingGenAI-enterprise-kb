package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"pgregory.net/rapid"
)

func writeTemp(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "asset.bin")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("写临时资产失败: %v", err)
	}
	return path
}

func shaHex(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func TestVerifyFileSHA256_OK(t *testing.T) {
	content := []byte("lgk-model-asset")
	path := writeTemp(t, content)
	if err := VerifyFileSHA256(path, shaHex(content)); err != nil {
		t.Fatalf("期望校验通过，实际: %v", err)
	}
	// 允许 sha256: 前缀与大写
	if err := VerifyFileSHA256(path, "sha256:"+shaHex(content)); err != nil {
		t.Fatalf("带前缀校验应通过: %v", err)
	}
}

func TestVerifyFileSHA256_InvalidWant(t *testing.T) {
	path := writeTemp(t, []byte("x"))
	if err := VerifyFileSHA256(path, "abc"); err == nil {
		t.Fatal("长度非法的期望哈希应报错")
	}
	if err := VerifyFileSHA256(path, "zz"); err == nil {
		t.Fatal("非法期望哈希应报错")
	}
}

// P-19：对资产任意字节翻转，SHA256 校验必失败，且不得影响已有索引（调用方拒绝加载）。
func TestVerifyFileSHA256_Property_TamperAlwaysFails(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		content := rapid.SliceOfN(rapid.Byte(), 1, 2048).Draw(rt, "content")
		idx := rapid.IntRange(0, len(content)-1).Draw(rt, "idx")
		mask := rapid.Byte().Draw(rt, "mask") | 0x01 // 保证非零，内容必改变

		want := shaHex(content)
		tampered := make([]byte, len(content))
		copy(tampered, content)
		tampered[idx] ^= mask

		path := writeTemp(t, tampered)
		if err := VerifyFileSHA256(path, want); err == nil {
			rt.Fatalf("篡改后的资产通过了校验（idx=%d mask=%x）", idx, mask)
		}
	})
}
