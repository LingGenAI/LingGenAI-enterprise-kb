package directory

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SyncConfig 目录 REST 拉取配置（声明式，与 rest-api 连接器同族）。
type SyncConfig struct {
	BaseURL  string
	Path     string
	Headers  map[string]string
	ItemsPath string
	// 字段映射：外部 ID/姓名/邮箱/部门
	IDField    string
	NameField  string
	EmailField string
	DeptField  string
}

// Service 只读目录服务。
type Service struct {
	db         *gorm.DB
	httpClient *http.Client
}

// NewService 创建目录服务。
func NewService(db *gorm.DB) *Service {
	return &Service{db: db, httpClient: &http.Client{Timeout: 30 * time.Second}}
}

// jsonPath 按 "a.b.c" 路径取值。
func jsonPath(v any, path string) any {
	if path == "" {
		return v
	}
	cur := v
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[seg]
		if !ok {
			return nil
		}
	}
	return cur
}

func jsonString(v any) string {
	switch vv := v.(type) {
	case nil:
		return ""
	case string:
		return vv
	default:
		raw, _ := json.Marshal(vv)
		return string(raw)
	}
}

// SyncFromREST 拉取用户清单并全量替换本地只读缓存（tenant 隔离）。
func (s *Service) SyncFromREST(ctx context.Context, tenantID uint64, cfg SyncConfig) (int, error) {
	if cfg.BaseURL == "" || cfg.Path == "" || cfg.ItemsPath == "" || cfg.IDField == "" {
		return 0, fmt.Errorf("base_url/path/items_path/id_field 必填")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.BaseURL+cfg.Path, nil)
	if err != nil {
		return 0, err
	}
	for k, v := range cfg.Headers {
		req.Header.Set(k, v)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("directory http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return 0, err
	}
	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return 0, err
	}
	items, ok := jsonPath(decoded, cfg.ItemsPath).([]any)
	if !ok {
		return 0, fmt.Errorf("items_path %q 不是 JSON 数组", cfg.ItemsPath)
	}

	now := time.Now()
	return len(items), s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 全量替换该租户目录缓存（只读同步语义）
		if err := tx.Where("tenant_id = ?", tenantID).Delete(&User{}).Error; err != nil {
			return err
		}
		for _, item := range items {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			raw, _ := json.Marshal(m)
			u := &User{
				ID:         fmt.Sprintf("%d:%s", tenantID, jsonString(jsonPath(m, cfg.IDField))),
				TenantID:   tenantID,
				ExternalID: jsonString(jsonPath(m, cfg.IDField)),
				Name:       jsonString(jsonPath(m, cfg.NameField)),
				Email:      jsonString(jsonPath(m, cfg.EmailField)),
				Dept:       jsonString(jsonPath(m, cfg.DeptField)),
				Raw:        string(raw),
				SyncedAt:   now,
			}
			if u.ExternalID == "" {
				continue
			}
			if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(u).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ListUsers 返回租户目录用户（供空间授权分配）。
func (s *Service) ListUsers(ctx context.Context, tenantID uint64) ([]User, error) {
	var out []User
	err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("name ASC").Find(&out).Error
	return out, err
}
