package mail

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/Tencent/WeKnora/internal/datasource"
	"github.com/Tencent/WeKnora/internal/types"
)

// Attachment 邮件附件（独立知识条目，经 SubtreeChildID 与所属邮件关联）。
type Attachment struct {
	FileName string
	MimeType string
	Data     []byte
}

// Message 一封邮件的解析结果。
type Message struct {
	UID         uint32
	Subject     string
	From        string
	Date        time.Time
	TextBody    string
	HTMLBody    string
	Attachments []Attachment
}

// Client 抽象 IMAP 能力，生产实现基于 go-imap，测试注入 fake。
type Client interface {
	Folders(ctx context.Context) ([]string, error)
	// Select 返回文件夹当前 UIDVALIDITY（RFC 3501）。
	Select(ctx context.Context, folder string) (uint32, error)
	// FetchAfter 返回 UID > afterUID 的邮件（afterUID=0 表示全量）。
	FetchAfter(ctx context.Context, folder string, afterUID uint32) ([]Message, error)
	// ListUIDs 返回文件夹当前全部 UID（全量删除 reconcile 用）。
	ListUIDs(ctx context.Context, folder string) ([]uint32, error)
	Close() error
}

// Connector 通过 newClient 延迟建立连接，账号变更由 scope 拒绝。
type Connector struct {
	newClient func(cfg config) (Client, error)
}

// NewConnector 创建邮件连接器；clientFactory 为 nil 时使用生产 IMAP 实现（T-CON-03 后续接入 go-imap）。
func NewConnector(clientFactory func(cfg config) (Client, error)) *Connector {
	return &Connector{newClient: clientFactory}
}

// Type 返回注册的连接器类型标识。
func (*Connector) Type() string { return "mail-imap" }

var _ datasource.Connector = (*Connector)(nil)

func (c *Connector) dial(cfg config) (Client, error) {
	if c.newClient == nil {
		return nil, fmt.Errorf("%w: IMAP client factory not configured", datasource.ErrFetchFailed)
	}
	return c.newClient(cfg)
}

// Validate 校验凭证与文件夹可达性。
func (c *Connector) Validate(ctx context.Context, ds *types.DataSourceConfig) error {
	cfg, err := parseConfig(ds)
	if err != nil {
		return err
	}
	cli, err := c.dial(cfg)
	if err != nil {
		return err
	}
	defer cli.Close()
	if _, err := cli.Folders(ctx); err != nil {
		return fmt.Errorf("%w: %v", datasource.ErrInvalidCredentials, err)
	}
	return nil
}

// ListResources 返回邮箱文件夹（平铺，无层级）。
func (c *Connector) ListResources(
	ctx context.Context, ds *types.DataSourceConfig, _ string,
) ([]types.Resource, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	cli, err := c.dial(cfg)
	if err != nil {
		return nil, err
	}
	defer cli.Close()
	folders, err := cli.Folders(ctx)
	if err != nil {
		return nil, err
	}
	sort.Strings(folders)
	out := make([]types.Resource, 0, len(folders))
	for _, f := range folders {
		out = append(out, types.Resource{ExternalID: f, Name: f, Type: "folder"})
	}
	return out, nil
}

// ResolveResourceAncestors 平铺资源，无祖先。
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
	h := &collector{}
	_, err := c.runSync(ctx, &configCopy, nil, h)
	return h.items, err
}

// FetchIncremental 基于 UID 游标增量同步。
func (c *Connector) FetchIncremental(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor,
) ([]types.FetchedItem, *types.SyncCursor, error) {
	h := &collector{}
	next, err := c.runSync(ctx, ds, old, h)
	return h.items, next, err
}

func (c *Connector) runSync(
	ctx context.Context, ds *types.DataSourceConfig, old *types.SyncCursor, h datasource.StreamHandler,
) (*types.SyncCursor, error) {
	cfg, err := parseConfig(ds)
	if err != nil {
		return nil, err
	}
	cur, err := prepareCursor(old, cfg.scope())
	if err != nil {
		return nil, err
	}
	cli, err := c.dial(cfg)
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	folders := ds.ResourceIDs
	if len(folders) == 0 {
		if folders, err = cli.Folders(ctx); err != nil {
			return nil, err
		}
	}
	sort.Strings(folders)
	for _, folder := range folders {
		if err := c.syncFolder(ctx, cfg, cli, &cur, folder, h); err != nil {
			return nil, err
		}
	}
	return cur.toSyncCursor(), nil
}

