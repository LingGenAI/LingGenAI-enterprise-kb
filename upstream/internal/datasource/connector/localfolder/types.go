// Package localfolder 同步个人电脑受管文件夹（T-CON-02，REQ-01）。
// 设计：root_dir 为受管根目录，resourceIDs 为其下相对路径（"/" 分隔，"/" 表示根）。
// 游标记录 相对路径→fingerprint(mtime,size)，仅完整遍历后做删除 reconcile；
// 移动 = 新增 + 删除；fingerprint 为空的条目会在下一轮重试。
package localfolder

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/utils"
)

const cursorSchemaVersion = 1

type config struct {
	rootDir         string
	include, exclude map[string]bool
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: local-folder configuration is required", datasource.ErrInvalidConfig)
	}
	root, _ := ds.Settings["root_dir"].(string)
	root = strings.TrimSpace(root)
	if root == "" || strings.ContainsFunc(root, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: root_dir is required", datasource.ErrInvalidConfig)
	}
	root = path.Clean("/" + strings.ReplaceAll(root, "\\", "/"))
	if strings.Contains(root, "/../") || strings.HasSuffix(root, "/..") {
		return config{}, fmt.Errorf("%w: root_dir must not contain dot segments", datasource.ErrInvalidConfig)
	}
	include, err := extensions(ds.Settings["include_extensions"])
	if err != nil {
		return config{}, err
	}
	exclude, err := extensions(ds.Settings["exclude_extensions"])
	if err != nil {
		return config{}, err
	}
	return config{rootDir: root, include: include, exclude: exclude}, nil
}

// 与上游 nextcloud 连接器保持一致的扩展过滤器解析。
func extensions(value any) (map[string]bool, error) {
	var values []string
	switch v := value.(type) {
	case nil:
	case string:
		values = strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	case []string:
		values = v
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%w: extension filters must contain strings", datasource.ErrInvalidConfig)
			}
			values = append(values, s)
		}
	default:
		return nil, fmt.Errorf("%w: extension filters must be strings or arrays", datasource.ErrInvalidConfig)
	}
	out := make(map[string]bool, len(values))
	for _, v := range values {
		ext := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(v), "."))
		if ext == "" || strings.ContainsAny(ext, "/\\.*?,") || strings.ContainsFunc(ext, func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}) {
			return nil, fmt.Errorf("%w: invalid extension filter", datasource.ErrInvalidConfig)
		}
		out["."+ext] = true
	}
	return out, nil
}

func (c config) includes(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return utils.IsSupportedImportExtension(ext) && !c.exclude[ext] && (len(c.include) == 0 || c.include[ext])
}

// scope 将游标与 externalID 绑定到受管根目录，root_dir 变更必须新建数据源。
func (c config) scope() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("local-folder\x00"+c.rootDir)))
}

// normalizeRel 校验并规范化资源相对路径（"/" 为根，禁止 dot 段与反斜杠）。
func normalizeRel(p string) (string, error) {
	if !strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsFunc(p, unicode.IsControl) {
		return "", fmt.Errorf("%w: resource paths must be absolute slash paths", datasource.ErrInvalidConfig)
	}
	var segments []string
	for _, segment := range strings.Split(p, "/") {
		if segment == "." || segment == ".." {
			return "", fmt.Errorf("%w: resource paths must not contain dot segments", datasource.ErrInvalidConfig)
		}
		if segment != "" {
			segments = append(segments, segment)
		}
	}
	return "/" + strings.Join(segments, "/"), nil
}

// collapseRoots 去重并剔除被祖先覆盖的选中项；空选择默认整根目录。
func collapseRoots(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return []string{"/"}, nil
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		p, err := normalizeRel(id)
		if err != nil {
			return nil, err
		}
		selected[p] = true
	}
	var roots []string
	for p := range selected {
		covered := false
		for parent := p; parent != "/"; {
			parent = path.Dir(parent)
			if selected[parent] {
				covered = true
				break
			}
		}
		if !covered {
			roots = append(roots, p)
		}
	}
	sort.Strings(roots)
	return roots, nil
}

type cursor struct {
	SchemaVersion    int               `json:"schema_version"`
	Scope            string            `json:"scope"`
	Files            map[string]string `json:"files"`
	FullSync         bool              `json:"full_sync,omitempty"`
	FullSyncBaseline map[string]string `json:"full_sync_baseline,omitempty"`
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
			return cursor{}, fmt.Errorf("%w: invalid or unsupported local-folder cursor", datasource.ErrInvalidConfig)
		}
	}
	for _, files := range []map[string]string{c.Files, c.FullSyncBaseline} {
		for p := range files {
			if normalized, err := normalizeRel(p); err != nil || normalized != p {
				return cursor{}, fmt.Errorf("%w: invalid local-folder cursor path", datasource.ErrInvalidConfig)
			}
		}
	}
	if c.Files == nil {
		c.Files = make(map[string]string)
	}
	return c, nil
}

func prepareCursor(old *types.SyncCursor, scope string, full bool) (cursor, error) {
	c, err := decodeCursor(old)
	if err != nil {
		return cursor{}, err
	}
	if c.Scope != "" && c.Scope != scope {
		return cursor{}, fmt.Errorf("%w: root_dir changed; create a new data source", datasource.ErrInvalidConfig)
	}
	c.Scope = scope
	if full && !c.FullSync {
		c.FullSyncBaseline = make(map[string]string, len(c.Files))
		for k, v := range c.Files {
			c.FullSyncBaseline[k] = v
		}
		c.Files = make(map[string]string)
		c.FullSync = true
	}
	return c, nil
}

func (c cursor) toSyncCursor() *types.SyncCursor {
	raw, _ := json.Marshal(c)
	fields := map[string]any{}
	_ = json.Unmarshal(raw, &fields)
	return &types.SyncCursor{LastSyncTime: time.Now().UTC(), ConnectorCursor: fields}
}

type fileEntry struct {
	Rel       string // 相对 root_dir 的 "/" 路径
	Abs       string
	ModTime   time.Time
	Size      int64
}

func fingerprint(e fileEntry) string {
	raw, _ := json.Marshal([]any{e.ModTime.UnixNano(), e.Size})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

func externalID(scope, rel string) string { return "local-folder:" + scope + ":" + rel }
