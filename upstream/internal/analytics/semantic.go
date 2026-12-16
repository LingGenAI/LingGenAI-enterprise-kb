// semantic.go — 语义层指标口径与 metric_query（T-BI-02，REQ-18.2）。
// P-16：同一指标经 metric_query 任意问法，生成 SQL 的度量与过滤口径等价（口径集中定义）。
package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MetricService 语义层服务。
type MetricService struct{ db *gorm.DB }

// NewMetricService 创建语义层服务。
func NewMetricService(db *gorm.DB) *MetricService { return &MetricService{db: db} }

// Create 登记指标。
func (s *MetricService) Create(ctx context.Context, m *Metric) error {
	m.ID = uuid.NewString()
	return s.db.WithContext(ctx).Create(m).Error
}

// Get 按 code 获取指标（租户隔离）。
func (s *MetricService) Get(ctx context.Context, tenantID uint64, code string) (*Metric, error) {
	var m Metric
	err := s.db.WithContext(ctx).Where("tenant_id = ? AND code = ?", tenantID, code).First(&m).Error
	return &m, err
}

// List 返回租户全部指标。
func (s *MetricService) List(ctx context.Context, tenantID uint64) ([]Metric, error) {
	var out []Metric
	err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("code ASC").Find(&out).Error
	return out, err
}

// MetricQuery 语义层直出 SQL（P-16 口径一致）：
// 指标度量、口径过滤、维度、时间维度统一由指标定义派生，与问法无关。
func MetricQuery(m *Metric, dims []string, timeRange string) (string, error) {
	if m.Expression == "" {
		return "", fmt.Errorf("指标 %s 缺少度量表达式", m.Code)
	}
	selectDims := ""
	if len(dims) > 0 {
		selectDims = ", " + strings.Join(dims, ", ")
	}
	where := []string{}
	if m.FilterDef != "" && m.FilterDef != "{}" {
		var filters map[string]string
		if err := json.Unmarshal([]byte(m.FilterDef), &filters); err == nil {
			for k, v := range filters {
				where = append(where, fmt.Sprintf("%s = '%s'", k, v))
			}
		}
	}
	if timeRange != "" && m.TimeDim != "" {
		where = append(where, fmt.Sprintf("%s >= '%s'", m.TimeDim, timeRange))
	}
	sql := fmt.Sprintf("SELECT %s AS value%s FROM lgk_dataset", m.Expression, selectDims)
	if len(where) > 0 {
		sql += " WHERE " + strings.Join(where, " AND ")
	}
	if len(dims) > 0 {
		sql += " GROUP BY " + strings.Join(dims, ", ")
	}
	return sql, nil
}
