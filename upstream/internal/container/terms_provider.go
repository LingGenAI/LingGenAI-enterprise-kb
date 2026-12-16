// terms_provider.go — 知识库术语提供者（UP-028）：实现 sqlite.TermsProvider 接口。
package container

import (
	"context"

	"github.com/Tencent/WeKnora/internal/terms"
	"gorm.io/gorm"
)

// kbTermsProvider 从 lgk_term_entry 加载词表与同义扩展。
type kbTermsProvider struct{ db *gorm.DB }

func (p *kbTermsProvider) tenantOf(kbID string) uint64 {
	var tenantID uint64
	if err := p.db.Raw("SELECT tenant_id FROM knowledge_bases WHERE id = ?", kbID).Scan(&tenantID).Error; err != nil {
		return 0
	}
	return tenantID
}

// Terms 返回知识库术语词表（term+aliases）。
func (p *kbTermsProvider) Terms(kbID string) []string {
	list, err := terms.NewService(p.db).ProtectedTerms(context.Background(), p.tenantOf(kbID), kbID)
	if err != nil {
		return nil
	}
	return list
}

// Expand 返回查询相关的同义组集合。
func (p *kbTermsProvider) Expand(kbID, query string) []string {
	list, err := terms.NewService(p.db).ExpandQuery(context.Background(), p.tenantOf(kbID), kbID, query)
	if err != nil {
		return nil
	}
	return list
}
