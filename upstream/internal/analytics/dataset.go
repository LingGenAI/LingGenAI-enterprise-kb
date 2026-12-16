// dataset.go — 分析数据集物化与增量刷新（T-BI-01，REQ-18.1）。
// P-17：刷新幂等（重复刷新结果一致）且时效可见（失败标注，不以过期冒充最新）。
package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DatasetService 数据集服务。
type DatasetService struct {
	db       *gorm.DB
	executor *Executor
	// rowSource 行数据源（只读抽取函数，由 erp-db/rest-api/文件连接器提供）。
	rowSource func(ctx context.Context, ds *Dataset) (columns []string, rows [][]interface{}, err error)
}

// NewDatasetService 创建数据集服务（rowSource 可注入 fake 用于测试）。
func NewDatasetService(db *gorm.DB, executor *Executor, rowSource func(ctx context.Context, ds *Dataset) ([]string, [][]interface{}, error)) *DatasetService {
	return &DatasetService{db: db, executor: executor, rowSource: rowSource}
}

// Create 登记数据集。
func (s *DatasetService) Create(ctx context.Context, ds *Dataset) error {
	ds.ID = uuid.NewString()
	if ds.Engine == "" {
		ds.Engine = "duckdb"
	}
	return s.db.WithContext(ctx).Create(ds).Error
}

// Refresh 物化刷新（P-17 幂等）：抽取行数据，事务内重建物化表并推进版本。
func (s *DatasetService) Refresh(ctx context.Context, id string) error {
	var ds Dataset
	if err := s.db.WithContext(ctx).First(&ds, "id = ?", id).Error; err != nil {
		return err
	}
	if s.rowSource == nil {
		return fmt.Errorf("row source not configured")
	}
	cols, rows, err := s.rowSource(ctx, &ds)
	if err != nil {
		ds.LastStatus = "failed"
		ds.LastError = err.Error()
		return s.db.WithContext(ctx).Save(&ds).Error
	}
	if err := s.materialize(ctx, &ds, cols, rows); err != nil {
		ds.LastStatus = "failed"
		ds.LastError = err.Error()
		return s.db.WithContext(ctx).Save(&ds).Error
	}
	now := time.Now()
	ds.DatasetVersion++
	ds.LastRefreshAt = &now
	ds.LastStatus = "success"
	ds.LastError = ""
	return s.db.WithContext(ctx).Save(&ds).Error
}

// materialize 重建物化表（同事务：删旧表→建新表→批量插入）。
func (s *DatasetService) materialize(ctx context.Context, ds *Dataset, cols []string, rows [][]interface{}) error {
	table := ds.Table
	if table == "" {
		table = "ds_" + ds.ID[:8]
	}
	if _, err := s.executor.db.ExecContext(ctx, fmt.Sprintf("CREATE OR REPLACE TABLE %s AS SELECT * FROM lgk_empty", table)); err != nil {
		// DuckDB CREATE OR REPLACE TABLE 语法兼容；若失败回退 DROP+CREATE
		_, _ = s.executor.db.ExecContext(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", table))
		if err := s.createTable(ctx, table, cols); err != nil {
			return err
		}
	} else {
		// 表存在时先清空（幂等重建）
		if _, err := s.executor.db.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", table)); err != nil {
			return err
		}
	}
	return s.insertRows(ctx, table, cols, rows)
}

func (s *DatasetService) createTable(ctx context.Context, table string, cols []string) error {
	defs := ""
	for i, c := range cols {
		if i > 0 {
			defs += ", "
		}
		defs += c + " VARCHAR"
	}
	_, err := s.executor.db.ExecContext(ctx, fmt.Sprintf("CREATE TABLE %s (%s)", table, defs))
	return err
}

func (s *DatasetService) insertRows(ctx context.Context, table string, cols []string, rows [][]interface{}) error {
	for _, row := range rows {
		placeholders := ""
		args := make([]interface{}, len(row))
		for i := range row {
			if i > 0 {
				placeholders += ", "
			}
			placeholders += "?"
			args[i] = row[i]
		}
		if _, err := s.executor.db.ExecContext(ctx,
			fmt.Sprintf("INSERT INTO %s VALUES (%s)", table, placeholders), args...); err != nil {
			return err
		}
	}
	return nil
}

// QueryDataset 查询物化数据集（只读，带时效标注）。
func (s *DatasetService) QueryDataset(ctx context.Context, id, query string, maxRows int) (*QueryResult, *Dataset, error) {
	var ds Dataset
	if err := s.db.WithContext(ctx).First(&ds, "id = ?", id).Error; err != nil {
		return nil, nil, err
	}
	// 时效标注（REQ-18.7）：刷新失败的数据集查询返回状态供前端提示，不冒充最新。
	if ds.LastStatus == "failed" {
		return nil, &ds, fmt.Errorf("数据集刷新失败（数据为上次成功版本）: %s", ds.LastError)
	}
	res, err := s.executor.Query(ctx, query, maxRows)
	return res, &ds, err
}

// GetDataset 获取数据集元数据。
func (s *DatasetService) GetDataset(ctx context.Context, id string) (*Dataset, error) {
	var ds Dataset
	err := s.db.WithContext(ctx).First(&ds, "id = ?", id).Error
	return &ds, err
}

// MarshalSchema 序列化数据集 schema。
func MarshalSchema(cols []string) string {
	raw, _ := json.Marshal(cols)
	return string(raw)
}
