// Package analytics ChatBI 经营分析（T-BI-01~06，REQ-18）。
// 子模块：dataset（分析数据集物化）、semantic（语义层/指标口径）、
// executor（DuckDB 只读执行器）、report（图表报表）、opportunity（商机挖掘）。
// 约束：业务库只读（P-15）；SQL 统一经执行器静态校验；口径经语义层一致（P-16）。
package analytics

import "time"

// Dataset 分析数据集（lgk_dataset）。
type Dataset struct {
	ID             string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	TenantID       uint64    `json:"tenant_id" gorm:"index:idx_lgk_dataset_tenant"`
	Name           string    `json:"name"`
	SourceType     string    `json:"source_type"` // erp-db | rest-api | file
	SourceRef      string    `json:"source_ref" gorm:"type:text"` // 连接器配置引用（JSON）
	Engine         string    `json:"engine" gorm:"default:duckdb"` // duckdb | doris
	Table          string    `json:"table_name" gorm:"column:table_name"`
	Schema         string    `json:"schema" gorm:"type:text"` // 列定义（JSON）
	RefreshCron    string    `json:"refresh_cron"`
	IncrementField string    `json:"increment_field"`
	DatasetVersion int64     `json:"dataset_version"`
	LastRefreshAt  *time.Time `json:"last_refresh_at"`
	LastStatus     string    `json:"last_status"` // success | failed | refreshing
	LastError      string    `json:"last_error" gorm:"type:text"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (Dataset) TableName() string { return "lgk_dataset" }

// Metric 语义层指标（lgk_metric）。
type Metric struct {
	ID        string `json:"id" gorm:"type:varchar(36);primaryKey"`
	TenantID  uint64 `json:"tenant_id" gorm:"index:idx_lgk_metric_tenant"`
	Name      string `json:"name"`
	Code      string `json:"code" gorm:"index:idx_lgk_metric_tenant"`
	Expression string `json:"expression"` // 度量表达式（如 SUM(order_amount)）
	Agg       string `json:"agg"`        // sum | count | avg | max | min
	FilterDef string `json:"filter_def" gorm:"type:text"` // 口径过滤（JSON，如 status='已审核'）
	TimeDim   string `json:"time_dim"`
	Dimensions string `json:"dimensions" gorm:"type:text"` // 可分析维度（JSON 数组）
	Synonyms  string `json:"synonyms" gorm:"type:text"`   // 同义业务术语（JSON 数组）
	Description string `json:"description" gorm:"type:text"`
}

func (Metric) TableName() string { return "lgk_metric" }

// Report 经营分析报表（lgk_report）。
type Report struct {
	ID              string     `json:"id" gorm:"type:varchar(36);primaryKey"`
	TenantID        uint64     `json:"tenant_id" gorm:"index:idx_lgk_report_tenant"`
	Name            string     `json:"name"`
	Definition      string     `json:"definition" gorm:"type:text"` // 指标+维度+图表配置（JSON）
	ScheduleCron    string     `json:"schedule_cron"`
	LastGeneratedAt *time.Time `json:"last_generated_at"`
}

func (Report) TableName() string { return "lgk_report" }

// Opportunity 商机线索（lgk_opportunity）。
type Opportunity struct {
	ID           string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	TenantID     uint64    `json:"tenant_id" gorm:"index:idx_lgk_opp_tenant"`
	CustomerRef  string    `json:"customer_ref"`
	RuleCode     string    `json:"rule_code"` // comm_high_order_down | payment_overdue 等
	Metrics      string    `json:"metrics" gorm:"type:text"`         // 指标数值（JSON）
	EvidenceRefs string    `json:"evidence_refs" gorm:"type:text"`   // 文档引用列表（JSON）
	Suggestion   string    `json:"suggestion" gorm:"type:text"`
	Status       string    `json:"status" gorm:"default:open"` // open | following | won | lost
	CreatedAt    time.Time `json:"created_at"`
}

func (Opportunity) TableName() string { return "lgk_opportunity" }
