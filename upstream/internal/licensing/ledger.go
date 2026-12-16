// ledger.go — 订单与签发台账（T-LIC-04/T-PAY-01，REQ-22.3）。
// 开发者侧本地 JSONL 台账：订单登记→收款确认→License 签发→仓库授权，以 licenseId/orderRef 对账。
package licensing

import (
	"encoding/json"
	"os"
	"time"
)

// LedgerEntry 台账条目。
type LedgerEntry struct {
	LicenseID string    `json:"licenseId"`
	OrderRef  string    `json:"orderRef"`
	Licensee  string    `json:"licensee"`
	Edition   string    `json:"edition"`
	Sites     int       `json:"sites"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	PaidAt    time.Time `json:"paidAt,omitempty"`
	IssuedAt  time.Time `json:"issuedAt"`
	RepoAccessGranted bool `json:"repoAccessGranted"`
}

// AppendLedger 追加台账（JSONL，私钥与签发产物不入库的原则下，台账本身仅本地留存）。
func AppendLedger(path string, e LedgerEntry) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}
