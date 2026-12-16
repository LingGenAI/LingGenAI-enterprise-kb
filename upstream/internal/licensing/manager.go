// manager.go — 授权状态管理（T-LIC-03，REQ-13.1/13.5）。
// 离线激活（验签文件导入）、状态查询、写路径门控、时钟回拨检测、到期提醒。
package licensing

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Manager 授权状态管理器。
type Manager struct {
	mu       sync.RWMutex
	pub      ed25519.PublicKey
	state    *LicenseState
	lastSeen time.Time
	statePath string
}

// NewManager 创建授权管理器（公钥用于验签；statePath 为状态持久化文件）。
func NewManager(pub ed25519.PublicKey, statePath string) *Manager {
	return &Manager{pub: pub, state: NewLicenseState(nil, time.Now()), statePath: statePath}
}

// Activate 离线激活：验签 → 状态置 active → 记录运行时间。
func (m *Manager) Activate(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	payload, err := VerifyLicense(token, m.pub)
	if err != nil {
		return err
	}
	if err := CheckClockRollback(time.Now(), m.lastSeen, time.Hour); err != nil {
		return err
	}
	m.state = NewLicenseState(payload, time.Now())
	m.lastSeen = time.Now()
	return m.persist()
}

// CanWrite 写路径许可（P-04 到期写拒读通）。
func (m *Manager) CanWrite() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state.CanWrite()
}

// Status 授权信息（状态/版本/到期/提醒）。
type Status struct {
	State     State     `json:"state"`
	Edition   Edition   `json:"edition"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Warning   bool      `json:"warning"`
}

// Status 返回授权信息。
func (m *Manager) Status() Status {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return Status{
		State: m.state.State(), Edition: m.state.Edition(),
		ExpiresAt: m.state.expiresAt, Warning: m.state.ExpiryWarning(time.Now()),
	}
}

type persistedState struct {
	State    State     `json:"state"`
	Edition  Edition   `json:"edition"`
	ExpiresAt time.Time `json:"expires_at"`
	LastSeen time.Time `json:"last_seen"`
}

func (m *Manager) persist() error {
	if m.statePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(m.statePath), 0o700); err != nil {
		return err
	}
	raw, _ := json.Marshal(persistedState{State: m.state.State(), Edition: m.state.Edition(), ExpiresAt: m.state.expiresAt, LastSeen: m.lastSeen})
	return os.WriteFile(m.statePath, raw, 0o600)
}
