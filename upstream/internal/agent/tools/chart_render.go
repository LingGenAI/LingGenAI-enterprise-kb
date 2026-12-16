// chart_render.go — ECharts 图表配置生成（T-BI-04/05，REQ-18.3）。
package tools

import (
	"context"
	"encoding/json"

	"github.com/Tencent/WeKnora/internal/types"
)

// ChartRenderInput 图表渲染输入。
type ChartRenderInput struct {
	Type    string          `json:"type" jsonschema:"bar | line | pie | table"`
	X       string          `json:"x" jsonschema:"X 轴字段名（维度列）"`
	Y       string          `json:"y" jsonschema:"Y 轴字段名（度量列）"`
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Title   string          `json:"title,omitempty"`
}

// ChartRenderTool 图表配置生成工具（输出 ECharts option JSON）。
type ChartRenderTool struct{ BaseTool }

// NewChartRenderTool 创建图表渲染工具。
func NewChartRenderTool() *ChartRenderTool {
	return &ChartRenderTool{BaseTool: NewBaseTool("chart_render",
		"Render query results as an ECharts option JSON (bar/line/pie/table) for business reports. "+
			"Input x (dimension column) and y (metric column) with rows from metric_query or sql_query.",
		mustSchema(`{"type":"object","properties":{"type":{"type":"string"},"x":{"type":"string"},"y":{"type":"string"},"columns":{"type":"array","items":{"type":"string"}},"rows":{"type":"array","items":{"type":"array"}},"title":{"type":"string"}},"required":["type","x","y","columns","rows"]}`))}
}

// Execute 生成 ECharts option。
func (t *ChartRenderTool) Execute(_ context.Context, args json.RawMessage) (*types.ToolResult, error) {
	var input ChartRenderInput
	if err := json.Unmarshal(args, &input); err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, nil
	}
	option := buildChartOption(input)
	out, _ := json.Marshal(option)
	return &types.ToolResult{Success: true, Output: string(out), Data: option}, nil
}

// buildChartOption 组装 ECharts option（维度→类目轴，度量→数值系列）。
func buildChartOption(in ChartRenderInput) map[string]interface{} {
	xIdx, yIdx := -1, -1
	for i, c := range in.Columns {
		if c == in.X {
			xIdx = i
		}
		if c == in.Y {
			yIdx = i
		}
	}
	var categories, values []interface{}
	for _, row := range in.Rows {
		if xIdx >= 0 && xIdx < len(row) {
			categories = append(categories, row[xIdx])
		}
		if yIdx >= 0 && yIdx < len(row) {
			values = append(values, row[yIdx])
		}
	}
	seriesType := in.Type
	if seriesType == "table" {
		seriesType = "bar"
	}
	return map[string]interface{}{
		"title": map[string]interface{}{"text": in.Title},
		"tooltip": map[string]interface{}{"trigger": "axis"},
		"xAxis":   map[string]interface{}{"type": "category", "data": categories},
		"yAxis":   map[string]interface{}{"type": "value"},
		"series": []map[string]interface{}{{
			"type": seriesType, "name": in.Y, "data": values,
		}},
	}
}
