// sql_query.go — 只读 SQL 查询工具（T-BI-03/05，REQ-18.3）。
// P-15：任意自然语言输入生成的 SQL 必为单条 SELECT，执行带行数/超时上限。
package tools

import (
	"context"
	"encoding/json"

	"github.com/Tencent/WeKnora/internal/analytics"
	"github.com/Tencent/WeKnora/internal/types"
)

// SQLQueryInput SQL 查询输入。
type SQLQueryInput struct {
	Query string `json:"query" jsonschema:"Read-only SELECT query on materialized datasets (DuckDB). Do not write DML/DDL."`
}

// SQLQueryTool 只读 SQL 执行工具。
type SQLQueryTool struct {
	BaseTool
	executor *analytics.Executor
}

// NewSQLQueryTool 创建只读 SQL 工具。
func NewSQLQueryTool(executor *analytics.Executor) *SQLQueryTool {
	return &SQLQueryTool{
		BaseTool: NewBaseTool("sql_query",
			"Execute a read-only SELECT query on materialized analytics datasets (DuckDB). "+
				"Use for ad-hoc statistics not covered by metric_query. Returns rows and the executed SQL. "+
				"Only single SELECT statements are allowed; row count and timeout are bounded.",
			mustSchema(`{"type":"object","properties":{"query":{"type":"string","description":"read-only SELECT query"}},"required":["query"]}`)),
		executor: executor,
	}
}

// Execute 执行只读查询。
func (t *SQLQueryTool) Execute(ctx context.Context, args json.RawMessage) (*types.ToolResult, error) {
	var input SQLQueryInput
	if err := json.Unmarshal(args, &input); err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	result, err := t.executor.Query(ctx, input.Query, 1000)
	if err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	out, _ := json.Marshal(result)
	return &types.ToolResult{
		Success: true,
		Output:  string(out),
		Data:    map[string]interface{}{"sql": input.Query, "columns": result.Columns, "rows": result.Rows},
	}, nil
}
