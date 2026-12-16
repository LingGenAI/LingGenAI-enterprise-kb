package wecom

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

// Connector 无跨数据源状态；client 延迟创建便于测试注入；tokenManager 共享以跨同步复用。
type Connector struct {
	newClient func(cfg config) *client
	tm        tokenManager
}

var _ datasource.Connector = (*Connector)(nil)

// NewConnector 创建企业微信连接器；factory 为 nil 时使用生产 HTTP 实现。
func NewConnector(factory func(cfg config) *client) *Connector {
	if factory == nil {
		factory = newClient
	}
	return &Connector{newClient: factory}
}

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "wecom" }

// Validate 校验 CorpID/Secret 可获取 access_token。
func (c *Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	cli := c.newClient(cfg)
	cli.tm = &c.tm
	if _, err := cli.getToken(ctx, false); err != nil {
		return err
	}
	return nil
}

// ListResources 根为微盘空间，懒加载列出目录内容。
func (c *Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	fatherid := cfg.spaceid
	if parentID != "" {
		fatherid = parentID
	}
	cli := c.newClient(cfg)
	cli.tm = &c.tm
	var out []types.Resource
	start := 0
	for {
		items, hasMore, next, err := cli.fileList(ctx, cfg.spaceid, fatherid, start)
		if err != nil {
			return nil, err
		}
		for _, e := range items {
			kind := "file"
			if e.isDir() {
				kind = "directory"
			}
			out = append(out, types.Resource{
				ExternalID: e.FileID, Name: e.FileName, Type: kind,
				ParentID: fatherid, HasChildren: e.isDir(),
				ModifiedAt: time.Unix(e.Mtime, 0),
			})
		}
		if !hasMore {
			break
		}
		start = next
	}
	return out, nil
}

// ResolveResourceAncestors 微盘目录树由 file_list 懒加载，无法本地推导，返回空。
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

// FetchAll 全量同步（含删除 reconcile）。
func (c *Connector) FetchAll(
	ctx context.Context, ds *types.DataSourceConfig, ids []string,
) ([]types.FetchedItem, error) {
	if ds == nil {
		return nil, datasource.ErrInvalidConfig
	}
	configCopy := *ds
	configCopy.ResourceIDs = ids
	items, _, err := c.FetchIncremental(ctx, &configCopy, nil)
	return items, err
}

// FetchIncremental 基于 sha/md5/mtime/size 指纹的增量同步。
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
	cli := c.newClient(cfg)
	cli.tm = &c.tm
	h := &collector{}
	seen := map[string]bool{}
	roots := ds.ResourceIDs
	if len(roots) == 0 {
		roots = []string{cfg.spaceid}
	}
	sort.Strings(roots)
	for _, root := range roots {
		if err := c.syncFolder(ctx, cfg, cli, &cur, root, seen, h); err != nil {
			return nil, nil, err
		}
	}
	// 完整遍历后删除 reconcile
	for fileID := range cur.Files {
		if !seen[fileID] {
			item := types.FetchedItem{
				ExternalID: externalID(cur.Scope, fileID), IsDeleted: true,
				Metadata: map[string]string{"channel": "wecom", "source_type": "wecom"},
			}
			if err := h.Emit(ctx, item); err != nil {
				return nil, nil, err
			}
			delete(cur.Files, fileID)
		}
	}
	return h.items, cur.toSyncCursor(), nil
}

func (c *Connector) syncFolder(
	ctx context.Context, cfg config, cli *client, cur *cursor, fatherid string, seen map[string]bool, h *collector,
) error {
	start := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		items, hasMore, next, err := cli.fileList(ctx, cfg.spaceid, fatherid, start)
		if err != nil {
			return err
		}
		sortEntries(items)
		for _, e := range items {
			if e.isMicroDoc() {
				continue // 微文档需文档 API（后续子任务），跳过不入索引也不计删除
			}
			if e.isDir() {
				if err := c.syncFolder(ctx, cfg, cli, cur, e.FileID, seen, h); err != nil {
					return err
				}
				continue
			}
			if !cfg.includes(e.FileName) {
				continue
			}
			if seen[e.FileID] {
				continue
			}
			seen[e.FileID] = true
			fp := fingerprint(e)
			if cur.Files[e.FileID] == fp {
				continue
			}
			item := types.FetchedItem{
				ExternalID: externalID(cur.Scope, e.FileID),
				Title:      e.FileName, FileName: e.FileName,
				UpdatedAt: time.Unix(e.Mtime, 0), CreatedAt: time.Unix(e.Ctime, 0),
				URL: e.URL, SourceResourceID: e.FatherID,
				Metadata: map[string]string{
					"channel": "wecom", "source_type": "wecom", "spaceid": e.SpaceID,
					"fileid": e.FileID, "sha": e.Sha, "md5": e.Md5,
				},
			}
			body, err := cli.fileDownload(ctx, e.FileID)
			if err != nil {
				item.Metadata["error"] = err.Error()
				item.Metadata["error_reason_code"] = "wecom_download_failed"
				if err := h.Emit(ctx, item); err != nil {
					return err
				}
				continue
			}
			item.Content, item.ContentType = body, http.DetectContentType(body)
			if err := h.Emit(ctx, item); err != nil {
				return err
			}
			cur.Files[e.FileID] = fp
		}
		if !hasMore {
			return nil
		}
		start = next
	}
}
