// Package restapi 实现通用 REST API 连接器（T-CON-08，REQ-05.4）。
// 声明式接入：base_url+path、鉴权 headers、分页（none/page/cursor）、
// items_path 与字段映射（id/title/content/updated_at/url）。
// 通用 REST 无统一增量语义：每次按分页拉取并以指纹（id+内容哈希）跳过未变更，
// 完整遍历后做删除 reconcile。鉴权头仅同源转发（SameOriginRedirectsOnly）。
package restapi

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const cursorSchemaVersion = 1

type pagination struct {
	mode        string // none | page | cursor
	pageParam   string // page 模式：页码参数名（默认 page）
	sizeParam   string // 每页大小参数名（默认 page_size）
	size        int    // 每页大小（默认 100）
	cursorParam string // cursor 模式：游标参数名（默认 cursor）
	// cursorPath 从响应中提取下一游标（如 "data.next_cursor"），空表示响应无游标即结束
	cursorPath string
}

type config struct {
	baseURL  string
	path     string
	headers  map[string]string
	method   string // GET（默认）| POST
	page     pagination
	itemsPath string
	// 字段映射：JSON 键路径（简单 "a.b"）
	idField      string
	titleField   string
	contentFields []string
	updatedField string
	urlField     string
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: rest-api configuration is required", datasource.ErrInvalidConfig)
	}
	c := config{method: "GET", headers: map[string]string{}}
	base, _ := ds.Credentials["base_url"].(string)
	base = strings.TrimSpace(base)
	if base == "" || strings.ContainsFunc(base, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: base_url is required", datasource.ErrInvalidConfig)
	}
	if err := utils.ValidateURLForSSRF(base); err != nil {
		return config{}, fmt.Errorf("%w: %v", datasource.ErrInvalidConfig, err)
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return config{}, fmt.Errorf("%w: base_url must be HTTP(S)", datasource.ErrInvalidConfig)
	}
	c.baseURL = strings.TrimRight(base, "/")
	c.path, _ = ds.Settings["path"].(string)
	if c.path == "" || !strings.HasPrefix(c.path, "/") || strings.Contains(c.path, "..") {
		return config{}, fmt.Errorf("%w: path must start with / and contain no dot segments", datasource.ErrInvalidConfig)
	}
	if raw, ok := ds.Credentials["headers"].(map[string]any); ok {
		for k, v := range raw {
			s, _ := v.(string)
			if strings.TrimSpace(k) == "" || strings.ContainsFunc(k, unicode.IsControl) {
				return config{}, fmt.Errorf("%w: invalid header name", datasource.ErrInvalidConfig)
			}
			c.headers[k] = s
		}
	}
	if m, ok := ds.Settings["method"].(string); ok && strings.ToUpper(strings.TrimSpace(m)) == "POST" {
		c.method = "POST"
	}
	// 分页配置
	pg, _ := ds.Settings["pagination"].(map[string]any)
	c.page = pagination{mode: "none", pageParam: "page", sizeParam: "page_size", size: 100, cursorParam: "cursor"}
	if pg != nil {
		if m, ok := pg["mode"].(string); ok {
			c.page.mode = m
		}
		getStr := func(key string, def string) string {
			if v, ok := pg[key].(string); ok && v != "" {
				return v
			}
			return def
		}
		c.page.pageParam = getStr("page_param", c.page.pageParam)
		c.page.sizeParam = getStr("size_param", c.page.sizeParam)
		c.page.cursorParam = getStr("cursor_param", c.page.cursorParam)
		c.page.cursorPath = getStr("cursor_path", "")
		switch size := pg["size"].(type) {
		case float64:
			if size > 0 && size <= 1000 {
				c.page.size = int(size)
			}
		case int:
			if size > 0 && size <= 1000 {
				c.page.size = size
			}
		}
	}
	switch c.page.mode {
	case "none", "page", "cursor":
	default:
		return config{}, fmt.Errorf("%w: pagination.mode must be none|page|cursor", datasource.ErrInvalidConfig)
	}
	get := func(key string) string {
		v, _ := ds.Settings[key].(string)
		return strings.TrimSpace(v)
	}
	c.itemsPath = get("items_path")
	if c.itemsPath == "" {
		return config{}, fmt.Errorf("%w: items_path is required（如 data.items）", datasource.ErrInvalidConfig)
	}
	c.idField, c.titleField = get("id_field"), get("title_field")
	c.updatedField, c.urlField = get("updated_field"), get("url_field")
	if c.idField == "" || c.titleField == "" {
		return config{}, fmt.Errorf("%w: id_field and title_field are required", datasource.ErrInvalidConfig)
	}
	if s := get("content_fields"); s != "" {
		for _, f := range strings.Split(s, ",") {
			if f = strings.TrimSpace(f); f != "" {
				c.contentFields = append(c.contentFields, f)
			}
		}
	}
	if len(c.contentFields) == 0 {
		return config{}, fmt.Errorf("%w: content_fields is required", datasource.ErrInvalidConfig)
	}
	return c, nil
}

func (c config) scope() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("restapi\x00"+c.baseURL+"\x00"+c.path+"\x00"+c.itemsPath)))
}

// jsonPath 按 "a.b.c" 路径取值。
func jsonPath(v any, path string) any {
	if path == "" {
		return v
	}
	cur := v
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur, ok = m[seg]
		if !ok {
			return nil
		}
	}
	return cur
}

func jsonString(v any) string {
	switch vv := v.(type) {
	case nil:
		return ""
	case string:
		return vv
	case float64:
		if vv == float64(int64(vv)) {
			return fmt.Sprintf("%d", int64(vv))
		}
		return fmt.Sprintf("%v", vv)
	default:
		raw, _ := json.Marshal(vv)
		return string(raw)
	}
}

func fingerprint(id string, content string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(id+"\x00"+content)))
}

type cursor struct {
	SchemaVersion int               `json:"schema_version"`
	Scope         string            `json:"scope"`
	Files         map[string]string `json:"files"` // id -> fingerprint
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
			return cursor{}, fmt.Errorf("%w: invalid or unsupported rest-api cursor", datasource.ErrInvalidConfig)
		}
	}
	if c.Files == nil {
		c.Files = make(map[string]string)
	}
	return c, nil
}

func prepareCursor(old *types.SyncCursor, scope string) (cursor, error) {
	c, err := decodeCursor(old)
	if err != nil {
		return cursor{}, err
	}
	if c.Scope != "" && c.Scope != scope {
		return cursor{}, fmt.Errorf("%w: rest-api endpoint changed; create a new data source", datasource.ErrInvalidConfig)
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

func externalID(scope, id string) string { return "restapi:" + scope + ":" + id }
