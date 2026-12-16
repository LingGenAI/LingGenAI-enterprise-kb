// Package assets 实现模型资产管理（REQ-19，T-MODEL-06 起步）。
// 资产加载前必须通过 SHA256 完整性校验（正确性属性 P-19）。
package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// VerifyFileSHA256 校验文件 SHA256 是否与期望值一致。
// wantHex 允许带 "sha256:" 前缀，大小写不敏感；任何不匹配均返回错误，调用方不得加载资产。
func VerifyFileSHA256(path, wantHex string) error {
	want := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(wantHex)), "sha256:")
	if len(want) != sha256.Size*2 {
		return fmt.Errorf("assets: 期望哈希长度非法（%d），应为 %d 位十六进制", len(want), sha256.Size*2)
	}
	if _, err := hex.DecodeString(want); err != nil {
		return fmt.Errorf("assets: 期望哈希不是合法十六进制: %w", err)
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("assets: 打开资产失败: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("assets: 读取资产失败: %w", err)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("assets: SHA256 校验失败 got=%s want=%s", got, want)
	}
	return nil
}
