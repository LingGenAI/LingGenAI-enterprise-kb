// lgk-license — License 签发与校验 CLI（T-LIC-04）。
// 用法：
//   LGK_PRIVATE_KEY_FILE=/path/private.pem lgk-license sign \
//     --licensee "示例企业" --edition ent --sites 1 --users 50 --days 365 --order ORD-001 --out customer.lgk-license --ledger licensing/ledger.jsonl
//   LGK_PUBLIC_KEY_FILE=/path/public.pem lgk-license verify --file customer.lgk-license
// 私钥仅经环境变量/文件传入，不入库；签发记录追加本地台账。
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/Tencent/WeKnora/internal/licensing"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "sign":
		signCmd := flag.NewFlagSet("sign", flag.ExitOnError)
		licensee := signCmd.String("licensee", "", "被授权企业")
		edition := signCmd.String("edition", "lite", "lite | ent")
		sites := signCmd.Int("sites", 1, "站点数")
		users := signCmd.Int("users", 10, "用户数上限")
		days := signCmd.Int("days", 365, "授权天数")
		order := signCmd.String("order", "", "订单号（对账）")
		out := signCmd.String("out", "", "输出 .lgk-license 文件路径")
		ledger := signCmd.String("ledger", "", "台账 JSONL 路径（可选）")
		_ = signCmd.Parse(os.Args[2:])
		privKey := ed25519.PrivateKey(mustKey("LGK_PRIVATE_KEY_FILE"))
		now := time.Now().UTC()
		payload := licensing.LicensePayload{
			LicenseID: fmt.Sprintf("LGK-%d", now.UnixNano()),
			Licensee:  *licensee, Product: "LingGenAI-enterprise-kb",
			Edition: *edition, Sites: *sites, MaxUsers: *users,
			IssuedAt: now, ExpiresAt: now.AddDate(0, 0, *days), OrderRef: *order,
		}
		token, err := licensing.SignPayload(payload, privKey)
		if err != nil {
			fatal(err)
		}
		if err := os.WriteFile(*out, []byte(token), 0o600); err != nil {
			fatal(err)
		}
		if *ledger != "" {
			if err := licensing.AppendLedger(*ledger, licensing.LedgerEntry{
				LicenseID: payload.LicenseID, OrderRef: *order, Licensee: *licensee,
				Edition: *edition, Sites: *sites, IssuedAt: now, RepoAccessGranted: true,
			}); err != nil {
				fatal(err)
			}
		}
		fmt.Println("签发完成:", *out, "licenseId:", payload.LicenseID)
	case "verify":
		verifyCmd := flag.NewFlagSet("verify", flag.ExitOnError)
		file := verifyCmd.String("file", "", ".lgk-license 文件")
		_ = verifyCmd.Parse(os.Args[2:])
		pubKey := ed25519.PublicKey(mustKey("LGK_PUBLIC_KEY_FILE"))
		raw, err := os.ReadFile(*file)
		if err != nil {
			fatal(err)
		}
		payload, err := licensing.VerifyLicense(string(raw), pubKey)
		if err != nil {
			fatal(err)
		}
		out, _ := json.MarshalIndent(payload, "", "  ")
		fmt.Println(string(out))
	default:
		usage()
	}
}

func mustKey(env string) []byte {
	path := os.Getenv(env)
	if path == "" {
		fatal(fmt.Errorf("环境变量 %s 未设置（私钥/公钥文件路径）", env))
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fatal(err)
	}
	key, err := base64.RawURLEncoding.DecodeString(string(raw))
	if err != nil {
		fatal(err)
	}
	return key
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: lgk-license sign|verify [flags]（私钥经 LGK_PRIVATE_KEY_FILE 传入）")
	os.Exit(2)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "错误:", err)
	os.Exit(1)
}
