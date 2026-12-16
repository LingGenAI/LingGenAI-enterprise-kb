// Package webdav 是通用 WebDAV 连接器（T-CON-04，REQ-04）。
// 复用上游 Nextcloud 连接器的全部同步逻辑（UP-010 dav_prefix 覆盖），
// 仅以独立类型标识 "webdav" 注册，便于用户按通用 WebDAV 服务器配置
// （坚果云、Nextcloud 兼容服务、企业网盘 WebDAV 网关等）。
// SMB 共享请挂载为本地目录后使用 local-folder 连接器。
package webdav

import (
	"context"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/datasource/connector/nextcloud"
	"github.com/Tencent/WeKnora/internal/types"
)

// Connector 委托上游 Nextcloud 实现，Type 为 "webdav"。
type Connector struct{ inner *nextcloud.Connector }

var (
	_ datasource.Connector              = (*Connector)(nil)
	_ datasource.FullStreamingConnector = (*Connector)(nil)
)

// NewConnector 创建通用 WebDAV 连接器。
func NewConnector() *Connector { return &Connector{inner: nextcloud.NewConnector()} }

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "webdav" }

// IsolatesItemIngestFailures 与上游一致，按文件独立记录游标。
func (c *Connector) IsolatesItemIngestFailures() bool { return c.inner.IsolatesItemIngestFailures() }

// Validate 校验 DAV 端点与凭证可达性。
func (c *Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	return c.inner.Validate(ctx, ds)
}

// ListResources 列出 DAV 目录资源（懒加载）。
func (c *Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, parentID string,
) ([]types.Resource, error) {
	return c.inner.ListResources(ctx, ds, parentID)
}

// ResolveResourceAncestors 推导懒加载展开路径。
func (c *Connector) ResolveResourceAncestors(
	ctx context.Context, ds *types.DataSourceConfig, ids []string,
) ([]string, error) {
	return c.inner.ResolveResourceAncestors(ctx, ds, ids)
}

// FetchAll 全量同步。
func (c *Connector) FetchAll(
	ctx context.Context, ds *types.DataSourceConfig, ids []string,
) ([]types.FetchedItem, error) {
	return c.inner.FetchAll(ctx, ds, ids)
}

// FetchIncremental 基于 ETag/mtime/size 指纹的增量同步（断点续传由游标 checkpoint 保证）。
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	return c.inner.FetchIncremental(ctx, ds, old)
}

// FetchStream 流式同步。
func (c *Connector) FetchStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.inner.FetchStream(ctx, ds, old, h)
}

// FetchFullStream 全量重取并保留删除基线。
func (c *Connector) FetchFullStream(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	return c.inner.FetchFullStream(ctx, ds, old, h)
}
