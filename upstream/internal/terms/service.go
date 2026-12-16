package terms

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service 术语词典服务（GORM 实现）。
type Service struct{ db *gorm.DB }

// NewService 创建术语服务。
func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// ListTerms 返回知识库词典（含空间级共享词典，按术语排序）。
func (s *Service) ListTerms(ctx context.Context, tenantID uint64, kbID string) ([]TermEntry, error) {
	var out []TermEntry
	err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND (knowledge_base_id = ? OR knowledge_base_id = '')", tenantID, kbID).
		Order("term ASC").Find(&out).Error
	return out, err
}

// SetTerms 全量替换知识库词典（事务内删除旧条目后批量插入）。
func (s *Service) SetTerms(ctx context.Context, tenantID uint64, kbID string, entries []TermEntry) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tenant_id = ? AND knowledge_base_id = ?", tenantID, kbID).
			Delete(&TermEntry{}).Error; err != nil {
			return err
		}
		for i := range entries {
			e := entries[i]
			e.ID = uuid.NewString()
			e.TenantID = tenantID
			e.KnowledgeBaseID = kbID
			if err := tx.Create(&e).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ProtectedTerms 展开术语与别名为切片保护词表（供 chunker.SplitterConfig.ProtectedTerms）。
func (s *Service) ProtectedTerms(ctx context.Context, tenantID uint64, kbID string) ([]string, error) {
	entries, err := s.ListTerms(ctx, tenantID, kbID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, e := range entries {
		if e.Term != "" && !seen[e.Term] {
			out = append(out, e.Term)
			seen[e.Term] = true
		}
		var aliases []string
		if err := json.Unmarshal([]byte(e.Aliases), &aliases); err == nil {
			for _, a := range aliases {
				if a != "" && !seen[a] {
					out = append(out, a)
					seen[a] = true
				}
			}
		}
	}
	return out, nil
}

// ExpandQuery 查询侧同义扩展（M4 T-RET-04 预留实现）：返回查询词的术语同义组。
// 命中术语或其别名时，返回该条目的全部同义词（含术语本体）。
func (s *Service) ExpandQuery(ctx context.Context, tenantID uint64, kbID string, query string) ([]string, error) {
	entries, err := s.ListTerms(ctx, tenantID, kbID)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, e := range entries {
		var aliases []string
		_ = json.Unmarshal([]byte(e.Aliases), &aliases)
		group := append([]string{e.Term}, aliases...)
		for _, g := range group {
			if g != "" && containsFold(query, g) {
				for _, x := range group {
					if !seen[x] {
						out = append(out, x)
						seen[x] = true
					}
				}
				break
			}
		}
	}
	return out, nil
}

func containsFold(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (s == sub || len(sub) > 0 && indexFold(s, sub) >= 0)
}

func indexFold(s, sub string) int {
	ls, lsub := len(s), len(sub)
	for i := 0; i+lsub <= ls; i++ {
		if equalFold(s[i:i+lsub], sub) {
			return i
		}
	}
	return -1
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
