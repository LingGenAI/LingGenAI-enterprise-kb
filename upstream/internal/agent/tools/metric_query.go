// metric_query.go — 语义层指标查询工具（T-BI-05，REQ-18.2/18.6）。
// metric_query：优先于自由 Text2SQL，保证指标口径一致（P-16）。
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Tencent/WeKnora/internal/analytics"
	"github.com/Tencent/WeKnora/internal/types"
)

// MetricQueryInput 指标查询输入。
type MetricQueryInput struct {
	Code      string   `json:"code" jsonschema:"语义层指标编码（如 order_amount / payment_rate）"`
	Dims      []string `json:"dims,omitempty" jsonschema:"分析维度（如 region/customer/order_month）"`
	TimeRange string   `json:"time_range,omitempty" jsonschema:"时间下限（如 2026-01-01）"`
}

// MetricQueryTool 语义层指标查询工具（直出 SQL 并只读执行）。
type MetricQueryTool struct {
	BaseTool
	metrics  *analytics.MetricService
	executor *analytics.Executor
	tenantID uint64
}

// NewMetricQueryTool 创建指标查询工具。
func NewMetricQueryTool(metrics *analytics.MetricService, executor *analytics.Executor, tenantID uint64) *MetricQueryTool {
	return &MetricQueryTool{
		BaseTool: NewBaseTool("metric_query",
			"Query business metrics through the semantic layer (preferred over free-form SQL). "+
				"Given a metric code (e.g. order_amount, payment_rate), optional dimensions and time range, "+
				"returns the metric value(s) with the exact SQL and business caliber used. "+
				"Always prefer this tool for defined metrics to keep business calibers consistent.",
			mustSchema(`{"type":"object","properties":{"code":{"type":"string","description":"metric code"},"dims":{"type":"array","items":{"type":"string"}},"time_range":{"type":"string"}},"required":["code"]}`)),
		metrics: metrics, executor: executor, tenantID: tenantID,
	}
}

// Execute 执行指标查询（语义层直出 SQL → 只读执行）。
func (t *MetricQueryTool) Execute(ctx context.Context, args json.RawMessage) (*types.ToolResult, error) {
	var input MetricQueryInput
	if err := json.Unmarshal(args, &input); err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	metric, err := t.metrics.Get(ctx, t.tenantID, input.Code)
	if err != nil {
		return &types.ToolResult{Success: false, Error: fmt.Sprintf("指标 %s 未定义: %v", input.Code, err)}, nil
	}
	query, err := analytics.MetricQuery(metric, input.Dims, input.TimeRange)
	if err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	result, err := t.executor.Query(ctx, query, 1000)
	if err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	out, _ := json.Marshal(result)
	return &types.ToolResult{
		Success: true,
		Output:  string(out),
		Data: map[string]interface{}{
			"sql": query, "columns": result.Columns, "rows": result.Rows,
			"caliber": metric.Description,
		},
	}, nil
}

func mustSchema(raw string) json.RawMessage { return json.RawMessage(raw) }
