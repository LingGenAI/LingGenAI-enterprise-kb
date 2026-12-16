// Package terms 专业术语词典（T-PARSE-03，REQ-07.4/08.3）。
// 词典按知识库维护（KnowledgeBaseID 为空时为空间级共享词典），
// 三个作用点：① 切片边界保护（ProtectedTerms → chunker）
// ② 查询侧同义扩展与归一化（M4 T-RET-04）③ 关键词检索整词保留（M4 T-RET-01）。
package terms

import (
	"time"
)

// TermEntry 术语条目（lgk_term_entry）。
type TermEntry struct {
	ID              string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	TenantID        uint64    `json:"tenant_id" gorm:"index:idx_lgk_term_kb"`
	KnowledgeBaseID string    `json:"knowledge_base_id" gorm:"type:varchar(36);index:idx_lgk_term_kb"`
	Term            string    `json:"term" gorm:"type:varchar(255);not null"`
	Aliases         string    `json:"aliases" gorm:"type:text"` // JSON 数组：别名/缩写/型号对照
	Category        string    `json:"category" gorm:"type:varchar(64)"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName 指定自研表名（lgk_ 前缀隔离）。
func (TermEntry) TableName() string { return "lgk_term_entry" }
