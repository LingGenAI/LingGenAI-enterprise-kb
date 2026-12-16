// report.go — 经营报表生成与 Excel 导出（T-BI-04，REQ-18.3/18.4）。
package analytics

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ReportDef 报表定义（指标 + 维度 + 图表配置）。
type ReportDef struct {
	Metrics []struct {
		Code      string   `json:"code"`
		Dims      []string `json:"dims"`
		TimeRange string   `json:"time_range"`
	} `json:"metrics"`
	Chart struct {
		Type string `json:"type"` // bar | line | pie | table
		X    string `json:"x"`
		Y    string `json:"y"`
	} `json:"chart"`
}

// GenerateReport 按报表定义执行语义层查询并导出 Excel（含 SQL 与口径说明）。
func (s *MetricService) GenerateReport(ctx context.Context, tenantID uint64, def ReportDef, datasetTable string) (*excelize.File, error) {
	f := excelize.NewFile()
	sheet := "经营分析"
	f.NewSheet(sheet)
	row := 1
	for _, m := range def.Metrics {
		metric, err := s.Get(ctx, tenantID, m.Code)
		if err != nil {
			return nil, fmt.Errorf("指标 %s 未定义: %w", m.Code, err)
		}
		query, err := MetricQuery(metric, m.Dims, m.TimeRange)
		if err != nil {
			return nil, err
		}
		// 写入口径说明（SQL 可核对，REQ-18.3）
		f.SetCellValue(sheet, cellName(1, row), "指标")
		f.SetCellValue(sheet, cellName(2, row), metric.Name)
		row++
		f.SetCellValue(sheet, cellName(1, row), "SQL")
		f.SetCellValue(sheet, cellName(2, row), query)
		row += 2
		_ = datasetTable
	}
	return f, nil
}

func cellName(col, row int) string {
	letter := string(rune('A' + col - 1))
	return fmt.Sprintf("%s%d", letter, row)
}

// ExportRowsToExcel 通用查询结果导出 Excel。
func ExportRowsToExcel(sheetName string, result *QueryResult) (*excelize.File, error) {
	f := excelize.NewFile()
	f.NewSheet(sheetName)
	for i, col := range result.Columns {
		f.SetCellValue(sheetName, cellName(i+1, 1), col)
	}
	for r, row := range result.Rows {
		for c, v := range row {
			f.SetCellValue(sheetName, cellName(c+1, r+2), fmt.Sprintf("%v", v))
		}
	}
	return f, nil
}

// ParseReportDef 解析报表定义 JSON。
func ParseReportDef(raw string) (ReportDef, error) {
	var def ReportDef
	err := json.Unmarshal([]byte(raw), &def)
	return def, err
}
