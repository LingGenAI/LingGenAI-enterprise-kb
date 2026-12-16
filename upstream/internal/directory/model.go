// Package directory 企业平台组织/用户只读同步（T-PLAT-03，REQ-10.3）。
// 只读目录适配器：从企业平台 REST 目录接口拉取用户清单写入本地只读缓存，
// 供空间授权分配成员；本地不做组织编辑（轻量组织管理）。
package directory

import (
	"time"
)

// User 目录用户（lgk_directory_user 缓存表）。
type User struct {
	ID         string    `json:"id" gorm:"type:varchar(64);primaryKey"`
	TenantID   uint64    `json:"tenant_id" gorm:"index:idx_lgk_dir_user_tenant"`
	ExternalID string    `json:"external_id" gorm:"type:varchar(128);index:idx_lgk_dir_user_tenant"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Dept       string    `json:"dept"`
	Raw        string    `json:"raw" gorm:"type:text"` // 原始 JSON（字段保留）
	SyncedAt   time.Time `json:"synced_at"`
}

// TableName 指定自研表名。
func (User) TableName() string { return "lgk_directory_user" }
