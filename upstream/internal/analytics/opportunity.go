// opportunity.go — 商机挖掘（T-BI-06，REQ-18.5）。
// P-18：任意线索输出必须同时附数据依据（metrics 非空）与文档引用（evidence_refs 非空可解析），
// 禁止无证据断言。
package analytics

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CustomerMetrics 客户指标（结构化依据）。
type CustomerMetrics struct {
	CustomerRef  string  `json:"customer_ref"`
	CommCount    int     `json:"comm_count"`    // 近 90 天沟通次数
	OrderAmount  float64 `json:"order_amount"`  // 近 90 天下单金额
	OrderDelta   float64 `json:"order_delta"`   // 下单金额环比变化（负为下降）
	PaymentOverdueDays int `json:"payment_overdue_days"` // 回款逾期天数
}

// OpportunityService 商机挖掘服务。
type OpportunityService struct{ db *gorm.DB }

// NewOpportunityService 创建商机服务。
func NewOpportunityService(db *gorm.DB) *OpportunityService { return &OpportunityService{db: db} }

// RuleCommHighOrderDown 规则：沟通频繁（comm_count>=5）但下单下降（order_delta<0）。
func RuleCommHighOrderDown(m CustomerMetrics) bool {
	return m.CommCount >= 5 && m.OrderDelta < 0
}

// RulePaymentOverdue 规则：回款逾期 >= 30 天。
func RulePaymentOverdue(m CustomerMetrics) bool {
	return m.PaymentOverdueDays >= 30
}

// Scan 执行商机扫描：命中规则的客户生成线索（必须同时附指标与文档引用）。
// evidenceSearch 为知识库非结构化证据检索（邮件/CRM 沟通记录），返回文档引用列表。
func (s *OpportunityService) Scan(
	ctx context.Context, tenantID uint64, metrics []CustomerMetrics,
	evidenceSearch func(customerRef string) ([]string, error),
) ([]*Opportunity, error) {
	var out []*Opportunity
	for _, m := range metrics {
		rule := ""
		suggestion := ""
		switch {
		case RuleCommHighOrderDown(m):
			rule = "comm_high_order_down"
			suggestion = "沟通频繁但下单下降，建议优先回访：核对需求变化与竞品动态，安排技术交流。"
		case RulePaymentOverdue(m):
			rule = "payment_overdue"
			suggestion = "回款逾期超过 30 天，建议财务与销售联合跟进催收，评估信用额度。"
		default:
			continue
		}
		evidence, err := evidenceSearch(m.CustomerRef)
		if err != nil {
			return nil, fmt.Errorf("客户 %s 证据检索失败: %w", m.CustomerRef, err)
		}
		// P-18：无文档引用不出线索（禁止无证据断言）
		if len(evidence) == 0 {
			continue
		}
		metricsRaw, _ := json.Marshal(m)
		evidenceRaw, _ := json.Marshal(evidence)
		opp := &Opportunity{
			ID:           uuid.NewString(),
			TenantID:     tenantID,
			CustomerRef:  m.CustomerRef,
			RuleCode:     rule,
			Metrics:      string(metricsRaw),
			EvidenceRefs: string(evidenceRaw),
			Suggestion:   suggestion,
			Status:       "open",
		}
		if err := s.db.WithContext(ctx).Create(opp).Error; err != nil {
			return nil, err
		}
		out = append(out, opp)
	}
	return out, nil
}

// List 返回租户商机线索（可按状态过滤）。
func (s *OpportunityService) List(ctx context.Context, tenantID uint64, status string) ([]*Opportunity, error) {
	var out []*Opportunity
	q := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&out).Error
	return out, err
}
