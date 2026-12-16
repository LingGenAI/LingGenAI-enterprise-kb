// Package wecom 实现企业微信连接器（T-CON-05，REQ-03）：微盘空间文件同步。
// API 依据（2026-12 官方文档核实）：
//   gettoken       GET  /cgi-bin/gettoken?corpid=&corpsecret=       （7200s，需缓存与失效重取）
//   file_list      POST /cgi-bin/wedrive/file_list                  （spaceid/fatherid/start/limit 分页）
//   file_download  POST /cgi-bin/wedrive/file_download              （普通文件，临时 download_url + cookie）
// 微文档（file_type 3/4/5）不支持 file_download，需企业微信文档 API（后续子任务）；
// 会话内容存档为独立子模块，默认禁用（REQ-03.3 合规证明门控）。
package wecom

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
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
	corpid, secret, spaceid string
	apiBase                 string // 默认 https://qyapi.weixin.qq.com，测试可覆盖
	include, exclude        map[string]bool
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: wecom configuration is required", datasource.ErrInvalidConfig)
	}
	c := config{}
	c.corpid, _ = ds.Credentials["corpid"].(string)
	c.secret, _ = ds.Credentials["secret"].(string)
	c.spaceid, _ = ds.Settings["spaceid"].(string)
	c.corpid = strings.TrimSpace(c.corpid)
	c.spaceid = strings.TrimSpace(c.spaceid)
	if c.corpid == "" || c.secret == "" || strings.ContainsFunc(c.corpid, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: corpid and secret are required", datasource.ErrInvalidCredentials)
	}
	if c.spaceid == "" {
		return config{}, fmt.Errorf("%w: spaceid is required（微盘空间 ID）", datasource.ErrInvalidConfig)
	}
	c.apiBase = "https://qyapi.weixin.qq.com"
	if raw, ok := ds.Settings["api_base"].(string); ok && strings.TrimSpace(raw) != "" {
		c.apiBase = strings.TrimRight(strings.TrimSpace(raw), "/")
	}
	include, err := extensions(ds.Settings["include_extensions"])
	if err != nil {
		return config{}, err
	}
	exclude, err := extensions(ds.Settings["exclude_extensions"])
	if err != nil {
		return config{}, err
	}
	c.include, c.exclude = include, exclude
	return c, nil
}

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

func (c config) includes(name string) bool {
	ext := strings.ToLower(pathExt(name))
	return utils.IsSupportedImportExtension(ext) && !c.exclude[ext] && (len(c.include) == 0 || c.include[ext])
}

func pathExt(name string) string {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return ""
	}
	return name[i:]
}

func (c config) scope() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("wecom\x00"+c.corpid+"\x00"+c.spaceid)))
}

// fileEntry 微盘文件/目录条目（对应 file_list.item 字段）。
type fileEntry struct {
	FileID   string `json:"fileid"`
	FileName string `json:"file_name"`
	SpaceID  string `json:"spaceid"`
	FatherID string `json:"fatherid"`
	FileSize uint64 `json:"file_size"`
	Ctime    int64  `json:"ctime"`
	Mtime    int64  `json:"mtime"`
	FileType uint32 `json:"file_type"`
	FileStatus uint32 `json:"file_status"`
	Sha      string `json:"sha"`
	Md5      string `json:"md5"`
	URL      string `json:"url"`
}

func (e fileEntry) isDir() bool { return e.FileType == 1 }

// 微文档（文档 3/表格 4/收集表 5）不支持 file_download。
func (e fileEntry) isMicroDoc() bool { return e.FileType >= 3 && e.FileType <= 5 }

func fingerprint(e fileEntry) string {
	raw, _ := json.Marshal([]any{e.Sha, e.Md5, e.Mtime, e.FileSize})
	return fmt.Sprintf("%x", sha256.Sum256(raw))
}

type cursor struct {
	SchemaVersion int               `json:"schema_version"`
	Scope         string            `json:"scope"`
	Files         map[string]string `json:"files"`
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
			return cursor{}, fmt.Errorf("%w: invalid or unsupported wecom cursor", datasource.ErrInvalidConfig)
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
		return cursor{}, fmt.Errorf("%w: wecom space changed; create a new data source", datasource.ErrInvalidConfig)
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

func externalID(scope, fileID string) string { return "wecom:" + scope + ":" + fileID }

func sortEntries(entries []fileEntry) {
	sort.Slice(entries, func(i, j int) bool { return entries[i].FileID < entries[j].FileID })
}
