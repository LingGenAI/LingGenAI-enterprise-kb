package erpdb

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

// Connector 通过 openDB 延迟建立只读连接（测试可注入 sqlmock）。
type Connector struct {
	openDB func(cfg config) (*sql.DB, error)
}

var _ datasource.Connector = (*Connector)(nil)

// NewConnector 创建只读库连接器；opener 为 nil 时使用生产驱动（drivers.go）。
func NewConnector(opener func(cfg config) (*sql.DB, error)) *Connector {
	if opener == nil {
		opener = openReadOnlyDB
	}
	return &Connector{openDB: opener}
}

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "erp-db" }

// Validate 校验只读查询模板与数据库连通性（不执行业务查询）。
func (c *Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	db, err := c.openDB(cfg)
	if err != nil {
		return fmt.Errorf("%w: %v", datasource.ErrInvalidCredentials, err)
	}
	defer db.Close()
	return db.PingContext(ctx)
}

// ListResources 生产系统按预置查询接入，无资源树。
func (*Connector) ListResources(
	_ context.Context, _ *types.DataSourceConfig, _ string,
) ([]types.Resource, error) {
	return nil, nil
}

// ResolveResourceAncestors 平铺，无祖先。
func (*Connector) ResolveResourceAncestors(
	_ context.Context, _ *types.DataSourceConfig, _ []string,
) ([]string, error) {
	return nil, nil
}

type collector struct{ items []types.FetchedItem }

func (h *collector) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (*collector) Checkpoint(context.Context, *types.SyncCursor) error { return nil }

// FetchAll 全量同步（含物理删除 reconcile）。
func (c *Connector) FetchAll(
	ctx context.Context, ds *types.DataSourceConfig, _ []string,
) ([]types.FetchedItem, error) {
	items, _, err := c.FetchIncremental(ctx, ds, nil)
	return items, err
}

// FetchIncremental 基于 increment_field 的增量同步；软删除字段命中即 IsDeleted。
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, nil, err
	}
	cur, err := prepareCursor(old, cfg.scope())
	if err != nil {
		return nil, nil, err
	}
	db, err := c.openDB(cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", datasource.ErrInvalidCredentials, err)
	}
	defer db.Close()

	query := cfg.queryWithIncrement(cur.LastIncrement)
	if err := validateSelectQuery(query); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
	}
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", datasource.ErrFetchFailed, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, nil, err
	}

	h := &collector{}
	seen := map[string]bool{}
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		row := map[string]string{}
		for i, col := range cols {
			row[col] = dbValueString(values[i])
		}
		id := row[cfg.idField]
		if id == "" {
			continue
		}
		seen[id] = true
		item := rowToItem(cfg, cur.Scope, id, row)
		if err := h.Emit(ctx, item); err != nil {
			return nil, nil, err
		}
		if cfg.incrementField != "" {
			if v := row[cfg.incrementField]; v > cur.LastIncrement {
				cur.LastIncrement = v
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	// 物理删除 reconcile：仅无增量过滤的完整遍历可判定缺失。
	if cur.LastIncrement == "" || cfg.incrementField == "" {
		for _, id := range cur.KnownIDs {
			if !seen[id] {
				item := types.FetchedItem{
					ExternalID: externalID(cur.Scope, id), IsDeleted: true,
					Metadata: map[string]string{"channel": "erp_db", "source_type": "erp-db"},
				}
				if err := h.Emit(ctx, item); err != nil {
					return nil, nil, err
				}
			}
		}
	}
	cur.KnownIDs = cur.KnownIDs[:0]
	for id := range seen {
		cur.KnownIDs = append(cur.KnownIDs, id)
	}
	sort.Strings(cur.KnownIDs)
	return h.items, cur.toSyncCursor(), nil
}

func rowToItem(cfg config, scope, id string, row map[string]string) types.FetchedItem {
	var b strings.Builder
	for _, f := range cfg.contentFields {
		v := row[f]
		if v == "" {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", f, v)
	}
	item := types.FetchedItem{
		ExternalID: externalID(scope, id),
		Title:      row[cfg.titleField], FileName: row[cfg.titleField] + ".md",
		Content:    []byte(b.String()), ContentType: "text/markdown",
		SourceResourceID: cfg.driver,
		Metadata: map[string]string{
			"channel": "erp_db", "source_type": "erp-db", "driver": cfg.driver, "row_id": id,
		},
	}
	if cfg.deleteField != "" && isTruthy(row[cfg.deleteField]) {
		item.IsDeleted = true
	}
	return item
}

func dbValueString(v any) string {
	switch vv := v.(type) {
	case nil:
		return ""
	case []byte:
		return string(vv)
	case time.Time:
		return vv.UTC().Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprintf("%v", vv)
	}
}

func isTruthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "t", "yes", "y":
		return true
	}
	return false
}
