// Package mail 实现 IMAP 邮件连接器（T-CON-03，REQ-02）。
// 游标：每文件夹 {uid_validity,last_uid} + 已知 UID 集合（全量删除 reconcile 用）。
// UIDVALIDITY 变化按 RFC 3501 必须丢弃本地缓存，触发该文件夹全量重建。
// 邮件正文与附件分离入库：附件 external_id 采用上游 SubtreeChildID 契约（mail:<uid>#file#<name>）。
package mail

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
)

const cursorSchemaVersion = 1

type config struct {
	host     string
	port     int
	tls      bool
	username string
	password string
	// 过滤规则：时间下限、发件人包含、主题关键字（任一命中即保留，均为空则全保留）
	since           time.Time
	includeSenders  []string
	subjectKeywords []string
}

func parseConfig(ds *types.DataSourceConfig) (config, error) {
	if ds == nil {
		return config{}, fmt.Errorf("%w: mail configuration is required", datasource.ErrInvalidConfig)
	}
	c := config{}
	c.host, _ = ds.Credentials["host"].(string)
	c.host = strings.TrimSpace(c.host)
	if c.host == "" || strings.ContainsAny(c.host, "/\\ ") || strings.ContainsFunc(c.host, unicode.IsControl) {
		return config{}, fmt.Errorf("%w: a valid IMAP host is required", datasource.ErrInvalidConfig)
	}
	if port, ok := ds.Credentials["port"].(float64); ok && port > 0 {
		c.port = int(port)
	}
	if c.port == 0 {
		c.port = 993
	}
	if c.port < 1 || c.port > 65535 {
		return config{}, fmt.Errorf("%w: invalid IMAP port", datasource.ErrInvalidConfig)
	}
	if raw, ok := ds.Credentials["tls"].(bool); ok {
		c.tls = raw
	} else {
		c.tls = c.port == 993
	}
	c.username, _ = ds.Credentials["username"].(string)
	c.password, _ = ds.Credentials["password"].(string)
	if strings.TrimSpace(c.username) == "" || c.password == "" {
		return config{}, fmt.Errorf("%w: username and password(app-specific) are required", datasource.ErrInvalidCredentials)
	}
	if v, ok := ds.Settings["since"].(string); ok && v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return config{}, fmt.Errorf("%w: since must be YYYY-MM-DD", datasource.ErrInvalidConfig)
		}
		c.since = t
	}
	c.includeSenders = stringList(ds.Settings["include_senders"])
	c.subjectKeywords = stringList(ds.Settings["subject_keywords"])
	return c, nil
}

func stringList(v any) []string {
	var out []string
	switch vv := v.(type) {
	case string:
		for _, s := range strings.Split(vv, ",") {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, s)
			}
		}
	case []any:
		for _, item := range vv {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
	}
	return out
}

func (c config) scope() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte("mail\x00"+c.host+"\x00"+c.username)))
}

// match 应用过滤规则（时间/发件人/主题）。
func (c config) match(from, subject string, date time.Time) bool {
	if !c.since.IsZero() && date.Before(c.since) {
		return false
	}
	if len(c.includeSenders) > 0 {
		ok := false
		for _, s := range c.includeSenders {
			if strings.Contains(strings.ToLower(from), strings.ToLower(s)) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if len(c.subjectKeywords) > 0 {
		ok := false
		for _, k := range c.subjectKeywords {
			if strings.Contains(strings.ToLower(subject), strings.ToLower(k)) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// folderCursor 记录单文件夹同步位置与已知 UID（全量删除 reconcile 依据）。
type folderCursor struct {
	UIDValidity uint32   `json:"uid_validity"`
	LastUID     uint32   `json:"last_uid"`
	KnownUIDs   []uint32 `json:"known_uids,omitempty"`
}

type cursor struct {
	SchemaVersion int                      `json:"schema_version"`
	Scope         string                   `json:"scope"`
	Folders       map[string]*folderCursor `json:"folders"`
}

func decodeCursor(old *types.SyncCursor) (cursor, error) {
	c := cursor{SchemaVersion: cursorSchemaVersion, Folders: map[string]*folderCursor{}}
	if old != nil && len(old.ConnectorCursor) > 0 {
		c.SchemaVersion = 0
		raw, err := json.Marshal(old.ConnectorCursor)
		if err == nil {
			err = json.Unmarshal(raw, &c)
		}
		if err != nil || c.SchemaVersion != cursorSchemaVersion {
			return cursor{}, fmt.Errorf("%w: invalid or unsupported mail cursor", datasource.ErrInvalidConfig)
		}
	}
	if c.Folders == nil {
		c.Folders = map[string]*folderCursor{}
	}
	return c, nil
}

func prepareCursor(old *types.SyncCursor, scope string) (cursor, error) {
	c, err := decodeCursor(old)
	if err != nil {
		return cursor{}, err
	}
	if c.Scope != "" && c.Scope != scope {
		return cursor{}, fmt.Errorf("%w: mail account changed; create a new data source", datasource.ErrInvalidConfig)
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

func (fc *folderCursor) remember(uid uint32) {
	fc.KnownUIDs = append(fc.KnownUIDs, uid)
	sort.Slice(fc.KnownUIDs, func(i, j int) bool { return fc.KnownUIDs[i] < fc.KnownUIDs[j] })
	if uid > fc.LastUID {
		fc.LastUID = uid
	}
}
