// terms_provider.go — 容器装配辅助（UP-028）：向 sqlite 检索库注入术语提供者。
package sqlite

import (
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// RegisterTermsProvider 若 repo 为 sqlite 实现则注入术语提供者，否则静默忽略。
func RegisterTermsProvider(repo interfaces.RetrieveEngineRepository, provider TermsProvider) {
	if r, ok := repo.(*sqliteRepository); ok {
		r.SetTermsProvider(provider)
	}
}