func (c *Connector) syncFolder(
	ctx context.Context, cfg config, cli Client, cur *cursor, folder string, h datasource.StreamHandler,
) error {
	uidValidity, err := cli.Select(ctx, folder)
	if err != nil {
		return fmt.Errorf("%w: select folder %s: %v", datasource.ErrFetchFailed, folder, err)
	}
	fc := cur.Folders[folder]
	full := fc == nil || fc.UIDValidity != uidValidity
	var previousKnown []uint32
	if full {
		// UIDVALIDITY 变化（或首次）：RFC 3501 要求丢弃缓存，全量重建；
		// 旧已知 UID 集合保留为删除 reconcile 基线。
		if fc != nil {
			previousKnown = fc.KnownUIDs
		}
		fc = &folderCursor{UIDValidity: uidValidity}
		cur.Folders[folder] = fc
	}
	msgs, err := cli.FetchAfter(ctx, folder, fc.LastUID)
	if err != nil {
		return fmt.Errorf("%w: fetch folder %s: %v", datasource.ErrFetchFailed, folder, err)
	}
	for _, m := range msgs {
		if !cfg.match(m.From, m.Subject, m.Date) {
			fc.remember(m.UID) // 被过滤邮件同样推进游标，避免重复拉取
			continue
		}
		if err := emitMessage(ctx, cur, folder, m, h); err != nil {
			return err
		}
		fc.remember(m.UID)
	}
	if full {
		// 完整遍历后做删除 reconcile：服务器已不存在的 UID 产出删除项。
		alive, err := cli.ListUIDs(ctx, folder)
		if err != nil {
			return fmt.Errorf("%w: list uids %s: %v", datasource.ErrFetchFailed, folder, err)
		}
		aliveSet := map[uint32]bool{}
		for _, uid := range alive {
			aliveSet[uid] = true
		}
		for _, uid := range previousKnown {
			if !aliveSet[uid] {
				item := messageIdentity(cur.Scope, folder, Message{UID: uid})
				item.IsDeleted = true
				if err := h.Emit(ctx, item); err != nil {
					return err
				}
			}
		}
		// 重置已知集合为服务器现状。
		fc.KnownUIDs = append([]uint32(nil), alive...)
		sort.Slice(fc.KnownUIDs, func(i, j int) bool { return fc.KnownUIDs[i] < fc.KnownUIDs[j] })
	}
	return nil
}

func messageIdentity(scope, folder string, m Message) types.FetchedItem {
	return types.FetchedItem{
		ExternalID: "mail:" + scope + ":" + folder + ":" + strconv.FormatUint(uint64(m.UID), 10),
		Title:      m.Subject,
		FileName:   m.Subject + ".eml",
		UpdatedAt:  m.Date,
		SourceResourceID: folder,
		Metadata: map[string]string{
			"channel": "mail", "source_type": "mail-imap", "folder": folder, "from": m.From,
		},
	}
}

func emitMessage(ctx context.Context, cur *cursor, folder string, m Message, h datasource.StreamHandler) error {
	item := messageIdentity(cur.Scope, folder, m)
	body := m.TextBody
	item.ContentType = "text/plain"
	if body == "" && m.HTMLBody != "" {
		body, item.ContentType = m.HTMLBody, "text/html"
	}
	item.Content = []byte(body)
	if err := h.Emit(ctx, item); err != nil {
		return err
	}
	parentID := item.ExternalID
	for _, att := range m.Attachments {
		sub := types.FetchedItem{
			ExternalID: types.SubtreeChildID(parentID, "file", att.FileName),
			Title:      m.Subject + " / " + att.FileName,
			FileName:   att.FileName,
			UpdatedAt:  m.Date,
			SourceResourceID: folder,
			Content:    att.Data,
			ContentType: http.DetectContentType(att.Data),
			Metadata: map[string]string{
				"channel": "mail", "source_type": "mail-imap", "folder": folder, "from": m.From,
				"parent_external_id": parentID,
			},
		}
		if att.MimeType != "" {
			sub.ContentType = att.MimeType
		}
		if err := h.Emit(ctx, sub); err != nil {
			return err
		}
	}
	return nil
}
