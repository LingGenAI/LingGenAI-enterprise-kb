package localfolder

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

var (
	_ datasource.Connector                     = (*Connector)(nil)
	_ datasource.FullStreamingConnector        = (*Connector)(nil)
	_ datasource.ItemFailureIsolatingConnector = (*Connector)(nil)
)

// Connector 无凭证与跨数据源状态；root_dir 在每次调用时重新解析，便于测试与桌面部署。
type Connector struct{}

// NewConnector 创建本地受管文件夹连接器。
func NewConnector() *Connector { return &Connector{} }

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "local-folder" }

// IsolatesItemIngestFailures 按文件独立记录游标，单文件失败不阻塞其余文件。
func (*Connector) IsolatesItemIngestFailures() bool { return true }

// Validate 校验 root_dir 存在且为可读目录，选中资源必须位于 root_dir 内。
func (*Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	info, err := os.Stat(cfg.rootDir)
	if err != nil || !info.IsDir() {
		return errResourceNotFound("root_dir is not an existing directory")
	}
	if _, err := collapseRoots(ds.ResourceIDs); err != nil {
		return err
	}
	return nil
}

// ListResources 懒加载列出一级子目录与支持格式文件（"/" 为受管根）。
func (*Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	rel := "/"
	if parentID != "" {
		if rel, err = normalizeRel(parentID); err != nil {
			return nil, err
		}
	}
	dir := filepath.Join(cfg.rootDir, filepath.FromSlash(rel))
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errResourceNotFound("selected folder was not found")
	}
	out := make([]types.Resource, 0, len(entries))
	for _, e := range entries {
		if isHidden(e.Name()) {
			continue
		}
		if !e.IsDir() && !cfg.includes(e.Name()) {
			continue
		}
		childRel := path.Join(rel, e.Name())
		kind := "file"
		if e.IsDir() {
			kind = "directory"
		}
		var modTime = fileModTime(e)
		out = append(out, types.Resource{
			ExternalID: childRel, Name: e.Name(), Type: kind,
			ParentID: parentID, HasChildren: e.IsDir(), ModifiedAt: modTime,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ExternalID < out[j].ExternalID })
	return out, nil
}

// ResolveResourceAncestors 本地推导懒加载展开路径。
func (*Connector) ResolveResourceAncestors(
	_ context.Context, _ *types.DataSourceConfig, ids []string,
) ([]string, error) {
	seen := map[string]bool{}
	for _, id := range ids {
		p, err := normalizeRel(id)
		if err != nil {
			continue
		}
		for p != "/" {
			p = path.Dir(p)
			seen[p] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out, nil
}

type collector struct{ items []types.FetchedItem }

func (h *collector) Emit(_ context.Context, item types.FetchedItem) error {
	h.items = append(h.items, item)
	return nil
}

func (*collector) Checkpoint(context.Context, *types.SyncCursor) error { return nil }

// FetchAll 全量同步选中资源（无游标，不产出删除）。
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

// FetchIncremental 基于游标增量同步变更与删除。
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	h := &collector{}
	next, err := c.FetchStream(ctx, ds, old, h)
	return h.items, next, err
}

// FetchStream 流式同步并保存可恢复检查点。
func (c *Connector) FetchStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.runSync(ctx, ds, old, h, false)
}

// FetchFullStream 全量重取并保留删除基线。
func (c *Connector) FetchFullStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.runSync(ctx, ds, old, h, true)
}
