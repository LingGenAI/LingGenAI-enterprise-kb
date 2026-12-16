// state.go — 授权状态机与降级策略（T-LIC-02，REQ-13.3/13.4）。
// P-04：到期后写操作全部拒绝、读操作全部可用、数据零变更。
package licensing

import "time"

// State 授权状态。
type State string

const (
	StateTrial   State = "trial"
	StateActive  State = "active"
	StateExpired State = "expired"
	StateInvalid State = "invalid"
)

// LicenseState 授权状态机（edition + state + 到期时间）。
type LicenseState struct {
	state    State
	edition  Edition
	expiresAt time.Time
}

// NewLicenseState 由验签后的负载构造状态（未激活时为 trial）。
func NewLicenseState(p *LicensePayload, now time.Time) *LicenseState {
	if p == nil {
		return &LicenseState{state: StateTrial, edition: EditionTrial}
	}
	st := &LicenseState{state: StateActive, expiresAt: p.ExpiresAt}
	switch p.Edition {
	case "ent":
		st.edition = EditionENT
	default:
		st.edition = EditionLite
	}
	if !p.ExpiresAt.IsZero() && now.After(p.ExpiresAt) {
		st.state = StateExpired
	}
	return st
}

// State 返回当前状态。
func (s *LicenseState) State() State { return s.state }

// Edition 返回版本。
func (s *LicenseState) Edition() Edition { return s.edition }

// CanWrite 写路径许可（P-04：expired/invalid 时写全拒）。
func (s *LicenseState) CanWrite() bool {
	return s.state != StateExpired && s.state != StateInvalid
}

// CanRead 读路径许可（P-04：任何状态读全通，数据零删除）。
func (s *LicenseState) CanRead() bool { return true }

// Expired 是否已到期。
func (s *LicenseState) Expired() bool { return s.state == StateExpired }

// ExpiryWarning 到期前 30 天提醒（REQ-22.5）。
func (s *LicenseState) ExpiryWarning(now time.Time) bool {
	return s.state == StateActive && !s.expiresAt.IsZero() && now.Add(30*24*time.Hour).After(s.expiresAt)
}
