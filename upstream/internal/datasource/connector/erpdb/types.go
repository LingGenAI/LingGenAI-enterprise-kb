// Package erpdb 实现 ERP/MES/CRM 只读库连接器（T-CON-07，REQ-05）。
// 只读强制三层：① SQL 静态校验（P-10，仅单条 SELECT）② 驱动级只读会话
// （PG default_transaction_read_only、SQLServer ApplicationIntent=ReadOnly、
// MySQL SESSION TRANSACTION READ ONLY）③ 配置强制要求只读账号。
// 行→文档：id_field 为 sourceId，title_field 为标题，content_fields 拼接为 Markdown。
// 增量：increment_field > 上次值（时间戳或自增 ID）；软删除字段命中即 IsDeleted。
package erpdb

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

const cursorSchemaVersion = 1

type config struct {
	driver string // mysql | postgres | sqlserver
	dsn    string
	query  string
	// 字段映射
	idField      string
	titleField   string
	contentFields []string
	incrementField string
	deleteField  string // 软删除标记字段（真值即删除）
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: erp-db configuration is required", datasource.ErrInvalidConfig)
	}
	c := config{}
	c.driver, _ = ds.Credentials["driver"].(string)
	c.driver = strings.ToLower(strings.TrimSpace(c.driver))
	switch c.driver {
	case "mysql", "postgres", "sqlserver":
	default:
		return config{}, fmt.Errorf("%w: driver must be mysql|postgres|sqlserver", datasource.ErrInvalidConfig)
	}
	c.dsn, _ = ds.Credentials["dsn"].(string)
	if strings.TrimSpace(c.dsn) == "" || strings.ContainsFunc(c.dsn, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: dsn is required（必须使用只读账号）", datasource.ErrInvalidCredentials)
	}
	c.query, _ = ds.Settings["query"].(string)
	if err := validateSelectQuery(c.query); err != nil {
		return config{}, fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
	}
	get := func(key string) string {
		v, _ := ds.Settings[key].(string)
		return strings.TrimSpace(v)
	}
	c.idField, c.titleField = get("id_field"), get("title_field")
	c.incrementField, c.deleteField = get("increment_field"), get("delete_field")
	if c.idField == "" || c.titleField == "" {
		return config{}, fmt.Errorf("%w: id_field and title_field are required", datasource.ErrInvalidConfig)
	}
	if raw, ok := ds.Settings["content_fields"].([]any); ok {
		for _, f := range raw {
			if s, ok := f.(string); ok && strings.TrimSpace(s) != "" {
				c.contentFields = append(c.contentFields, strings.TrimSpace(s))
			}
		}
	}
	if len(c.contentFields) == 0 {
		if s := get("content_fields"); s != "" {
			for _, f := range strings.Split(s, ",") {
				if f = strings.TrimSpace(f); f != "" {
					c.contentFields = append(c.contentFields, f)
				}
			}
		}
	}
	if len(c.contentFields) == 0 {
		return config{}, fmt.Errorf("%w: content_fields is required", datasource.ErrInvalidConfig)
	}
	for _, f := range append([]string{c.idField, c.titleField, c.incrementField, c.deleteField}, c.contentFields...) {
		if f != "" && !validIdent(f) {
			return config{}, fmt.Errorf("%w: invalid field name %q", datasource.ErrInvalidConfig, f)
		}
	}
	return c, nil
}

func validIdent(s string) bool {
	for _, r := range s {
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' {
			return false
		}
	}
	return s != ""
}

func (c config) scope() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("erpdb\x00"+c.driver+"\x00"+c.dsn+"\x00"+c.query)))
}

// queryWithIncrement 在只读模板外追加增量过滤（不允许改写模板本体）。
func (c config) queryWithIncrement(last string) string {
	if c.incrementField == "" || last == "" {
		return c.query
	}
	trimmed := strings.TrimSuffix(strings.TrimSpace(c.query), ";")
	return fmt.Sprintf("SELECT * FROM (%s) AS lgk_src WHERE %s > '%s'", trimmed, c.incrementField, escapeLiteral(last))
}

func escapeLiteral(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

type cursor struct {
	SchemaVersion int      `json:"schema_version"`
	Scope         string   `json:"scope"`
	LastIncrement string   `json:"last_increment,omitempty"`
	KnownIDs      []string `json:"known_ids,omitempty"`
}

func decodeCursor(old *types.SyncCursor) (cursor, error) {
	c := cursor{SchemaVersion: cursorSchemaVersion}
	if old != nil && len(old.ConnectorCursor) > 0 {
		c.SchemaVersion = 0
		raw, err := json.Marshal(old.ConnectorCursor)
		if err == nil {
			err = json.Unmarshal(raw, &c)
		}
		if err != nil || c.SchemaVersion != cursorSchemaVersion {
			return cursor{}, fmt.Errorf("%w: invalid or unsupported erp-db cursor", datasource.ErrInvalidConfig)
		}
	}
	return c, nil
}

func prepareCursor(old *types.SyncCursor, scope string) (cursor, error) {
	c, err := decodeCursor(old)
	if err != nil {
		return cursor{}, err
	}
	if c.Scope != "" && c.Scope != scope {
		return cursor{}, fmt.Errorf("%w: erp-db connection changed; create a new data source", datasource.ErrInvalidConfig)
	}
	c.Scope = scope
	return c, nil
}

func (c cursor) toSyncCursor() *types.SyncCursor {
	raw, _ := json.Marshal(c)
	fields := map[string]any{}
	_ = json.Unmarshal(raw, &fields)
	return &types.SyncCursor{LastSyncTime: time.Now().UTC(), ConnectorCursor: fields}
}

func externalID(scope, id string) string { return "erpdb:" + scope + ":" + id }
